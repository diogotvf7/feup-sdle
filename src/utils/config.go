package utils

import (
	"encoding/json"
	"os"
)

type Config struct {
	ServerPorts []int `json:"serverPorts"`
	RoutersPorts []int `json:"routersPorts"`
}


func LoadConfig(path string, excludePort int) (*Config, error) {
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
	
	if excludePort > 0 {
		config.ServerPorts = filterPort(config.ServerPorts, excludePort)
	}

	return &config, nil
}

func filterPort(ports []int, excludePort int) []int {
	var filtered []int
	for _, port := range ports {
		if port != excludePort {
			filtered = append(filtered, port)
		}
	}
	return filtered
}
