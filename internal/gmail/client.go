package gmail

import (
	"fmt"
	"strings"
	"time"
	"sync"
	"sync/atomic"

	"github.com/fatih/color"
	"google.golang.org/api/gmail/v1"
)

type Client struct {
	service *gmail.Service
}

type Message struct {
	ID          string
	ThreadID    string
	Subject     string
	From        string
	Date        time.Time
	Size        int64
	Labels      []string
}

type CleanupOptions struct {
	Category   string
	Months     int
	DryRun     bool
	BatchSize  int
	WorkerCount int
}

type CleanupResult struct {
	TotalCount   int
	DeletedCount int
	SpaceSaved   int64
	Errors       []string
	StartTime    time.Time
	EndTime      time.Time
}

func (r *CleanupResult) Duration() time.Duration {
	return r.EndTime.Sub(r.StartTime)
}

func NewClient(service *gmail.Service) *Client {
	return &Client{
		service: service,
	}
}

func (c *Client) GetLabels() ([]*gmail.Label, error) {
	labels, err := c.service.Users.Labels.List("me").Do()
	if err != nil {
		return nil, fmt.Errorf("获取标签失败: %w", err)
	}
	return labels.Labels, nil
}

func (c *Client) SearchMessages(query string) ([]*gmail.Message, error) {
	var allMessages []*gmail.Message
	var pageToken string

	for {
		call := c.service.Users.Messages.List("me").Q(query).MaxResults(100)
		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		response, err := call.Do()
		if err != nil {
			return nil, fmt.Errorf("搜索邮件失败: %w", err)
		}

		allMessages = append(allMessages, response.Messages...)

		if response.NextPageToken == "" {
			break
		}
		pageToken = response.NextPageToken
	}

	return allMessages, nil
}

func (c *Client) GetMessageDetails(messageID string) (*Message, error) {
	msg, err := c.service.Users.Messages.Get("me", messageID).Do()
	if err != nil {
		return nil, fmt.Errorf("获取邮件详情失败: %w", err)
	}

	result := &Message{
		ID:       msg.Id,
		ThreadID: msg.ThreadId,
		Size:     msg.SizeEstimate,
		Labels:   msg.LabelIds,
	}

	for _, header := range msg.Payload.Headers {
		switch strings.ToLower(header.Name) {
		case "subject":
			result.Subject = header.Value
		case "from":
			result.From = header.Value
		case "date":
			if t, err := time.Parse(time.RFC1123Z, header.Value); err == nil {
				result.Date = t
			}
		}
	}

	return result, nil
}

func (c *Client) BatchDelete(messageIDs []string) error {
	if len(messageIDs) == 0 {
		return nil
	}

	batchRequest := &gmail.BatchDeleteMessagesRequest{
		Ids: messageIDs,
	}

	err := c.service.Users.Messages.BatchDelete("me", batchRequest).Do()
	if err != nil {
		return fmt.Errorf("批量删除邮件失败: %w", err)
	}

	return nil
}

func (c *Client) Cleanup(options CleanupOptions, progressFunc func(current, total int)) (*CleanupResult, error) {
	result := &CleanupResult{
		StartTime: time.Now(),
		Errors:    []string{},
	}

	color.Cyan("正在搜索符合条件的邮件...")
	
	query := buildSearchQuery(options.Months, options.Category)
	messages, err := c.SearchMessages(query)
	if err != nil {
		return nil, fmt.Errorf("搜索邮件失败: %w", err)
	}

	result.TotalCount = len(messages)
	if result.TotalCount == 0 {
		color.Yellow("没有找到符合条件的邮件")
		result.EndTime = time.Now()
		return result, nil
	}

	color.Green("找到 %d 封符合条件的邮件", result.TotalCount)

	if options.DryRun {
		color.Blue("预览模式：显示前10封邮件")
		c.previewMessages(messages[:min(10, len(messages))])
		result.EndTime = time.Now()
		return result, nil
	}

	if err := c.deleteMessagesConcurrently(messages, options.BatchSize, options.WorkerCount, progressFunc); err != nil {
		result.Errors = append(result.Errors, err.Error())
	}

	result.EndTime = time.Now()
	return result, nil
}

// deleteMessagesConcurrently 将消息ID分批并发调用 BatchDelete
func (c *Client) deleteMessagesConcurrently(messages []*gmail.Message, batchSize int, workerCount int, progressFunc func(current, total int)) error {
	if batchSize <= 0 {
		batchSize = 100
	}
	if workerCount <= 0 {
		workerCount = 10
	}

	totalMessages := len(messages)
	var deletedCount int64

	// 将消息划分为批次任务
	var jobs [][]string
	for i := 0; i < totalMessages; i += batchSize {
		end := min(i+batchSize, totalMessages)
		batch := messages[i:end]
		ids := make([]string, 0, len(batch))
		for _, msg := range batch {
			ids = append(ids, msg.Id)
		}
		jobs = append(jobs, ids)
	}

	jobCh := make(chan []string, len(jobs))
	errCh := make(chan error, workerCount)
	var wg sync.WaitGroup

	// 启动workers
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ids := range jobCh {
				if err := c.BatchDelete(ids); err != nil {
					errCh <- err
					continue
				}
				atomic.AddInt64(&deletedCount, int64(len(ids)))
				if progressFunc != nil {
					progressFunc(int(atomic.LoadInt64(&deletedCount)), totalMessages)
				}
				// 轻微节流，避免触发速率限制
				time.Sleep(100 * time.Millisecond)
			}
		}()
	}

	// 分发任务
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)
	wg.Wait()
	close(errCh)

	// 聚合错误
	var finalErr error
	for e := range errCh {
		if finalErr == nil {
			finalErr = e
		} else {
			finalErr = fmt.Errorf("%v; %w", finalErr, e)
		}
	}

	return finalErr
}

func (c *Client) previewMessages(messages []*gmail.Message) {
	for i, msg := range messages {
		if details, err := c.GetMessageDetails(msg.Id); err == nil {
			fmt.Printf("%d. %s - %s\n", i+1, details.Subject, details.From)
		}
	}
}

func buildSearchQuery(months int, category string) string {
	var query strings.Builder
	
	query.WriteString(fmt.Sprintf("older_than:%dm", months))
	
	switch strings.ToLower(category) {
	case "inbox":
		query.WriteString(" in:inbox")
	case "social":
		query.WriteString(" category:social")
	case "promotions":
		query.WriteString(" category:promotions")
	case "updates":
		query.WriteString(" category:updates")
	case "forums":
		query.WriteString(" category:forums")
	default:
		if category != "" && category != "all" {
			query.WriteString(fmt.Sprintf(" label:%s", category))
		}
	}
	
	return query.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}