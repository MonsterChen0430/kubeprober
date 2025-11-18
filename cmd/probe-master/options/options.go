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
	}

	return o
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
}

// PostParseMySQLFlags 在 flag 解析后调用，处理可选字段
// 如果某个 flag 被设置了，从 flag 中读取值并设置到指针；否则保持 nil（使用默认值）
func (o *ProbeMasterOptions) PostParseMySQLFlags(fs *pflag.FlagSet) {
	// 检查哪些 flag 被设置了，如果设置了则从 flag 中读取值
	if fs.Changed("mysql-port") {
		if port, err := fs.GetInt("mysql-port"); err == nil {
			o.MySQL.Port = &port
		}
	}
	if fs.Changed("mysql-user") {
		if user, err := fs.GetString("mysql-user"); err == nil {
			o.MySQL.User = &user
		}
	}
	if fs.Changed("mysql-password") {
		if password, err := fs.GetString("mysql-password"); err == nil {
			o.MySQL.Password = &password
		}
	}
	if fs.Changed("mysql-max-open-conns") {
		if maxOpenConns, err := fs.GetInt("mysql-max-open-conns"); err == nil {
			o.MySQL.MaxOpenConns = &maxOpenConns
		}
	}
	if fs.Changed("mysql-max-idle-conns") {
		if maxIdleConns, err := fs.GetInt("mysql-max-idle-conns"); err == nil {
			o.MySQL.MaxIdleConns = &maxIdleConns
		}
	}
	if fs.Changed("mysql-conn-max-lifetime") {
		if connMaxLifetime, err := fs.GetDuration("mysql-conn-max-lifetime"); err == nil {
			o.MySQL.ConnMaxLifetime = &connMaxLifetime
		}
	}
}
