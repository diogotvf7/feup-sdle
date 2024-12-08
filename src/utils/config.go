package utils

import (
	"encoding/json"
	"os"
)

type Config struct {
	ServerPorts []int `json:"serverPorts"`
	RoutersPorts []int `json:"routersPorts"`
}


func LoadConfig(path string) (*Config, error) {
	cfgFile, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer cfgFile.Close()

	var config Config
	decoder := json.NewDecoder(cfgFile)
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}
	
	return &config, nil
}
