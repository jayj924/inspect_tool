package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

func Loadconfig() (Config, error) {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}
	err = validata(config)
	if err != nil {
		return Config{}, err
	}
	err = LoadSecrets(&config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}
