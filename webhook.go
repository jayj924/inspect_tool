package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type FeishuTextContent struct {
	Text string `json:"text"`
}

type FeishuTextPayload struct {
	MsgType string            `json:"msg_type"`
	Content FeishuTextContent `json:"content"`
}

func SendFeishuWebhook(webhookURL string, message string) error {
	payload := FeishuTextPayload{
		MsgType: "text",
		Content: FeishuTextContent{
			Text: message,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("生成飞书请求数据失败：%w", err)
	}

	request, err := http.NewRequest(
		http.MethodPost,
		webhookURL,
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return fmt.Errorf("创建飞书请求失败：%w", err)
	}

	request.Header.Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("发送飞书请求失败：%w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(response.Body, 1024*1024),
	)
	if err != nil {
		return fmt.Errorf("读取飞书响应失败：%w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf(
			"飞书返回异常状态码：%d，响应：%s",
			response.StatusCode,
			string(responseBody),
		)
	}

	return nil
}
