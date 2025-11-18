package models

// ProbeItemExecutionDetail 巡检项 item 详情表
type ProbeItemExecutionDetail struct {
	ID                  uint64 `gorm:"primaryKey;autoIncrement;column:id;type:int(20) unsigned;not null;comment:主键ID"`
	TaskTemplateUUID    string `gorm:"column:task_template_uuid;type:varchar(255);not null;default:'';comment:任务模板cr的UUID"`
	ExecutionRecordName string `gorm:"column:execution_record_name;type:varchar(255);not null;default:'';comment:任务模板名+时间戳"`
	ClusterCode         string `gorm:"column:cluster_code;type:varchar(255);not null;default:'';comment:集群code"`
	ProbeName           string `gorm:"column:probe_name;type:varchar(255);not null;default:'';comment:实际创建的job名"`
	ItemName            string `gorm:"column:item_name;type:varchar(255);not null;default:'';comment:实际执行程序的item名"`
	ExecutionStatus     int8   `gorm:"column:execution_status;type:tinyint;not null;default:0;comment:item执行状态"`
	ErrorMsg            string `gorm:"column:error_msg;type:text;comment:错误信息"`
	FixAdvice           string `gorm:"column:fix_advice;type:text;comment:修复建议"`
}

// TableName 指定表名
func (ProbeItemExecutionDetail) TableName() string {
	return "probe_item_execution_detail"
}

// 详情状态常量
const (
	ItemExecutionStatusInit    int8 = 0
	ItemExecutionStatusRunning int8 = 1
	ItemExecutionStatusPass    int8 = 2
	ItemExecutionStatusWarning int8 = 3
	ItemExecutionStatusError   int8 = 4
	ItemExecutionStatusUnknown int8 = 5
)

