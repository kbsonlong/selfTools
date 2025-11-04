package cmd

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gmail-cleaner/internal/config"
	"gmail-cleaner/internal/utils"
)

var (
	cfgFile string
)

var rootCmd = &cobra.Command{
	Use:   "gmail-cleaner",
	Short: "Gmail邮件清理工具",
	Long: `一个强大的Gmail邮件清理工具，支持自动清理指定分类中几个月前的邮件。
支持OAuth认证、交互式操作、进度显示和批量删除功能。`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cfgFile != "" {
			config.SetConfigFile(cfgFile)
		}
		
		setupSignalHandler()
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		utils.PrintError("执行失败: %v", err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "配置文件路径 (默认: $HOME/.gmail-cleaner.yaml)")
	rootCmd.PersistentFlags().Bool("clear-credentials", false, "清除本地OAuth凭据并重新认证")
	
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			utils.ExitWithError("获取用户主目录失败: %v", err)
		}

		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".gmail-cleaner")
	}

	viper.AutomaticEnv()
}

func setupSignalHandler() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-c
		utils.PrintWarning("\n接收到中断信号，正在退出...")
		os.Exit(0)
	}()
}