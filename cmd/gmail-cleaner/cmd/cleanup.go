package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"gmail-cleaner/internal/cleanup"
	"gmail-cleaner/internal/config"
	"gmail-cleaner/internal/utils"
)

var (
	category     string
	months       int
	dryRun       bool
	interactive  bool
	showProgress bool
)

var cleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "清理Gmail邮件",
	Long:  `清理指定分类中几个月前的邮件，支持预览模式和交互式操作`,
	RunE:  runCleanup,
}

func init() {
	rootCmd.AddCommand(cleanupCmd)
	
	cleanupCmd.Flags().StringVarP(&category, "category", "c", "inbox", "邮件分类 (inbox, social, promotions, updates, forums)")
	cleanupCmd.Flags().IntVarP(&months, "months", "m", 3, "清理几个月前的邮件")
	cleanupCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "预览模式，不实际删除邮件")
	cleanupCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "交互式操作")
	cleanupCmd.Flags().BoolVarP(&showProgress, "progress", "p", true, "显示进度条")
}

func runCleanup(cmd *cobra.Command, args []string) error {
	// 尝试加载配置，如果失败则使用默认配置
	_ = config.LoadConfig()

	// 如果用户指定清除凭据，则删除本地token文件
	if clear, _ := cmd.Root().Flags().GetBool("clear-credentials"); clear {
		home, _ := os.UserHomeDir()
		_ = os.Remove(home + "/.gmail-cleaner-token.json")
		_ = os.Remove(home + "/.gmail-cleaner-credentials.json")
		utils.PrintWarning("已清除本地OAuth凭据，将在下一次操作中重新认证")
	}

	client, err := cleanup.NewClient()
	if err != nil {
		return fmt.Errorf("创建清理客户端失败: %w", err)
	}

	cfg := config.GetConfig()
	
	if category == "" {
		category = cfg.DefaultCategory
	}
	if months == 0 {
		months = cfg.DefaultMonths
	}

	if interactive {
		if err := runInteractive(client); err != nil {
			return err
		}
		return nil
	}

	return runCleanupWithOptions(client, cleanup.Options{
		Category:     category,
		Months:       months,
		DryRun:       dryRun,
		ShowProgress: showProgress,
	})
}

func runInteractive(client *cleanup.Client) error {
	utils.PrintInfo("进入交互式清理模式")

	categories := []string{"inbox", "social", "promotions", "updates", "forums"}
	selectedCategory, err := utils.SelectOption("选择要清理的分类", categories)
	if err != nil {
		return fmt.Errorf("选择分类失败: %w", err)
	}

	monthsStr, err := utils.Input("清理几个月前的邮件？", "3")
	if err != nil {
		return fmt.Errorf("输入月份失败: %w", err)
	}

	var months int
	if _, err := fmt.Sscanf(monthsStr, "%d", &months); err != nil {
		return fmt.Errorf("无效的月份输入: %w", err)
	}

	if err := client.Preview(cleanup.Options{
		Category: selectedCategory,
		Months:   months,
	}); err != nil {
		return fmt.Errorf("预览失败: %w", err)
	}

	confirm, err := utils.ConfirmAction("确认执行清理操作？")
	if err != nil {
		return fmt.Errorf("确认操作失败: %w", err)
	}

	if !confirm {
		utils.PrintWarning("操作已取消")
		return nil
	}

	return runCleanupWithOptions(client, cleanup.Options{
		Category:     selectedCategory,
		Months:       months,
		DryRun:       false,
		ShowProgress: true,
	})
}

func runCleanupWithOptions(client *cleanup.Client, options cleanup.Options) error {
	startTime := time.Now()

	result, err := client.Cleanup(options)
	if err != nil {
		return fmt.Errorf("清理失败: %w", err)
	}

	duration := time.Since(startTime)

	if options.DryRun {
		utils.PrintInfo("预览模式完成 - 未实际删除任何邮件")
	} else {
		utils.PrintSuccess("清理完成！")
		fmt.Printf("删除邮件数量: %d\n", result.DeletedCount)
		fmt.Printf("释放空间: %s\n", utils.FormatBytes(result.SpaceSaved))
		fmt.Printf("耗时: %s\n", utils.FormatDuration(duration.String()))
	}

	return nil
}