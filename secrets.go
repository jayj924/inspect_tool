package main

import (
	"fmt"
	"os"
	"strings"
)

func LoadSecrets(config *Config) error {
	issues := []string{}

	// 读取飞书 Webhook
	if config.Notification.Enabled {
		envName := strings.TrimSpace(
			config.Notification.WebhookEnv,
		)

		if envName == "" {
			issues = append(
				issues,
				"通知已启用，但 webhook_env 不能为空",
			)
		} else {
			webhookURL, exists := os.LookupEnv(envName)

			if !exists || webhookURL == "" {
				issues = append(
					issues,
					fmt.Sprintf(
						"没有找到飞书环境变量 %s",
						envName,
					),
				)
			} else {
				config.Notification.WebhookURL = webhookURL
			}
		}
	}

	// 读取每台服务器的 SSH 密码
	for i := range config.Servers {
		currentServer := &config.Servers[i]

		envName := strings.TrimSpace(
			currentServer.Passwordenv,
		)

		if envName == "" {
			issues = append(
				issues,
				fmt.Sprintf(
					"服务器 %s 的 password_env 不能为空",
					currentServer.Name,
				),
			)

			continue
		}

		password, exists := os.LookupEnv(envName)

		if !exists || password == "" {
			issues = append(
				issues,
				fmt.Sprintf(
					"没有找到服务器 %s 的密码环境变量 %s",
					currentServer.Name,
					envName,
				),
			)

			continue
		}

		currentServer.Password = password
	}

	if len(issues) > 0 {
		return fmt.Errorf(
			"敏感配置加载失败：\n- %s",
			strings.Join(issues, "\n- "),
		)
	}

	return nil
}
