package infrastructure

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
)

func (config *Config) loadAllConfigs(dir string) error {
	config.mu.Lock()
	defer config.mu.Unlock()

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(info.Name(), ".toml") {
			if _, err := toml.DecodeFile(path, &config); err != nil {
				log.Fatalln(err)
			}
		}

		return nil
	})
}

// NewConfig - Формируем конфиг
func NewConfig(path string) (*Config, error) {
	config := &Config{}

	// Первоначальная загрузка конфигов
	if err := config.loadAllConfigs(fmt.Sprintf("%sconfigs/", path)); err != nil {
		return nil, fmt.Errorf("error load all configs: %w", err)
	}

	config.Application.Path = path

	return config, nil
}

// Config - Конфигурационный файл
type Config struct {
	mu sync.RWMutex

	Application struct {
		Status string
		Path   string
	}

	Storage struct {
		Driver       string
		DSN          string
		MaxOpenConns int
	}

	SystemPrompt string

	Redis  ConfigRedis
	Logger ConfigLogger
}

// ConfigRedis -
type ConfigRedis struct {
	Enabled          bool
	Host, Port, Pass string
	Network          string
	Size             int
}

// ConfigLogger -
type ConfigLogger struct {
	File string
}

type CommandPrefix string

func (c CommandPrefix) ToRune() rune {
	return []rune(string(c))[0]
}
