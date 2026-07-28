package main

import (
	"fmt"
	"strings"
)

func shouldNotify(summary inspectsummary) bool {
	if summary.unhealth > 0 {
		return true
	}
	if summary.failed > 0 {
		return true
	}
	return false
}
func buildNotificationMessage(summary inspectsummary) string {
	message := fmt.Sprintf(
		"joeyops 服务器巡检警告\n"+
			"巡检总数： %d\n"+
			"健康服务器 %d\n"+
			"异常服务器: %d\n"+
			"巡检失败：%d",
		summary.totoal,
		summary.health,
		summary.unhealth,
		summary.failed,
	)
	if len(summary.Details) > 0 {
		message += "\n\n异常详情：\n"
		for _, detail := range summary.Details {
			message += "- " + detail + "\n"
		}

	}
	return strings.TrimSpace(message)
}
