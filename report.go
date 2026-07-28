package main

import (
	"fmt"
)

func PrintReport(result inspectResutls) {
	fmt.Println("===========巡检报告========")
	fmt.Println("服务器：", result.ServerName)
	if result.Error != "" {
		fmt.Println("错误:", result.Error)
		fmt.Printf("巡检耗时：%s\n", result.duration)
		return
	}
	fmt.Println("主机名：")
	fmt.Println(result.hostName)
	fmt.Printf("磁盘使用率：%.2f%%\n", result.Disk)
	fmt.Println("运行时间", result.Uptime)
	fmt.Printf("内存使用率：%.2f%%\n", result.memory)
	fmt.Printf("CPU使用率：%.2f%%\n", result.CPU)
	fmt.Printf("巡检耗时：%s\n", result.duration)

	if result.health {
		fmt.Println("健康状态：正常")
	} else {
		fmt.Println("健康状态：异常")
	}
	for _, issue := range result.issues {
		fmt.Println("异常原因：", issue)
	}

}
