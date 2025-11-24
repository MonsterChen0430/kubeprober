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

package options

import (
	"time"

	"github.com/spf13/pflag"
	"gitlab.myhexin.com/k8s/kubeprober/cmd/probe-master/config"
)

type ProbeMasterOptions struct {
	MetricsAddr             string
	PprofAddr               string
	HealthProbeAddr         string
	EnableLeaderElection    bool
	EnablePprof             bool
	EnableProbeTaskTimeout  bool
	LeaderElectionNamespace string
	Namespace               string
	CreateDefaultPool       bool
	Version                 bool
	ProbeMasterListenAddr   string
	ReconnectCount          int
	GCProbeReport           string
	GCProbe                 string
	AppKey                  string
	Secret                  string
	ProxyChannelUrl         string
	PaasHost                string
	HttpTimeout             time.Duration
	ClusterSyncCycle        time.Duration
	MySQL                   MySQLOptions

	// 配置文件路径
	ConfigFile string

	// 配置（从文件加载或命令行参数）
	Config *config.Config
}

type MySQLOptions struct {
	Enable          bool           `yaml:"enable" json:"enable" mapstructure:"enable"`
	Host            string         `yaml:"host" json:"host" mapstructure:"host"`
	Port            *int           `yaml:"port,omitempty" json:"port,omitempty" mapstructure:"port"`
	User            *string        `yaml:"user,omitempty" json:"user,omitempty" mapstructure:"user"`
	Password        *string        `yaml:"password,omitempty" json:"password,omitempty" mapstructure:"password"`
	Database        string         `yaml:"database" json:"database" mapstructure:"database"`
	MaxOpenConns    *int           `yaml:"maxOpenConns,omitempty" json:"maxOpenConns,omitempty" mapstructure:"maxOpenConns"`
	MaxIdleConns    *int           `yaml:"maxIdleConns,omitempty" json:"maxIdleConns,omitempty" mapstructure:"maxIdleConns"`
	ConnMaxLifetime *time.Duration `yaml:"connMaxLifetime,omitempty" json:"connMaxLifetime,omitempty" mapstructure:"connMaxLifetime"`
}

// NewProbeMasterOptions creates a new NewProbeMasterOptions with a default config.
func NewProbeMasterOptions() *ProbeMasterOptions {
	o := &ProbeMasterOptions{
		MetricsAddr:             ":8081",
		PprofAddr:               ":8091",
		HealthProbeAddr:         ":8001",
		EnableLeaderElection:    false,
		EnablePprof:             false,
		EnableProbeTaskTimeout:  false,
		LeaderElectionNamespace: "kube-system",
		Namespace:               "default",
		CreateDefaultPool:       false,
		ProbeMasterListenAddr:   ":8088",
		ReconnectCount:          3,
		GCProbe:                 "168h", // 1week
		GCProbeReport:           "336h", // 2week
		ClusterSyncCycle:        5 * time.Minute,
		HttpTimeout:             5 * time.Minute,
		MySQL: MySQLOptions{
			Enable: false,
			// 可选字段不设置默认值，使用 nil 表示未设置，将在 InitDB 中设置默认值
		},
		Config: &config.Config{},
	}

	// 设置默认值
	setConfigDefaults(o.Config)

	return o
}

