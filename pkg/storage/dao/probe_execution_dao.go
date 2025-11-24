package dao

import (
	"database/sql"

	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage/models"
)

// ProbeExecutionDAO 巡检执行记录 DAO
type ProbeExecutionDAO struct {
	db *sql.DB
}

// NewProbeExecutionDAO 创建 DAO
func NewProbeExecutionDAO(db *sql.DB) *ProbeExecutionDAO {
	return &ProbeExecutionDAO{db: db}
}

// CreateExecutionRecord 创建执行记录
func (d *ProbeExecutionDAO) CreateExecutionRecord(record *models.ProbeExecutionRecord) error {
	query := `
INSERT INTO probe_execution_record
  (task_template_uuid, execution_record_name, execution_status, execution_timestamp, task_description,
   probe_num, item_num, warning_item_num, error_item_num, success_rate)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  execution_status=VALUES(execution_status),
  execution_timestamp=VALUES(execution_timestamp),
  task_description=VALUES(task_description),
  probe_num=VALUES(probe_num),
  item_num=VALUES(item_num),
  warning_item_num=VALUES(warning_item_num),
  error_item_num=VALUES(error_item_num),
  success_rate=VALUES(success_rate)`

	_, err := d.db.Exec(query,
		record.TaskTemplateUUID,
		record.ExecutionRecordName,
		record.ExecutionStatus,
		record.ExecutionTimestamp,
		record.TaskDescription,
		record.ProbeNum,
		record.ItemNum,
		record.WarningItemNum,
		record.ErrorItemNum,
		record.SuccessRate,
	)
	return err
}

// UpdateExecutionRecord 更新执行记录
func (d *ProbeExecutionDAO) UpdateExecutionRecord(record *models.ProbeExecutionRecord) error {
	query := `
UPDATE probe_execution_record
SET execution_status=?, task_description=?, probe_num=?, item_num=?,
    warning_item_num=?, error_item_num=?, success_rate=?, update_timestamp=CURRENT_TIMESTAMP
WHERE task_template_uuid=? AND execution_record_name=?`
	_, err := d.db.Exec(query,
		record.ExecutionStatus,
		record.TaskDescription,
		record.ProbeNum,
		record.ItemNum,
		record.WarningItemNum,
		record.ErrorItemNum,
		record.SuccessRate,
		record.TaskTemplateUUID,
		record.ExecutionRecordName,
	)
	return err
}

// GetExecutionRecord 获取指定执行记录
func (d *ProbeExecutionDAO) GetExecutionRecord(taskTemplateUUID, executionRecordName string) (*models.ProbeExecutionRecord, error) {
	query := `
SELECT id, task_template_uuid, execution_record_name, execution_status, execution_timestamp,
       update_timestamp, task_description, probe_num, item_num, warning_item_num, error_item_num, success_rate
FROM probe_execution_record WHERE task_template_uuid=? AND execution_record_name=?`
	row := d.db.QueryRow(query, taskTemplateUUID, executionRecordName)

	record := &models.ProbeExecutionRecord{}
	err := row.Scan(
		&record.ID,
		&record.TaskTemplateUUID,
		&record.ExecutionRecordName,
		&record.ExecutionStatus,
		&record.ExecutionTimestamp,
		&record.UpdateTimestamp,
		&record.TaskDescription,
		&record.ProbeNum,
		&record.ItemNum,
		&record.WarningItemNum,
		&record.ErrorItemNum,
		&record.SuccessRate,
	)
	if err != nil {
		return nil, err
	}
	return record, nil
}

