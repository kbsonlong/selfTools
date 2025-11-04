# Gmail邮件清理工具 - 技术架构文档 (CLI版本)

## 1. 架构设计

```mermaid
graph TD
    A[CLI命令行] --> B[Go应用]
    B --> C[OAuth认证模块]
    B --> D[Gmail API客户端]
    B --> E[配置文件管理]
    B --> F[命令解析器]
    
    C --> G[浏览器打开]
    C --> H[本地HTTP服务器]
    
    D --> I[Gmail API服务]
    
    E --> J[本地配置文件]
    
    subgraph "CLI工具"
        B
        F
    end
    
    subgraph "认证流程"
        C
        G
        H
    end
    
    subgraph "Google服务"
        I
    end
    
    subgraph "本地存储"
        J
    end
```

## 2. 技术描述

* **编程语言**：Go 1.21+

* **CLI框架**：cobra（命令行解析）

* **HTTP客户端**：标准库 net/http

* **OAuth库**：golang.org/x/oauth2

* **JSON处理**：标准库 encoding/json

* **配置文件**：YAML格式（gopkg.in/yaml.v2）

* **进度条**：github.com/schollz/progressbar/v3

* **颜色输出**：github.com/fatih/color

* **日志库**：logrus

* **初始化工具**：go mod init

## 3. 命令结构

| 命令      | 子命令          | 参数                              | 用途        |
| ------- | ------------ | ------------------------------- | --------- |
| cleanup | -            | --category, --months, --dry-run | 执行邮件清理    |
| config  | set/show     | --months, --category            | 管理配置设置    |
| auth    | login/status | -                               | 管理OAuth认证 |
| history | -            | --limit                         | 查看清理历史    |
| version | -            | -                               | 显示版本信息    |

## 4. 核心实现

### 4.1 OAuth认证流程

```go
// 认证配置
const (
    clientID     = "your-client-id"
    clientSecret = "your-client-secret"
    redirectURI  = "http://localhost:8080/callback"
    scopes       = "https://www.googleapis.com/auth/gmail.modify"
)

// 认证流程
1. 生成本机HTTP服务器监听8080端口
2. 构造OAuth授权URL
3. 自动打开默认浏览器
4. 用户登录并授权
5. 回调获取授权码
6. 交换获取访问令牌
7. 保存到配置文件
```

### 4.2 Gmail API调用

#### 获取邮件列表

```
GET https://gmail.googleapis.com/gmail/v1/users/me/messages
?q=older_than:3m in:inbox
```

#### 批量删除邮件

```
POST https://gmail.googleapis.com/gmail/v1/users/me/messages/batchDelete
```

#### 获取邮件分类

```
GET https://gmail.googleapis.com/gmail/v1/users/me/labels
```

### 4.3 核心数据结构

```go
type Config struct {
    AccessToken  string `yaml:"access_token"`
    RefreshToken string `yaml:"refresh_token"`
    TokenExpiry  time.Time `yaml:"token_expiry"`
    DefaultMonths int `yaml:"default_months"`
    DefaultCategory string `yaml:"default_category"`
}

type CleanupOptions struct {
    Months   int    `json:"months"`
    Category string `json:"category"`
    DryRun   bool   `json:"dry_run"`
}

type CleanupResult struct {
    TotalMessages   int           `json:"total_messages"`
    DeletedMessages int           `json:"deleted_messages"`
    SavedSpace      int64         `json:"saved_space"`
    Duration        time.Duration `json:"duration"`
    Errors          []string      `json:"errors"`
}

type GmailMessage struct {
    ID          string `json:"id"`
    ThreadID    string `json:"threadId"`
    Snippet     string `json:"snippet"`
    SizeEstimate int64 `json:"sizeEstimate"`
    InternalDate string `json:"internalDate"`
}
```

## 5. 模块设计

### 5.1 项目结构

