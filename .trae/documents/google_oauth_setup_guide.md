# Google Cloud Console OAuth应用创建详细指南

## 📋 概述
本指南将详细介绍如何创建Google Cloud Console OAuth应用，以便使用Gmail邮件清理CLI工具。按照以下步骤操作，您将获取到必要的client_id和client_secret。

## 🚀 步骤1：创建Google Cloud项目

### 1.1 访问Google Cloud Console
1. 打开浏览器，访问 [Google Cloud Console](https://console.cloud.google.com/)
2. 使用您的Google账号登录
3. 如果是首次使用，需要同意服务条款

### 1.2 创建新项目
1. 点击页面顶部的项目选择器（显示"选择项目"或当前项目名称）
2. 在弹出的窗口中点击"新建项目"
3. 填写项目信息：
   - **项目名称**：`gmail-cleaner-cli`（或您喜欢的名称）
   - **组织**：选择您的组织（个人用户可留空）
   - **位置**：选择合适的位置
4. 点击"创建"按钮
5. 等待项目创建完成（通常需要几秒钟）

## 🔧 步骤2：启用Gmail API

### 2.1 进入API库
1. 在左侧导航栏中，点击"API和服务" > "库"
2. 在搜索框中输入"Gmail API"
3. 点击"Gmail API"结果

### 2.2 启用API
1. 点击"启用"按钮
2. 等待API启用完成
3. 启用成功后，页面会显示API概览

## 🔐 步骤3：创建OAuth凭据

### 3.1 进入凭据页面
1. 在左侧导航栏中，点击"API和服务" > "凭据"
2. 点击页面顶部的"创建凭据"按钮
3. 选择"OAuth客户端ID"

### 3.2 配置OAuth同意屏幕（首次创建时）
如果是第一次创建OAuth凭据，需要先配置OAuth同意屏幕：

#### 3.2.1 选择用户类型
1. 选择"外部"（适用于个人用户和测试）
2. 点击"创建"

#### 3.2.2 填写应用信息
1. **应用名称**：`Gmail Cleaner CLI`
2. **用户支持邮箱**：选择您的邮箱地址
3. **应用徽标**：（可选）上传应用图标
4. **应用首页链接**：（可选）`http://localhost:8080`
5. **隐私政策链接**：（可选）`http://localhost:8080/privacy`
6. **服务条款链接**：（可选）`http://localhost:8080/terms`

#### 3.2.3 添加授权域
1. 点击"添加域"按钮
2. 输入`localhost`（用于本地开发）

#### 3.2.4 添加测试用户
1. 点击"添加用户"按钮
2. 输入您的邮箱地址
3. 点击"保存并继续"

#### 3.2.5 查看摘要
1. 检查所有配置信息
2. 点击"返回信息中心"

### 3.3 创建OAuth客户端ID

#### 3.3.1 选择应用类型
1. 选择"桌面应用"（适用于CLI工具）
2. 点击"创建"按钮

#### 3.3.2 配置重定向URI
对于桌面应用，需要配置本地重定向URI：
1. **名称**：`Gmail Cleaner CLI`
2. **重定向URI**：`http://localhost:8080/callback`
3. 点击"创建"按钮

#### 3.3.3 保存凭据信息
创建成功后，会显示客户端ID和客户端密钥：
- **客户端ID**：`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx.apps.googleusercontent.com`
- **客户端密钥**：`GOCSPX-xxxxxxxxxxxxxxxxxxxxxxxx`

⚠️ **重要**：请立即保存这些信息，因为客户端密钥只会显示一次！

## ⚙️ 步骤4：配置OAuth范围

### 4.1 添加必要的OAuth范围
确保您的应用具有以下Gmail API权限：

```
https://www.googleapis.com/auth/gmail.modify
```

这个范围允许应用：
- 读取邮件元数据
- 删除邮件
- 修改邮件标签

### 4.2 验证范围配置
1. 在"凭据"页面，点击您的OAuth客户端ID
2. 检查"授权的重定向URI"是否正确
3. 确保OAuth范围包含`gmail.modify`

## 🖥️ 步骤5：macOS本地开发环境配置

### 5.1 设置环境变量
在您的macOS系统上，可以通过以下方式设置环境变量：

#### 方法一：临时环境变量（当前终端会话）
```bash
export GMAIL_CLIENT_ID="your-client-id"
export GMAIL_CLIENT_SECRET="your-client-secret"
```

#### 方法二：永久环境变量（推荐）
编辑`~/.zshrc`或`~/.bash_profile`文件：
```bash
# 添加以下内容
export GMAIL_CLIENT_ID="your-client-id"
export GMAIL_CLIENT_SECRET="your-client-secret"
```

然后执行：
```bash
source ~/.zshrc  # 或 source ~/.bash_profile
```

### 5.2 验证环境变量
```bash
echo $GMAIL_CLIENT_ID
echo $GMAIL_CLIENT_SECRET
```

### 5.3 更新Go代码配置
在您的Go代码中，确保正确读取环境变量：

```go
// internal/config/config.go
func LoadOAuthConfig() (*oauth2.Config, error) {
    clientID := os.Getenv("GMAIL_CLIENT_ID")
    clientSecret := os.Getenv("GMAIL_CLIENT_SECRET")
    
    if clientID == "" || clientSecret == "" {
        return nil, fmt.Errorf("请设置GMAIL_CLIENT_ID和GMAIL_CLIENT_SECRET环境变量")
    }
    
    config := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  "http://localhost:8080/callback",
        Scopes:       []string{"https://www.googleapis.com/auth/gmail.modify"},
        Endpoint:     google.Endpoint,
    }
    
    return config, nil
}
```

## 🧪 步骤6：测试OAuth流程

### 6.1 运行测试命令
```bash
# 构建项目
go build -o gmail-cleaner

# 运行认证测试
./gmail-cleaner auth login
```

### 6.2 预期行为
1. 工具会自动打开默认浏览器
2. 跳转到Google登录页面
3. 显示应用名称和请求的权限
4. 登录并授权后，浏览器会重定向到`http://localhost:8080/callback`
5. CLI工具会接收授权码并获取访问令牌

## ⚠️ 常见问题及解决方案

### 问题1：重定向URI不匹配
**错误信息**：`redirect_uri_mismatch`

**解决方案**：
1. 检查Google Cloud Console中的重定向URI设置
2. 确保代码中的RedirectURL与控制台设置一致
3. 对于本地开发，使用`http://localhost:8080/callback`

### 问题2：OAuth客户端已删除
**错误信息**：`The OAuth client was deleted`

**解决方案**：
1. 重新创建OAuth客户端ID
2. 更新环境变量中的客户端ID和密钥

### 问题3：未验证的应用
**警告**：Google会显示"此应用未经验证"

**解决方案**：
1. 这是正常的，因为应用处于测试模式
2. 点击"高级" > "继续前往 [您的应用名称] (不安全)"
3. 如需移除警告，需要提交应用验证（仅生产环境需要）

### 问题4：端口被占用
**错误信息**：`bind: address already in use`

**解决方案**：
1. 检查端口8080是否被其他程序占用
2. 使用`lsof -i :8080`查看占用进程
3. 更换端口或终止占用进程

### 问题5：令牌过期
**错误信息**：`Token has been expired`

**解决方案**：
1. 实现令牌刷新机制
2. 在Go代码中添加自动刷新逻辑：

```go
func RefreshTokenIfNeeded(token *oauth2.Token) (*oauth2.Token, error) {
    if token.Valid() {
        return token, nil
    }
    
    // 使用刷新令牌获取新令牌
    newToken, err := config.TokenSource(context.Background(), token).Token()
    if err != nil {
        return nil, err
    }
    
    // 保存新令牌到配置文件
    return newToken, saveToken(newToken)
}
```

## 🔒 安全最佳实践

### 7.1 保护客户端密钥
1. **永远不要**将客户端密钥提交到代码仓库
2. 使用环境变量或安全的密钥管理服务
3. 在`.gitignore`文件中添加配置文件：

```bash
# .gitignore
gmail-cleaner
*.yaml
.env
config.yaml
```

### 7.2 限制API配额
1. 在Google Cloud Console中设置API使用配额
2. 监控API使用情况
3. 实现本地速率限制

### 7.3 定期轮换凭据
1. 定期更新客户端密钥
2. 监控异常API调用
3. 及时撤销泄露的凭据

## 📊 验证配置

### 8.1 检查项目配置
```bash
# 验证环境变量
env | grep GMAIL_

# 测试API连接
./gmail-cleaner status
```

### 8.2 监控API使用
1. 在Google Cloud Console中查看API使用情况
2. 检查是否有异常的大量请求
3. 查看错误日志和配额使用情况

## 🎯 下一步操作

完成OAuth应用配置后，您可以：

1. **测试认证流程**：运行`./gmail-cleaner auth login`
2. **执行邮件清理**：使用`./gmail-cleaner cleanup`命令
3. **配置默认设置**：编辑配置文件`~/.gmail-cleaner.yaml`
4. **开始使用工具**：按照README.md中的说明操作

## 📞 获取帮助

如果在配置过程中遇到问题：

1. 检查Google Cloud Console中的错误日志
2. 验证所有配置参数是否正确
3. 确保网络连接正常
4. 查看CLI工具的详细错误输出

---

**注意**：Google Cloud Console的界面可能会更新，但基本流程保持不变。如果遇到界面差异，请根据实际界面进行相应调整。