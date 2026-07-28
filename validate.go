package main

import (
	"fmt"
	"strings"
)

func validata(config Config) error {
	insues := []string{}

	if config.Notification.Enabled && strings.TrimSpace(config.Notification.WebhookEnv) == "" {
		insues = append(insues, "起用通知但是webhook_url不能为空")
	}
	if len(config.Servers) == 0 {

		insues = append(insues, "服务器列表为空")
	}
	if config.Thresholds.CPU <= 0 || config.Thresholds.CPU > 100 {
		insues = append(insues,
			fmt.Sprintf("cpu的阈值必须在0到100 之间,当值是：%.2f,不符合要求", config.Thresholds.CPU))
	}

	if config.Thresholds.Disk <= 0 || config.Thresholds.Disk > 100 {
		insues = append(insues,
			fmt.Sprintf("cpu的阈值必须在0到100 之间,当值是：%.2f,不符合要求", config.Thresholds.Disk))

	}

	if config.Thresholds.Momory <= 0 || config.Thresholds.Momory > 100 {
		insues = append(insues,
			fmt.Sprintf("cpu的阈值必须在0到100 之间,当值是：%.2f,不符合要求", config.Thresholds.Momory))

	}
	if len(insues) > 0 {
		return fmt.Errorf("配置校验失败\n %s", strings.Join(insues, "\n"))
	}
	return nil
}
