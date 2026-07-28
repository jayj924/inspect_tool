package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ParserMemory(output string) (float64, error) {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		clearline := strings.TrimSpace(line)
		if strings.HasPrefix(clearline, "Mem:") {
			fields := strings.Fields(clearline)

			if len(fields) < 3 {
				return 0, fmt.Errorf("内存数据错误:%s", clearline)
			}
			total, err := strconv.ParseFloat(fields[1], 64)
			if err != nil {
				return 0, fmt.Errorf("total转换失败：%w", err)
			}
			user, err := strconv.ParseFloat(fields[2], 64)
			if err != nil {
				return 0, fmt.Errorf("user转化失败： %w", err)

			}
			momerypercent := user / total * 100
			return momerypercent, nil

		}

	}
	return 0, fmt.Errorf("没有找到Mem：内存数据")
}
func parserdisk(output string) (float64, error) {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		clearline := strings.TrimSpace(line)
		if clearline == "" {
			continue
		}

		if strings.HasPrefix(clearline, "Filesystem") {
			continue
		}
		fields := strings.Fields(clearline)
		if len(fields) < 4 {
			return 0, fmt.Errorf("磁盘数据格式错误错误:%s", clearline)
		}
		usagetext := fields[4]
		usagetext = strings.TrimSuffix(usagetext, "%")
		diskprecent, err := strconv.ParseFloat(usagetext, 64)
		if err != nil {
			return 0, fmt.Errorf("磁盘使用转换率转换失败：%w", diskprecent)
		}
		return diskprecent, nil

	}
	return 0, fmt.Errorf("没有找到根分区磁盘数据")
}

func parsercpu(output string) (float64, error) {
	cpuline := strings.TrimSpace(output)
	if cpuline == "" {
		return 0, fmt.Errorf("CPU数据为空")
	}
	fields := strings.Fields(cpuline)
	targetcpu := fields[7]

	freecpu, err := strconv.ParseFloat(targetcpu, 64)
	if err != nil {
		return 0, fmt.Errorf("CPU空闲率转化失败： %w", err)
	}
	usagecpu := 100 - freecpu
	return usagecpu, nil

}
