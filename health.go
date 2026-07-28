package main

import (
	"fmt"
)

func health(result inspectResutls, thresholds Thresholds) (bool, []string) {
	issues := []string{}
	if result.Disk >= thresholds.Disk {
		issues = append(issues, fmt.Sprintf("磁盘使用率过高：%.2f%%", result.Disk))
	}
	if result.CPU >= thresholds.CPU {
		issues = append(issues, fmt.Sprintf("CPU使用率过高：%.2f%%", result.CPU))

	}
	if result.memory >= thresholds.Momory {
		issues = append(issues, fmt.Sprintf("内存使用率过高：%.2f%%", result.memory))
	}
	if len(issues) == 0 {
		return true, issues
	}
	return false, issues
}
