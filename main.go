package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
)

func main() {

	err := initlogger("joeyops.log")
	if err != nil {
		fmt.Printf("初始化日志失败:%v\n", err)
		return
	}
	defer func() {
		err := closelogger()
		if err != nil {
			fmt.Printf("关闭日志失败：%v\n", err)
		}
	}()
	info("joeyops 启动")

	config, err := Loadconfig()
	if err != nil {
		fmt.Println("读取配置失败", err)
		return
	}
	err = LoadSecrets(&config)
	if err != nil {
		fmt.Println(err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signalchan := make(chan os.Signal, 1)
	signal.Notify(signalchan, os.Interrupt)
	go func() {
		<-signalchan
		cancel()

	}()
	RunScheduler(ctx, config)

}
