package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type (
	KafkaConfig struct {
		Brokers []string `yaml:"brokers"`
		Topic   string   `yaml:"topic"`
		GroupID string   `yaml:"group_id"`
	}

	SMTPConfig struct {
		Host        string `yaml:"host"`
		Port        string `yaml:"port"`
		UserEnvKey  string `yaml:"user_env_key"`
		FromEnvKey  string `yaml:"from_env_key"`
		PassEnvKey  string `yaml:"pass_env_key"`
	}

	LoggingConfig struct {
		Level string `yaml:"level"`
	}

	Config struct {
		Kafka   KafkaConfig   `yaml:"kafka"`
		SMTP    SMTPConfig    `yaml:"smtp"`
		Logging LoggingConfig `yaml:"logging"`
	}
)

func Read(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