// ListExecutionRecords 列出执行记录
func (d *ProbeExecutionDAO) ListExecutionRecords(taskTemplateUUID string, limit, offset int) ([]*models.ProbeExecutionRecord, int64, error) {
	countQuery := `SELECT COUNT(*) FROM probe_execution_record`
	args := make([]interface{}, 0)
	where := ""
	if taskTemplateUUID != "" {
		where = " WHERE task_template_uuid=?"
		args = append(args, taskTemplateUUID)
	}

	var total int64
	if err := d.db.QueryRow(countQuery+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
SELECT id, task_template_uuid, execution_record_name, execution_status, execution_timestamp,
       update_timestamp, task_description, probe_num, item_num, warning_item_num, error_item_num, success_rate
FROM probe_execution_record` + where + ` ORDER BY execution_timestamp DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []*models.ProbeExecutionRecord
	for rows.Next() {
		record := &models.ProbeExecutionRecord{}
		if err := rows.Scan(
			&record.ID,
			&record.TaskTemplateUUID,
			&record.ExecutionRecordName,
			&record.ExecutionStatus,
			&record.ExecutionTimestamp,
			&record.UpdateTimestamp,
			&record.TaskDescription,
			&record.ProbeNum,
			&record.ItemNum,
			&record.WarningItemNum,
			&record.ErrorItemNum,
			&record.SuccessRate,
		); err != nil {
			return nil, 0, err
		}
		records = append(records, record)
	}

	return records, total, rows.Err()
}

// CreateItemDetail 创建 item 详情
func (d *ProbeExecutionDAO) CreateItemDetail(detail *models.ProbeItemExecutionDetail) error {
	query := `
INSERT INTO probe_item_execution_detail
  (task_template_uuid, execution_record_name, cluster_code, probe_name, item_name, execution_status, error_msg, fix_advice)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  execution_status=VALUES(execution_status),
  error_msg=VALUES(error_msg),
  fix_advice=VALUES(fix_advice)`

	_, err := d.db.Exec(query,
		detail.TaskTemplateUUID,
		detail.ExecutionRecordName,
		detail.ClusterCode,
		detail.ProbeName,
		detail.ItemName,
		detail.ExecutionStatus,
		detail.ErrorMsg,
		detail.FixAdvice,
	)
	return err
}

// BatchCreateItemDetails 批量创建
func (d *ProbeExecutionDAO) BatchCreateItemDetails(details []*models.ProbeItemExecutionDetail) error {
	if len(details) == 0 {
		return nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}

	query := `
INSERT INTO probe_item_execution_detail
  (task_template_uuid, execution_record_name, cluster_code, probe_name, item_name, execution_status, error_msg, fix_advice)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  execution_status=VALUES(execution_status),
  error_msg=VALUES(error_msg),
  fix_advice=VALUES(fix_advice)`

	stmt, err := tx.Prepare(query)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, detail := range details {
		if _, err := stmt.Exec(
			detail.TaskTemplateUUID,
			detail.ExecutionRecordName,
			detail.ClusterCode,
			detail.ProbeName,
			detail.ItemName,
			detail.ExecutionStatus,
			detail.ErrorMsg,
			detail.FixAdvice,
		); err != nil {
			tx.Rollback()
			return err
		}

	}
	return tx.Commit()
}

// GetItemDetails 获取 item 详情
func (d *ProbeExecutionDAO) GetItemDetails(taskTemplateUUID, executionRecordName string) ([]*models.ProbeItemExecutionDetail, error) {
	query := `
SELECT id, task_template_uuid, execution_record_name, cluster_code, probe_name, item_name,
       execution_status, error_msg, fix_advice
FROM probe_item_execution_detail
WHERE task_template_uuid=? AND execution_record_name=?`
	rows, err := d.db.Query(query, taskTemplateUUID, executionRecordName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []*models.ProbeItemExecutionDetail
	for rows.Next() {
		detail := &models.ProbeItemExecutionDetail{}
		if err := rows.Scan(
			&detail.ID,
			&detail.TaskTemplateUUID,
			&detail.ExecutionRecordName,
			&detail.ClusterCode,
			&detail.ProbeName,
			&detail.ItemName,
			&detail.ExecutionStatus,
			&detail.ErrorMsg,
			&detail.FixAdvice,
		); err != nil {
			return nil, err
		}
		details = append(details, detail)
	}
	return details, rows.Err()
}

// GetItemDetailsByCluster 根据集群获取
func (d *ProbeExecutionDAO) GetItemDetailsByCluster(taskTemplateUUID, executionRecordName, clusterCode string) ([]*models.ProbeItemExecutionDetail, error) {
	query := `
SELECT id, task_template_uuid, execution_record_name, cluster_code, probe_name, item_name,
       execution_status, error_msg, fix_advice
FROM probe_item_execution_detail
WHERE task_template_uuid=? AND execution_record_name=? AND cluster_code=?`

	rows, err := d.db.Query(query, taskTemplateUUID, executionRecordName, clusterCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []*models.ProbeItemExecutionDetail
	for rows.Next() {
		detail := &models.ProbeItemExecutionDetail{}
		if err := rows.Scan(
			&detail.ID,
			&detail.TaskTemplateUUID,
			&detail.ExecutionRecordName,
			&detail.ClusterCode,
			&detail.ProbeName,
			&detail.ItemName,
			&detail.ExecutionStatus,
			&detail.ErrorMsg,
			&detail.FixAdvice,
		); err != nil {
			return nil, err
		}
		details = append(details, detail)
	}
	return details, rows.Err()
}
