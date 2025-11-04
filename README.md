# Gmail Cleaner

一个强大的Gmail邮件清理CLI工具，支持自动清理指定分类中几个月前的邮件。

## 功能特性

- ✅ OAuth2认证，首次执行自动跳转到Gmail登录页面
- ✅ 支持清理3个月前的邮件（可自定义时间）
- ✅ 默认清理收件箱，支持指定分类（社交、推广、更新、论坛）
- ✅ 配置文件存储认证信息和默认设置
- ✅ 命令行参数和交互式操作模式
- ✅ 实时进度显示和错误处理
- ✅ 预览模式（dry-run）
- ✅ 批量删除和性能优化

## 安装

```bash
# 克隆项目
git clone <repository-url>
cd gmail-cleaner

# 安装依赖
go mod download

# 构建
go build -o gmail-cleaner cmd/gmail-cleaner/main.go

# 或者直接安装
go install ./cmd/gmail-cleaner
```

## 使用方法

### 基本使用

```bash
# 清理收件箱中3个月前的邮件
gmail-cleaner cleanup

# 清理社交分类中6个月前的邮件
gmail-cleaner cleanup -c social -m 6

# 预览模式，不实际删除邮件
gmail-cleaner cleanup --dry-run

# 交互式模式
gmail-cleaner cleanup --interactive

# 显示当前状态
gmail-cleaner status
```

### 命令行参数

- `-c, --category`: 邮件分类 (inbox, social, promotions, updates, forums)
- `-m, --months`: 清理几个月前的邮件
- `-d, --dry-run`: 预览模式，不实际删除邮件
- `-i, --interactive`: 交互式操作模式
- `-p, --progress`: 显示进度条（默认开启）
- `--config`: 指定配置文件路径

### 配置文件

配置文件默认保存在 `~/.gmail-cleaner.yaml`：

```yaml
# 默认清理设置
default_category: inbox  # 默认分类: inbox, social, promotions, updates, forums
default_months: 3        # 默认清理几个月前的邮件
batch_size: 100          # 批量处理大小
```

## OAuth认证设置

1. 首次运行时，工具会自动打开浏览器跳转到Gmail登录页面
2. 登录并授权应用访问您的Gmail
3. 授权完成后，认证信息会自动保存到本地
4. 后续运行无需再次认证

## 开发

### 项目结构

```
gmail-cleaner/
├── cmd/gmail-cleaner/          # CLI命令入口
│   ├── main.go
│   └── cmd/                    # Cobra命令定义
├── internal/                   # 内部包
│   ├── auth/                   # OAuth认证
│   ├── gmail/                  # Gmail API客户端
│   ├── cleanup/                # 邮件清理引擎
│   ├── config/                 # 配置管理
│   └── utils/                  # 工具函数
├── go.mod
├── go.sum
└── README.md
```

### 依赖

- [Cobra](https://github.com/spf13/cobra) - CLI框架
- [Viper](https://github.com/spf13/viper) - 配置管理
- [Google OAuth2](https://pkg.go.dev/golang.org/x/oauth2) - OAuth认证
- [Google Gmail API](https://pkg.go.dev/google.golang.org/api/gmail/v1) - Gmail API
- [progressbar](https://github.com/schollz/progressbar) - 进度条显示
- [color](https://github.com/fatih/color) - 终端颜色输出

### 构建和测试

```bash
# 构建
go build -o gmail-cleaner cmd/gmail-cleaner/main.go

# 运行测试
go test ./...

# 运行示例
go run cmd/gmail-cleaner/main.go cleanup --dry-run
```

## 注意事项

- 请确保您的Gmail账户已启用IMAP访问
- 建议在首次使用前备份重要邮件
- 使用预览模式确认要删除的邮件范围
- 大批量删除可能需要较长时间，请耐心等待

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！