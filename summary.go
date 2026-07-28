package main

import (
	"fmt"
	"strings"
)

func buildsummary(results []inspectResutls) inspectsummary {
	summary := inspectsummary{
		totoal: len(results),
	}

	for _, result := range results {
		if result.Error != "" {
			summary.failed++
			detail := fmt.Sprintf(
				"%s:巡检失败原因：%s",
				result.ServerName,
				result.Error,
			)
			summary.Details = append(summary.Details, detail)
			continue
		}
		if result.health {
			summary.health++
			continue
		}
		summary.unhealth++
		reason := strings.Join(result.issues, ";")
		detail := fmt.Sprintf(
			"%s:巡检失败原因：%s",
			result.ServerName,
			result.Error,
			reason,
		)
		summary.Details = append(summary.Details, detail)

	}
	return summary
}

func Printsummary(summary inspectsummary) {
	fmt.Println("=========巡检汇总=======")
	fmt.Println("巡检总数：", summary.totoal)
	fmt.Println("健康服务器：", summary.health)
	fmt.Println("异常服务器：", summary.unhealth)
	fmt.Println("巡检失败：", summary.failed)

}
