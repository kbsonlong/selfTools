package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gmail-cleaner/internal/config"
	"gmail-cleaner/internal/utils"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "显示当前配置和认证状态",
	Long:  `显示当前配置文件、认证状态和默认设置`,
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	// 尝试加载配置，如果失败则使用默认配置
	_ = config.LoadConfig()

	cfg := config.GetConfig()

	utils.PrintInfo("Gmail Cleaner 状态信息")
	fmt.Println()

	fmt.Printf("配置文件: %s\n", viper.ConfigFileUsed())
	
	if _, err := os.Stat(viper.ConfigFileUsed()); err == nil {
		utils.PrintSuccess("配置文件存在")
	} else {
		utils.PrintWarning("配置文件不存在，使用默认设置")
	}

	fmt.Println()
	utils.PrintInfo("默认设置")
	fmt.Printf("默认分类: %s\n", cfg.DefaultCategory)
	fmt.Printf("默认月份: %d\n", cfg.DefaultMonths)
	fmt.Printf("批量大小: %d\n", cfg.BatchSize)

	fmt.Println()
	utils.PrintInfo("认证状态")
	
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("获取用户主目录失败: %w", err)
	}

	credentialsFile := fmt.Sprintf("%s/.gmail-cleaner-credentials.json", home)
	if _, err := os.Stat(credentialsFile); err == nil {
		utils.PrintSuccess("认证凭据已保存")
	} else {
		utils.PrintWarning("认证凭据未保存，需要重新认证")
	}

	return nil
}