# JoeyOps

一个基于 Go 开发的轻量级服务器巡检工具。

## 功能

- SSH远程服务器健康检查
- 多Worker并发巡检
- Context优雅退出
- 定时任务调度
- 异常Webhook通知
- 日志记录
- 配置文件管理

## 技术栈

- Go
- Goroutine
- Channel
- Context
- SSH
- Webhook

## 项目结构
project/
├── main.go
├── worker.go
├── scheduler.go
├── inspect.go
├── notification.go
├── logger.go
└── config.yaml
