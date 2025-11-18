package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// DBConfig MySQL 连接配置
type DBConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// InitDB 初始化数据库
func InitDB(config *DBConfig) (*sql.DB, error) {
	if config == nil {
		return nil, fmt.Errorf("db config is nil")
	}

	// 验证必填字段
	if config.Host == "" {
		return nil, fmt.Errorf("mysql host is required")
	}
	if config.Database == "" {
		return nil, fmt.Errorf("mysql database is required")
	}

	// 设置默认值
	if config.Port == 0 {
		config.Port = 3306
	}
	if config.User == "" {
		config.User = "root"
	}
	if config.MaxOpenConns == 0 {
		config.MaxOpenConns = 10
	}
	if config.MaxIdleConns == 0 {
		config.MaxIdleConns = 5
	}
	if config.ConnMaxLifetime == 0 {
		config.ConnMaxLifetime = time.Hour
	}

	// 构建 DSN，如果密码为空则只使用用户名
	var dsn string
	if config.Password == "" {
		dsn = fmt.Sprintf("%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			config.User, config.Host, config.Port, config.Database)
	} else {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			config.User, config.Password, config.Host, config.Port, config.Database)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect mysql: %w", err)
	}

	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping mysql: %w", err)
	}

	if err := ensureTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

func ensureTables(db *sql.DB) error {
	executionTable := `
CREATE TABLE IF NOT EXISTS probe_execution_record (
  id int(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  task_template_uuid varchar(255) NOT NULL DEFAULT '' COMMENT '任务模板cr的UUID',
  execution_record_name varchar(255) NOT NULL DEFAULT '' COMMENT '任务模板名+时间戳',
  execution_status tinyint NOT NULL DEFAULT 0 COMMENT '任务执行状态',
  execution_timestamp timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '执行时间',
  update_timestamp timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  task_description text COMMENT '任务简述',
  probe_num int(20) NOT NULL DEFAULT 0 COMMENT '巡检项数量',
  item_num int(20) NOT NULL DEFAULT 0 COMMENT '巡检项item数量',
  warning_item_num int(20) NOT NULL DEFAULT 0 COMMENT '巡检项中结果为warning的item数量',
  error_item_num int(20) NOT NULL DEFAULT 0 COMMENT '巡检项中结果为error的item数量',
  success_rate decimal(5,2) NOT NULL DEFAULT 0.0 COMMENT '通过率',
  PRIMARY KEY (id),
  UNIQUE KEY uniq_key (task_template_uuid, execution_record_name)
) COMMENT='巡检项执行记录表'`

	itemDetailTable := `
CREATE TABLE IF NOT EXISTS probe_item_execution_detail (
  id int(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  task_template_uuid varchar(255) NOT NULL DEFAULT '' COMMENT '任务模板cr的UUID',
  execution_record_name varchar(255) NOT NULL DEFAULT '' COMMENT '任务模板名+时间戳',
  cluster_code varchar(255) NOT NULL DEFAULT '' COMMENT '集群code',
  probe_name varchar(255) NOT NULL DEFAULT '' COMMENT '实际创建的job名',
  item_name varchar(255) NOT NULL DEFAULT '' COMMENT '实际执行程序的item名',
  execution_status tinyint NOT NULL DEFAULT 0 COMMENT 'item执行状态',
  error_msg text COMMENT '错误信息',
  fix_advice text COMMENT '修复建议',
  PRIMARY KEY (id),
  UNIQUE KEY uniq_key (task_template_uuid, execution_record_name, cluster_code, probe_name, item_name)
) COMMENT='巡检项item详情表'`

	if _, err := db.Exec(executionTable); err != nil {
		return fmt.Errorf("create probe_execution_record failed: %w", err)
	}
	if _, err := db.Exec(itemDetailTable); err != nil {
		return fmt.Errorf("create probe_item_execution_detail failed: %w", err)
	}
	return nil
}
