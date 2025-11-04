package utils

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/manifoldco/promptui"
)

func PrintSuccess(format string, args ...interface{}) {
	color.Green("✓ "+format, args...)
}

func PrintWarning(format string, args ...interface{}) {
	color.Yellow("⚠ "+format, args...)
}

func PrintError(format string, args ...interface{}) {
	color.Red("✗ "+format, args...)
}

func PrintInfo(format string, args ...interface{}) {
	color.Blue("ℹ "+format, args...)
}

func ConfirmAction(prompt string) (bool, error) {
	promptObj := promptui.Prompt{
		Label:     prompt,
		IsConfirm: true,
		Default:   "y",
	}

	result, err := promptObj.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			return false, nil
		}
		return false, err
	}

	return strings.ToLower(result) == "y", nil
}

func SelectOption(label string, items []string) (string, error) {
	prompt := promptui.Select{
		Label: label,
		Items: items,
	}

	_, result, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return result, nil
}

func Input(label string, defaultValue string) (string, error) {
	prompt := promptui.Prompt{
		Label:   label,
		Default: defaultValue,
	}

	result, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return result, nil
}

func ValidatePositiveNumber(input string) error {
	if input == "" {
		return nil
	}
	
	var num int
	_, err := fmt.Sscanf(input, "%d", &num)
	if err != nil {
		return fmt.Errorf("请输入有效的数字")
	}
	
	if num <= 0 {
		return fmt.Errorf("请输入大于0的数字")
	}
	
	return nil
}

func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func FormatDuration(duration string) string {
	if duration == "" {
		return "0秒"
	}
	
	parts := strings.Fields(duration)
	if len(parts) == 0 {
		return "0秒"
	}
	
	var result []string
	for i := 0; i < len(parts); i += 2 {
		if i+1 < len(parts) {
			unit := parts[i+1]
			if strings.HasPrefix(unit, "s") {
				result = append(result, parts[i]+"秒")
			} else if strings.HasPrefix(unit, "m") {
				result = append(result, parts[i]+"分钟")
			} else if strings.HasPrefix(unit, "h") {
				result = append(result, parts[i]+"小时")
			}
		}
	}
	
	return strings.Join(result, " ")
}

func ExitWithError(message string, args ...interface{}) {
	PrintError(message, args...)
	os.Exit(1)
}

func CheckError(err error, message string) {
	if err != nil {
		ExitWithError("%s: %v", message, err)
	}
}