package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	CredentialsFile string `mapstructure:"credentials_file"`
	DefaultCategory string `mapstructure:"default_category"`
	DefaultMonths   int    `mapstructure:"default_months"`
	BatchSize       int    `mapstructure:"batch_size"`
}

var globalConfig *Config

func SetConfigFile(configFile string) {
	viper.SetConfigFile(configFile)
}

func LoadConfig() error {
	if globalConfig != nil {
		return nil
	}

	// 设置默认配置
	viper.SetDefault("default_category", "inbox")
	viper.SetDefault("default_months", 3)
	viper.SetDefault("batch_size", 100)

	viper.SetEnvPrefix("GMAIL_CLEANER")
	viper.AutomaticEnv()

	// 设置配置文件路径
	if viper.ConfigFileUsed() == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("获取用户主目录失败: %w", err)
		}

		configFile := filepath.Join(home, ".gmail-cleaner.yaml")
		viper.SetConfigFile(configFile)
	}

	viper.SetConfigType("yaml")

	// 尝试读取配置文件，如果不存在则创建默认配置
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return createDefaultConfig()
		}
		if os.IsNotExist(err) {
			return createDefaultConfig()
		}
		// 如果不是文件不存在错误，可能是格式错误等，继续处理
	}

	globalConfig = &Config{}
	if err := viper.Unmarshal(globalConfig); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	return nil
}

func createDefaultConfig() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("获取用户主目录失败: %w", err)
	}

	configFile := filepath.Join(home, ".gmail-cleaner.yaml")
	
	defaultConfig := `# Gmail Cleaner 配置文件
# 默认清理设置
default_category: inbox  # 默认分类: inbox, social, promotions, updates, forums
default_months: 3        # 默认清理几个月前的邮件
batch_size: 100          # 批量处理大小

# OAuth 配置 (可选)
# client_id: your_client_id
# client_secret: your_client_secret
`

	if err := os.WriteFile(configFile, []byte(defaultConfig), 0644); err != nil {
		return fmt.Errorf("创建默认配置文件失败: %w", err)
	}

	viper.SetConfigFile(configFile)
	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("读取新配置文件失败: %w", err)
	}

	globalConfig = &Config{
		DefaultCategory: viper.GetString("default_category"),
		DefaultMonths:   viper.GetInt("default_months"),
		BatchSize:       viper.GetInt("batch_size"),
	}

	return nil
}

func GetConfig() *Config {
	if globalConfig == nil {
		globalConfig = &Config{
			DefaultCategory: "inbox",
			DefaultMonths:   3,
			BatchSize:       100,
		}
	}
	return globalConfig
}

func SaveCredentials(token interface{}) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("获取用户主目录失败: %w", err)
	}

	credentialsFile := filepath.Join(home, ".gmail-cleaner-credentials.json")
	
	data, err := json.Marshal(token)
	if err != nil {
		return fmt.Errorf("序列化凭据失败: %w", err)
	}

	if err := os.WriteFile(credentialsFile, data, 0600); err != nil {
		return fmt.Errorf("保存凭据失败: %w", err)
	}

	return nil
}

func LoadCredentials() (interface{}, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("获取用户主目录失败: %w", err)
	}

	credentialsFile := filepath.Join(home, ".gmail-cleaner-credentials.json")
	
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取凭据文件失败: %w", err)
	}

	var token interface{}
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("解析凭据失败: %w", err)
	}

	return token, nil
}