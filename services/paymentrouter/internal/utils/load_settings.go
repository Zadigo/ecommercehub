package utils

import (
	"os"

	"github.com/goccy/go-yaml"
)

const (
	PROVIDER_STRIPE string = "stripe"
)

type Provider struct {
	Name    string `yaml:"name"`
	Address string `yaml:"address"`
}

type ServiceSettings struct {
	Name      string     `yaml:"name"`
	Debug     bool       `yaml:"debug"`
	Providers []Provider `yaml:"providers"`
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

func GetProvider(name string, settings *ServiceSettings) *Provider {
	for _, item := range settings.Providers {
		if item.Name == name {
			return &item
		}
	}
	return nil
}
