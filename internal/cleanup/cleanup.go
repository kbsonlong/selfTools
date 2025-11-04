package cleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
	"gmail-cleaner/internal/auth"
	"gmail-cleaner/internal/gmail"
	"gmail-cleaner/internal/utils"
)

type Client struct {
	gmailClient *gmail.Client
	auth        *auth.Authenticator
}

type Options struct {
	Category     string
	Months       int
	DryRun       bool
	ShowProgress bool
}

type Result struct {
	DeletedCount int
	SpaceSaved   int64
	Duration     time.Duration
}

func NewClient() (*Client, error) {
	authenticator := auth.NewAuthenticator()
	
	ctx := context.Background()
	service, err := authenticator.GetGmailService(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取Gmail服务失败: %w", err)
	}

	gmailClient := gmail.NewClient(service)

	return &Client{
		gmailClient: gmailClient,
		auth:        authenticator,
	}, nil
}

func (c *Client) Cleanup(options Options) (*Result, error) {
	color.Cyan("开始清理邮件...")
	
	cleanupOptions := gmail.CleanupOptions{
		Category:  options.Category,
		Months:    options.Months,
		DryRun:    options.DryRun,
		BatchSize: 100,
	}

	var progressBar *progressbar.ProgressBar
	if options.ShowProgress {
		progressBar = utils.CreateProgressBar(0)
	}

	progressFunc := func(current, total int) {
		if progressBar != nil {
			progressBar.ChangeMax(total)
			progressBar.Set(current)
		}
	}

	result, err := c.gmailClient.Cleanup(cleanupOptions, progressFunc)
	if err != nil {
		return nil, fmt.Errorf("清理邮件失败: %w", err)
	}

	if progressBar != nil {
		progressBar.Finish()
	}

	if len(result.Errors) > 0 {
		utils.PrintWarning("清理过程中遇到以下错误:")
		for _, err := range result.Errors {
			fmt.Printf("  - %s\n", err)
		}
	}

	return &Result{
		DeletedCount: result.DeletedCount,
		SpaceSaved:   result.SpaceSaved,
		Duration:     result.Duration(),
	}, nil
}

func (c *Client) GetLabels() ([]string, error) {
	labels, err := c.gmailClient.GetLabels()
	if err != nil {
		return nil, fmt.Errorf("获取标签失败: %w", err)
	}

	var labelNames []string
	for _, label := range labels {
		if label.MessagesTotal > 0 {
			labelNames = append(labelNames, label.Name)
		}
	}

	return labelNames, nil
}

func (c *Client) Preview(options Options) error {
	color.Cyan("正在预览符合条件的邮件...")
	
	cleanupOptions := gmail.CleanupOptions{
		Category: options.Category,
		Months:   options.Months,
		DryRun:   true,
	}

	result, err := c.gmailClient.Cleanup(cleanupOptions, nil)
	if err != nil {
		return fmt.Errorf("预览邮件失败: %w", err)
	}

	if result.TotalCount == 0 {
		color.Yellow("没有找到符合条件的邮件")
		return nil
	}

	color.Green("找到 %d 封符合条件的邮件", result.TotalCount)
	if result.SpaceSaved > 0 {
		fmt.Printf("预计可释放空间: %.2f MB\n", float64(result.SpaceSaved)/(1024*1024))
	}

	return nil
}