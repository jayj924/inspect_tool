package main

import (
	"fmt"
)

func handresult(results []inspectResutls, notification Notification) {

	for _, result := range results {
		PrintReport(result)
	}
	summary := buildsummary(results)
	Printsummary(summary)
	if shouldNotify(summary) {
		Warn("检测到异常服务器")
		notificationMessage := buildNotificationMessage(summary)
		if !notification.Enabled {
			Warn("通知功能未启用，跳过发送")
		} else {
			err := SendFeishuWebhook(
				notification.WebhookURL,
				notificationMessage,
			)
			if err != nil {
				Error(fmt.Sprintf(
					"飞书发送通知失败：%v,",
					err,
				))
			} else {
				info("飞书通知发送成功")
			}
		}

	} else {
		info("所有服务器状态正常，无需发送通知")
	}
}
