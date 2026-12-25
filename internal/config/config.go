// Package config 读取服务的 YAML 配置文件。
package config

import (
	"net"
	"os"
	"strconv"

	"github.com/goccy/go-yaml"
)

// Config 是服务的配置：监听的主机、端口和鉴权用的 token。
type Config struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Auth string `yaml:"auth"`
}

// Addr 返回监听地址 host:port。
func (c *Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// Load 读取 path 处的 YAML 配置文件；出现未知字段时报错，未配置 host、port 时默认 127.0.0.1:18743，未配置 auth 时不鉴权。
func Load(path string) (*Config, error) {
	cfg := &Config{Port: 18743}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if err := yaml.UnmarshalWithOptions(data, cfg, yaml.Strict()); err != nil {
		return nil, err
	}
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	return cfg, nil
}
