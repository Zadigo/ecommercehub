package utils

import (
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	PROVIDER_STRIPE string = "stripe"
)

type Provider struct {
	Name    string `yaml:"name"`
	Address string `yaml:"address"`
}

type ServiceSettings struct {
	Name              string     `yaml:"name"`
	Debug             bool       `yaml:"debug"`
	Host              string     `yaml:"host"`
	Port              string     `yaml:"port"`
	Providers         []Provider `yaml:"providers"`
	rootDir           string     `yaml:"-"`
	prometheusMetrics *prometheus.Registry
	customMetrics     *CustomMetrics
}

func (s *ServiceSettings) SetRootDir(dir string) {
	s.rootDir = dir
}

func (s *ServiceSettings) GetMetricsRegistry() *prometheus.Registry {
	return s.prometheusMetrics
}

func (s *ServiceSettings) GetCustomMetrics() *CustomMetrics {
	return s.customMetrics
}

func (s *ServiceSettings) GetRootDir() string {
	return s.rootDir
}

func LoadSettings(rootDir string, metrics *prometheus.Registry) (*ServiceSettings, error) {
	path := filepath.Join(rootDir, "service-settings.yaml")

	if content, err := os.Open(path); err != nil {
		return nil, err
	} else {
		settings := &ServiceSettings{
			rootDir:           rootDir,
			prometheusMetrics: metrics,
			customMetrics:     NewCustomMetrics(metrics),
		}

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