```
gmail-cleanup/
├── cmd/
│   ├── root.go      // 根命令
│   ├── cleanup.go   // 清理命令
│   ├── config.go    // 配置命令
│   ├── auth.go      // 认证命令
│   └── history.go   // 历史命令
├── pkg/
│   ├── auth/        // OAuth认证模块
│   │   ├── oauth.go
│   │   └── token.go
│   ├── gmail/       // Gmail API客户端
│   │   ├── client.go
│   │   ├── messages.go
│   │   └── batch.go
│   ├── config/      // 配置管理
│   │   ├── config.go
│   │   └── loader.go
│   ├── cleanup/     // 清理逻辑
│   │   ├── cleanup.go
│   │   └── progress.go
│   └── utils/       // 工具函数
│       ├── date.go
│       ├── format.go
│       └── color.go
├── config/          // 配置文件目录
│   └── config.yaml
├── logs/            // 日志文件
│   └── cleanup.log
├── go.mod
├── go.sum
└── main.go
```

### 5.2 核心模块

#### 认证模块 (pkg/auth/)

* OAuth2流程处理

* 令牌刷新机制

* 本地HTTP服务器

* 配置文件存储

#### Gmail客户端 (pkg/gmail/)

* API请求封装

* 批量删除操作

* 错误处理和重试

* 配额限制管理

#### 清理引擎 (pkg/cleanup/)

* 邮件查询构建

* 分批处理逻辑

* 进度条显示

* 结果统计

## 6. 实现细节

### 6.1 认证流程

```go
func Authenticate() error {
    // 1. 启动本地HTTP服务器
    srv := startCallbackServer()
    
    // 2. 构造OAuth URL
    authURL := buildAuthURL()
    
    // 3. 打开浏览器
    browser.OpenURL(authURL)
    
    // 4. 等待回调
    code := <-callbackChan
    
    // 5. 交换令牌
    token, err := exchangeToken(code)
    
    // 6. 保存配置
    return saveConfig(token)
}
```

### 6.2 邮件清理算法

```go
func CleanupEmails(opts CleanupOptions) (*CleanupResult, error) {
    // 1. 构建查询条件
    query := fmt.Sprintf("older_than:%dm in:%s", opts.Months, opts.Category)
    
    // 2. 获取邮件列表
    messages, err := gmailClient.ListMessages(query)
    
    // 3. 预览模式检查
    if opts.DryRun {
        return &CleanupResult{
            TotalMessages: len(messages),
            SavedSpace: calculateTotalSpace(messages),
        }, nil
    }
    
    // 4. 分批删除
    batchSize := 100
    for i := 0; i < len(messages); i += batchSize {
        batch := messages[i:min(i+batchSize, len(messages))]
        if err := gmailClient.BatchDelete(batch); err != nil {
            result.Errors = append(result.Errors, err.Error())
        }
        progressBar.Add(len(batch))
    }
    
    return result, nil
}
```

### 6.3 API限制处理

* Gmail API配额：每用户每100秒最多1000次请求

* 批量操作：每批次最多100封邮件

* 速率限制：内置请求间隔和重试机制

* 错误处理：详细的错误日志和恢复策略

## 7. 配置文件

### 7.1 配置文件结构 (config/config.yaml)

```yaml
auth:
  access_token: "ya29.a0AfH6SMBx..."
  refresh_token: "1//0g3tX2Z..."
  token_expiry: "2024-01-01T00:00:00Z"

defaults:
  months: 3
  category: "inbox"
  dry_run: false

history:
  - date: "2024-01-15T10:30:00Z"
    messages_deleted: 150
    space_saved: 52428800
    duration: "2m30s"
```

### 7.2 环境变量

```bash
export GMAIL_CLIENT_ID="your-client-id"
export GMAIL_CLIENT_SECRET="your-client-secret"
export GMAIL_CONFIG_DIR="$HOME/.gmail-cleanup"
```

## 8. 构建和部署

### 8.1 构建命令

```bash
go build -o gmail-cleanup main.go
```

### 8.2 交叉编译

```bash
# macOS
GOOS=darwin GOARCH=amd64 go build -o gmail-cleanup-darwin

# Linux
GOOS=linux GOARCH=amd64 go build -o gmail-cleanup-linux

# Windows
GOOS=windows GOARCH=amd64 go build -o gmail-cleanup.exe
```

### 8.3 安装使用

```bash
# 安装到系统路径
sudo cp gmail-cleanup /usr/local/bin/

# 首次运行
./gmail-cleanup auth login

# 执行清理
./gmail-cleanup cleanup
```

