package main

import (
	"time"
)

type server struct {
	Name        string `yaml:"name"`
	Ip          string `yaml:"ip"`
	User        string `yaml:"user"`
	Passwordenv string `yaml:passwordenv`
	Password    string `yaml:"-"`
}
type inspectResutls struct {
	ServerName string
	hostName   string
	Uptime     string
	Disk       float64
	Error      string
	memory     float64
	CPU        float64
	health     bool
	issues     []string
	duration   time.Duration
}
type Config struct {
	Servers      []server     `yaml:"servers`
	Thresholds   Thresholds   `yaml:"thresholds"`
	Notification Notification `yaml:"notification"`
}

type inspectsummary struct {
	totoal   int
	health   int
	unhealth int
	failed   int
	Details  []string
}

type Thresholds struct {
	CPU    float64 `ymal:"cpu"`
	Momory float64 `yaml:"memory"`
	Disk   float64 `yaml:"disk"`
}

type Notification struct {
	Enabled    bool   `yaml:"enabled"`
	WebhookEnv string `yaml:"webhook_env"`
	WebhookURL string `yaml:"-"`
}
