package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var (
	logMu   sync.Mutex
	logFile *os.File
)

func initlogger(filepath string) error {
	file, err := os.OpenFile(
		"joeyops.log",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return fmt.Errorf("日志文件打开失败：%w", err)

	}
	logFile = file
	return nil
}
func closelogger() error {
	logMu.Lock()
	defer logMu.Unlock()
	if logFile == nil {
		return nil
	}
	err := logFile.Close()
	if err != nil {
		return fmt.Errorf("关闭日志文件失败：%w", err)

	}
	logFile = nil
	return nil
}
func Printlog(level string, msg string) {
	logMu.Lock()
	defer logMu.Unlock()
	now := time.Now().Format("2006-01-02 15:04:05")
	logmessage := fmt.Sprintf("%s [%-5s] %s\n", now, level, msg)
	fmt.Print(logmessage)

	if logFile == nil {
		fmt.Print("日志尚未初始化完成")
		return
	}
	_, err := logFile.WriteString(logmessage)
	if err != nil {
		fmt.Println("日志写入失败：%v\n", err)

	}

}
func info(msg string) {
	Printlog("INFO", msg)
}
func Error(msg string) {
	Printlog("EOORR", msg)
}
func Warn(msg string) {
	Printlog("WARN", msg)
}
