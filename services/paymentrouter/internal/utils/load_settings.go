package utils

import (
	"os"

	"github.com/goccy/go-yaml"
)

type ServiceConfig struct {
	Address string
	Debug   bool
}

type ServiceSettings struct {
	Name   string
	Config ServiceConfig
}

func LoadSettings() (*ServiceSettings, error) {
	if content, err := os.Open("service-settings.yaml"); err != nil {
		return nil, err
	} else {
		settings := &ServiceSettings{}
		if err := yaml.NewDecoder(content).Decode(settings); err != nil {
			return nil, err
		}
		return settings, nil
	}
}
