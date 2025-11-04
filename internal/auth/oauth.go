package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/fatih/color"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

const (
	defaultRedirectURL = "http://localhost:8080/callback"
)

var (
	// 说明：
	// - gmail.GmailModifyScope 允许读写与“移动到垃圾箱 (trash)”等操作，但不允许绕过垃圾箱的永久删除。
	// - 批量永久删除(BatchDelete/Delete)需要受限范围 `https://mail.google.com/`。
	// - 因此这里必须包含 gmail.MailGoogleComScope 才能执行批量删除。
	scopes = []string{
		gmail.MailGoogleComScope,
	}
)

type Authenticator struct {
	config *oauth2.Config
	token  *oauth2.Token
}

func NewAuthenticator() *Authenticator {
	// 从环境变量读取OAuth配置
	clientID := os.Getenv("GMAIL_CLEANER_CLIENT_ID")
	clientSecret := os.Getenv("GMAIL_CLEANER_CLIENT_SECRET")
	redirectURL := os.Getenv("GMAIL_CLEANER_REDIRECT_URL")
	if redirectURL == "" {
		redirectURL = defaultRedirectURL
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       scopes,
		Endpoint:     google.Endpoint,
	}

	return &Authenticator{
		config: config,
	}
}

func (a *Authenticator) GetClient(ctx context.Context) (*http.Client, error) {
	// 优先尝试加载本地保存的 token
	if a.token == nil {
		if tok, err := a.LoadToken(); err == nil && tok != nil {
			// 如果已过期或即将过期，尝试刷新
			if !tok.Valid() || tok.Expiry.Before(time.Now().Add(30*time.Second)) {
				ts := a.config.TokenSource(ctx, tok)
				refreshed, err := ts.Token()
				if err != nil {
					color.Yellow("自动刷新token失败，将重新进行认证: %v", err)
				} else {
					_ = a.SaveToken(refreshed) // 刷新后落盘
					tok = refreshed
				}
			}
			a.token = tok
		}
	}

	// 如果仍没有 token，则进行交互式认证，并保存新token
	if a.token == nil {
		token, err := a.authenticate(ctx)
		if err != nil {
			return nil, fmt.Errorf("认证失败: %w", err)
		}
		_ = a.SaveToken(token)
		a.token = token
	}

	return a.config.Client(ctx, a.token), nil
}

func (a *Authenticator) authenticate(ctx context.Context) (*oauth2.Token, error) {
	color.Yellow("🔐 正在启动Gmail认证...")

	// 基础检查：必须提供clientID和clientSecret
	if a.config.ClientID == "" || a.config.ClientSecret == "" {
		return nil, fmt.Errorf("未配置OAuth凭据: 请设置环境变量 GMAIL_CLEANER_CLIENT_ID 和 GMAIL_CLEANER_CLIENT_SECRET。当前重定向URL为 %s。请在Google Cloud Console的OAuth客户端中将该URL添加到授权重定向URI。", a.config.RedirectURL)
	}

	authURL := a.config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)

	color.Cyan("请访问以下链接进行认证:")
	fmt.Println(authURL)
	fmt.Println()

	color.Blue("正在自动打开浏览器...")
	if err := openBrowser(authURL); err != nil {
		color.Yellow("无法自动打开浏览器，请手动访问上面的链接")
	}

	code, err := a.startCallbackServer()
	if err != nil {
		return nil, fmt.Errorf("启动回调服务器失败: %w", err)
	}

	token, err := a.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("交换令牌失败(可能是重定向URI或客户端配置不匹配): %w", err)
	}

	color.Green("✅ 认证成功!")
	return token, nil
}

func (a *Authenticator) startCallbackServer() (string, error) {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	// 解析重定向URL，获取端口和路径
	u, err := url.Parse(a.config.RedirectURL)
	if err != nil {
		return "", fmt.Errorf("解析重定向URL失败: %w", err)
	}
	path := u.Path
	if path == "" {
		path = "/callback"
	}
	port := u.Port()
	if port == "" {
		// 默认使用8080
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("未收到授权码")
			http.Error(w, "未收到授权码", http.StatusBadRequest)
			return
		}

		codeCh <- code

		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `
			<html>
			<head><title>Gmail Cleaner - 认证成功</title></head>
			<body style="font-family: Arial, sans-serif; text-align: center; padding: 50px;">
				<h1 style="color: #4CAF50;">✅ 认证成功！</h1>
				<p>您可以关闭此页面并返回命令行工具。</p>
			</body>
			</html>
		`)
	})

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case code := <-codeCh:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
		return code, nil
	case err := <-errCh:
		return "", err
	case <-time.After(5 * time.Minute):
		return "", fmt.Errorf("认证超时")
	}
}

func openBrowser(url string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}

	return exec.Command(cmd, args...).Start()
}

func (a *Authenticator) GetGmailService(ctx context.Context) (*gmail.Service, error) {
	client, err := a.GetClient(ctx)
	if err != nil {
		return nil, err
	}

	service, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("创建Gmail服务失败: %w", err)
	}

	return service, nil
}

func (a *Authenticator) SaveToken(token *oauth2.Token) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	tokenFile := filepath.Join(home, ".gmail-cleaner-token.json")
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	return os.WriteFile(tokenFile, data, 0600)
}

func (a *Authenticator) LoadToken() (*oauth2.Token, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	tokenFile := filepath.Join(home, ".gmail-cleaner-token.json")
	data, err := os.ReadFile(tokenFile)
	if err != nil {
		return nil, nil // 文件不存在时返回nil以触发认证流程
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}