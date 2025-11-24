// Copyright (c) 2021 Terminus, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"io/ioutil"
	"time"

	"gopkg.in/yaml.v2"
	"k8s.io/klog"
)

// Config 主配置结构
type Config struct {
	MySQL MySQLConfig `yaml:"mysql"`
	Proxy ProxyConfig `yaml:"proxy"`
}

// MySQLConfig MySQL 配置
type MySQLConfig struct {
	Enable          bool          `yaml:"enable"`
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	User            string        `yaml:"user"`
	Password        string        `yaml:"password"`
	Database        string        `yaml:"database"`
	MaxOpenConns    int           `yaml:"maxOpenConns"`
	MaxIdleConns    int           `yaml:"maxIdleConns"`
	ConnMaxLifetime time.Duration `yaml:"connMaxLifetime"`
}

// ProxyConfig 代理服务配置
type ProxyConfig struct {
	Host             string        `yaml:"host"`
	AppKey           string        `yaml:"appKey"`
	AppSecret        string        `yaml:"appSecret"`
	SignMethod       string        `yaml:"signMethod"`
	Version          string        `yaml:"version"`
	Timeout          time.Duration `yaml:"timeout"`
	ClusterSyncCycle time.Duration `yaml:"clusterSyncCycle"`
}

// LoadFromFile 从文件加载配置
func LoadFromFile(filePath string) (*Config, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 设置默认值
	setDefaults(&cfg)

	return &cfg, nil
}

// setDefaults 设置默认值
func setDefaults(cfg *Config) {
	// MySQL 默认值
	if cfg.MySQL.Port == 0 {
		cfg.MySQL.Port = 3306
	}
	if cfg.MySQL.User == "" {
		cfg.MySQL.User = "root"
	}
	if cfg.MySQL.MaxOpenConns == 0 {
		cfg.MySQL.MaxOpenConns = 10
	}
	if cfg.MySQL.MaxIdleConns == 0 {
		cfg.MySQL.MaxIdleConns = 5
	}
	if cfg.MySQL.ConnMaxLifetime == 0 {
		cfg.MySQL.ConnMaxLifetime = time.Hour
	}

	// Proxy 默认值
	if cfg.Proxy.SignMethod == "" {
		cfg.Proxy.SignMethod = "md5"
	}
	if cfg.Proxy.Version == "" {
		cfg.Proxy.Version = "1.0"
	}
	if cfg.Proxy.Timeout == 0 {
		cfg.Proxy.Timeout = 5 * time.Minute
	}
	if cfg.Proxy.ClusterSyncCycle == 0 {
		cfg.Proxy.ClusterSyncCycle = 5 * time.Minute
	}
}

// LoadFromFileOrEmpty 从文件加载配置，如果文件不存在返回空配置
func LoadFromFileOrEmpty(filePath string) *Config {
	cfg, err := LoadFromFile(filePath)
	if err != nil {
		klog.V(1).Infof("Failed to load config file %s: %v, using default config", filePath, err)
		cfg = &Config{}
		setDefaults(cfg)
	}
	return cfg
}