// setConfigDefaults 设置配置默认值
func setConfigDefaults(cfg *config.Config) {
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

// LoadConfig 加载配置文件
func (o *ProbeMasterOptions) LoadConfig() error {
	if o.ConfigFile == "" {
		// 没有配置文件，使用默认值
		o.Config = &config.Config{}
		setConfigDefaults(o.Config)
		return nil
	}

	cfg, err := config.LoadFromFile(o.ConfigFile)
	if err != nil {
		return err
	}

	o.Config = cfg

	// 如果命令行参数没有设置，则使用配置文件中的值
	// 注意：这里需要在 AddFlags 之后，命令行参数解析之前调用
	// 所以实际的合并逻辑在 PostParseMySQLFlags 中处理

	return nil
}

// MergeConfigToMySQL 将配置文件中的 MySQL 配置合并到 MySQLOptions（如果命令行参数未设置）
func (o *ProbeMasterOptions) MergeConfigToMySQL() {
	if o.Config == nil || !o.Config.MySQL.Enable {
		return
	}

	// 如果命令行参数没有设置，则使用配置文件中的值
	if o.MySQL.Host == "" && o.Config.MySQL.Host != "" {
		o.MySQL.Host = o.Config.MySQL.Host
	}
	if o.MySQL.Database == "" && o.Config.MySQL.Database != "" {
		o.MySQL.Database = o.Config.MySQL.Database
	}
	if o.MySQL.Port == nil && o.Config.MySQL.Port != 0 {
		port := o.Config.MySQL.Port
		o.MySQL.Port = &port
	}
	if o.MySQL.User == nil && o.Config.MySQL.User != "" {
		user := o.Config.MySQL.User
		o.MySQL.User = &user
	}
	if o.MySQL.Password == nil && o.Config.MySQL.Password != "" {
		password := o.Config.MySQL.Password
		o.MySQL.Password = &password
	}
	if o.MySQL.MaxOpenConns == nil && o.Config.MySQL.MaxOpenConns != 0 {
		maxOpenConns := o.Config.MySQL.MaxOpenConns
		o.MySQL.MaxOpenConns = &maxOpenConns
	}
	if o.MySQL.MaxIdleConns == nil && o.Config.MySQL.MaxIdleConns != 0 {
		maxIdleConns := o.Config.MySQL.MaxIdleConns
		o.MySQL.MaxIdleConns = &maxIdleConns
	}
	if o.MySQL.ConnMaxLifetime == nil && o.Config.MySQL.ConnMaxLifetime != 0 {
		connMaxLifetime := o.Config.MySQL.ConnMaxLifetime
		o.MySQL.ConnMaxLifetime = &connMaxLifetime
	}
	// Enable 字段：如果配置文件启用了，且命令行没有显式设置，则启用
	if o.Config.MySQL.Enable {
		o.MySQL.Enable = true
	}
}

// ValidateOptions validates YurtAppOptions
func ValidateOptions(options *ProbeMasterOptions) error {
	// TODO
	return nil
}

// AddFlags returns flags for a specific yurthub by section name
func (o *ProbeMasterOptions) AddFlags(fs *pflag.FlagSet) {
	fs.StringVar(&o.MetricsAddr, "metrics-addr", o.MetricsAddr, "The address the metric endpoint binds to.")
	fs.StringVar(&o.PprofAddr, "pprof-addr", o.PprofAddr, "The address the pprof binds to.")
	fs.StringVar(&o.HealthProbeAddr, "health-probe-addr", o.HealthProbeAddr, "The address the healthz/readyz endpoint binds to.")
	fs.BoolVar(&o.EnableLeaderElection, "enable-leader-election", o.EnableLeaderElection, "Whether you need to enable leader election.")
	fs.BoolVar(&o.EnableProbeTaskTimeout, "enable-probe-task-timeout", o.EnableProbeTaskTimeout, "Whether you need to stop dest-cluster probe and clear related resources when probe task timeout.")
	fs.BoolVar(&o.EnablePprof, "enable-pprof", o.EnablePprof, "Enable pprof for controller manager.")
	fs.StringVar(&o.LeaderElectionNamespace, "leader-election-namespace", o.LeaderElectionNamespace, "This determines the namespace in which the leader election configmap will be created, it will use in-cluster namespace if empty.")
	fs.StringVar(&o.Namespace, "namespace", o.Namespace, "Namespace if specified restricts the manager's cache to watch objects in the desired namespace. Defaults to all namespaces.")
	fs.BoolVar(&o.CreateDefaultPool, "create-default-pool", o.CreateDefaultPool, "Create default cloud/edge pools if indicated.")
	fs.BoolVar(&o.Version, "version", o.Version, "print the version information.")
	fs.IntVar(&o.ReconnectCount, "reconnect-count", o.ReconnectCount, "reconnect of tunnel")
	fs.StringVar(&o.GCProbeReport, "gc-probe-report", o.GCProbeReport, "ProbeReport and ProbeTask garbage clear duration(e.g. 168h).")
	fs.StringVar(&o.GCProbe, "gc-probe", o.GCProbe, "Probe, ProbeStatus, Job and Pod garbage clear duration(e.g. 336h).")
	fs.StringVar(&o.AppKey, "app-key", o.AppKey, "AppKey, proxy secret")
	fs.StringVar(&o.Secret, "secret", o.Secret, "Secret, proxy secret")
	fs.StringVar(&o.ProxyChannelUrl, "proxy-url", o.ProxyChannelUrl, "ProxyChannelUrl, proxy url.")
	fs.StringVar(&o.PaasHost, "paas-host", o.PaasHost, "PaasHost, paas host")
	fs.DurationVar(&o.HttpTimeout, "proxy-timeout", o.HttpTimeout, "HttpTimeout, for proxy request ")
	fs.DurationVar(&o.ClusterSyncCycle, "cluster-sync-cycle", o.ClusterSyncCycle, "ClusterSyncCycle, duration of cluster sync cycle ")

	// 配置文件路径
	fs.StringVar(&o.ConfigFile, "config", o.ConfigFile, "Path to configuration file (yaml format)")

	// MySQL 命令行参数（可选，用于覆盖配置文件）
	fs.BoolVar(&o.MySQL.Enable, "mysql-enable", o.MySQL.Enable, "Enable MySQL persistence")
	fs.StringVar(&o.MySQL.Host, "mysql-host", o.MySQL.Host, "MySQL host (required if mysql-enable is true)")

	// 可选字段：使用临时变量绑定，解析后通过 PostParseMySQLFlags 设置到指针
	var tempPort int = 3306
	var tempUser string = "root"
	var tempPassword string
	var tempMaxOpenConns int = 10
	var tempMaxIdleConns int = 5
	var tempConnMaxLifetime time.Duration = time.Hour

	fs.IntVar(&tempPort, "mysql-port", tempPort, "MySQL port (default: 3306)")
	fs.StringVar(&tempUser, "mysql-user", tempUser, "MySQL user (default: root)")
	fs.StringVar(&tempPassword, "mysql-password", tempPassword, "MySQL password")
	fs.StringVar(&o.MySQL.Database, "mysql-database", o.MySQL.Database, "MySQL database name (required if mysql-enable is true)")
	fs.IntVar(&tempMaxOpenConns, "mysql-max-open-conns", tempMaxOpenConns, "MySQL max open connections (default: 10)")
	fs.IntVar(&tempMaxIdleConns, "mysql-max-idle-conns", tempMaxIdleConns, "MySQL max idle connections (default: 5)")
	fs.DurationVar(&tempConnMaxLifetime, "mysql-conn-max-lifetime", tempConnMaxLifetime, "MySQL connection max lifetime (default: 1h)")

	// 存储临时变量的引用，在 PostParseMySQLFlags 中使用
	// 注意：这些变量在 flag 解析后会被更新，然后在 PostParseMySQLFlags 中检查是否被设置
	_ = tempPort
	_ = tempUser
	_ = tempPassword
	_ = tempMaxOpenConns
	_ = tempMaxIdleConns
	_ = tempConnMaxLifetime

	// Proxy 命令行参数（可选，用于覆盖配置文件）
	fs.StringVar(&o.Config.Proxy.Host, "proxy-host", o.Config.Proxy.Host, "Proxy service host")
	fs.StringVar(&o.Config.Proxy.AppKey, "proxy-app-key", o.Config.Proxy.AppKey, "Proxy app key")
	fs.StringVar(&o.Config.Proxy.AppSecret, "proxy-app-secret", o.Config.Proxy.AppSecret, "Proxy app secret")
	fs.StringVar(&o.Config.Proxy.SignMethod, "proxy-sign-method", o.Config.Proxy.SignMethod, "Proxy sign method")
	fs.StringVar(&o.Config.Proxy.Version, "proxy-version", o.Config.Proxy.Version, "Proxy version")
	fs.DurationVar(&o.Config.Proxy.Timeout, "proxy-timeout", o.Config.Proxy.Timeout, "Proxy request timeout")
	fs.DurationVar(&o.Config.Proxy.ClusterSyncCycle, "proxy-cluster-sync-cycle", o.Config.Proxy.ClusterSyncCycle, "Proxy cluster sync cycle")
}

// PostParseMySQLFlags 在 flag 解析后调用，处理可选字段
// 从 flag 中读取值并设置到指针（即使使用默认值也会设置）
func (o *ProbeMasterOptions) PostParseMySQLFlags(fs *pflag.FlagSet) {
	// 从 flag 中读取值（包括默认值和用户设置的值）
	if port, err := fs.GetInt("mysql-port"); err == nil {
		o.MySQL.Port = &port
	}
	if user, err := fs.GetString("mysql-user"); err == nil {
		o.MySQL.User = &user
	}
	// password 特殊处理：只有显式设置时才读取
	if fs.Changed("mysql-password") {
		if password, err := fs.GetString("mysql-password"); err == nil {
			o.MySQL.Password = &password
		}
	}
	if maxOpenConns, err := fs.GetInt("mysql-max-open-conns"); err == nil {
		o.MySQL.MaxOpenConns = &maxOpenConns
	}
	if maxIdleConns, err := fs.GetInt("mysql-max-idle-conns"); err == nil {
		o.MySQL.MaxIdleConns = &maxIdleConns
	}
	if connMaxLifetime, err := fs.GetDuration("mysql-conn-max-lifetime"); err == nil {
		o.MySQL.ConnMaxLifetime = &connMaxLifetime
	}

	// 如果命令行参数没有设置，则使用配置文件中的值
	o.MergeConfigToMySQL()
}
