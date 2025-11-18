package models

import (
	"time"
)

// ProbeExecutionRecord 巡检项执行记录表
type ProbeExecutionRecord struct {
	ID                  uint64    `gorm:"primaryKey;autoIncrement;column:id;type:int(20) unsigned;not null;comment:主键ID"`
	TaskTemplateUUID    string    `gorm:"column:task_template_uuid;type:varchar(255);not null;default:'';comment:任务模板cr的UUID"`
	ExecutionRecordName string    `gorm:"column:execution_record_name;type:varchar(255);not null;default:'';comment:任务模板名+时间戳"`
	ExecutionStatus     int8      `gorm:"column:execution_status;type:tinyint;not null;default:0;comment:任务执行状态"`
	ExecutionTimestamp  time.Time `gorm:"column:execution_timestamp;type:timestamp;not null;default:CURRENT_TIMESTAMP;comment:执行时间"`
	UpdateTimestamp     time.Time `gorm:"column:update_timestamp;type:timestamp;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
	TaskDescription     string    `gorm:"column:task_description;type:text;comment:任务简述"`
	ProbeNum            int       `gorm:"column:probe_num;type:int(20);not null;default:0;comment:巡检项数量"`
	ItemNum             int       `gorm:"column:item_num;type:int(20);not null;default:0;comment:巡检项item数量"`
	WarningItemNum      int       `gorm:"column:warning_item_num;type:int(20);not null;default:0;comment:巡检项中结果为warning的item数量"`
	ErrorItemNum        int       `gorm:"column:error_item_num;type:int(20);not null;default:0;comment:巡检项中结果为error的item数量"`
	SuccessRate         float64   `gorm:"column:success_rate;type:decimal(5,2);not null;default:0.0;comment:通过率"`
}

// TableName 指定表名
func (ProbeExecutionRecord) TableName() string {
	return "probe_execution_record"
}

// 执行状态常量
const (
	ExecutionStatusInit    int8 = 0
	ExecutionStatusRunning int8 = 1
	ExecutionStatusSuccess int8 = 2
	ExecutionStatusFailed  int8 = 3
	ExecutionStatusTimeout int8 = 4
)

