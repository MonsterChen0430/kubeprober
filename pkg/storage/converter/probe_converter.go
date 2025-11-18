package converter

import (
	"fmt"
	"time"

	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/storage/models"
)

// ConvertProbeTaskToExecutionRecord 将 ProbeTask 转为执行记录
func ConvertProbeTaskToExecutionRecord(task *kubeproberv1.ProbeTask, executionRecordName string) *models.ProbeExecutionRecord {
	record := &models.ProbeExecutionRecord{
		TaskTemplateUUID:    string(task.UID),
		ExecutionRecordName: executionRecordName,
		TaskDescription:     task.Spec.Description,
		ProbeNum:            len(task.Spec.Probes),
		ExecutionTimestamp:  time.Now(),
		UpdateTimestamp:     time.Now(),
	}

	switch task.Status.State {
	case kubeproberv1.STATE_INIT:
		record.ExecutionStatus = models.ExecutionStatusInit
	case kubeproberv1.STATE_RUNNING:
		record.ExecutionStatus = models.ExecutionStatusRunning
	case kubeproberv1.STATE_FINISH:
		record.ExecutionStatus = models.ExecutionStatusSuccess
	case kubeproberv1.STATE_FAILURE:
		record.ExecutionStatus = models.ExecutionStatusFailed
	case kubeproberv1.STATE_TIMEOUT:
		record.ExecutionStatus = models.ExecutionStatusTimeout
	default:
		record.ExecutionStatus = models.ExecutionStatusInit
	}

	if task.Status.StartTime != nil {
		record.ExecutionTimestamp = task.Status.StartTime.Time
	}
	if task.Status.EndTime != nil {
		record.UpdateTimestamp = task.Status.EndTime.Time
	}

	// 计算统计信息
	if task.Status.ClusterComplete != nil {
		totalItems := 0
		completedItems := 0
		for _, clusterMap := range task.Status.ClusterComplete {
			for _, completed := range clusterMap {
				totalItems++
				if completed {
					completedItems++
				}
			}
		}
		record.ItemNum = totalItems
		if totalItems > 0 {
			record.SuccessRate = float64(completedItems) / float64(totalItems) * 100
		}
	}

	// 计算 warning 和 error 数量（需要从 ProbeReport 中获取，这里先设为0，后续在同步结果时更新）
	record.WarningItemNum = 0
	record.ErrorItemNum = 0

	return record
}

// ConvertProbeReportToItemDetails 将 ProbeReport 转换为详情
func ConvertProbeReportToItemDetails(taskTemplateUUID, executionRecordName, clusterCode string, report *kubeproberv1.ProbeReport) []*models.ProbeItemExecutionDetail {
	details := make([]*models.ProbeItemExecutionDetail, 0, len(report.Status.Checkers))

	for _, checker := range report.Status.Checkers {
		detail := &models.ProbeItemExecutionDetail{
			TaskTemplateUUID:    taskTemplateUUID,
			ExecutionRecordName: executionRecordName,
			ClusterCode:         clusterCode,
			ProbeName:           checker.ProbeName,
			ItemName:            checker.Name,
			ErrorMsg:            checker.Message,
			FixAdvice:           checker.Advice,
		}

		switch checker.Status {
		case kubeproberv1.CheckerStatusPass, kubeproberv1.CheckerStatusInfo:
			detail.ExecutionStatus = models.ItemExecutionStatusPass
		case kubeproberv1.CheckerStatusWARN:
			detail.ExecutionStatus = models.ItemExecutionStatusWarning
		case kubeproberv1.CheckerStatusError:
			detail.ExecutionStatus = models.ItemExecutionStatusError
		case kubeproberv1.CheckerStatusUNKNOWN:
			detail.ExecutionStatus = models.ItemExecutionStatusUnknown
		default:
			detail.ExecutionStatus = models.ItemExecutionStatusInit
		}

		details = append(details, detail)
	}

	return details
}

// GenerateExecutionRecordName 生成执行记录名（使用任务名和创建时间戳）
func GenerateExecutionRecordName(taskName string, creationTime time.Time) string {
	return fmt.Sprintf("%s-%d", taskName, creationTime.Unix())
}

// CalculateStatisticsFromReports 从 ProbeReport 列表计算统计数据
func CalculateStatisticsFromReports(reports []*kubeproberv1.ProbeReport) (itemNum, warningNum, errorNum int, successRate float64) {
	totalItems := 0
	warningItems := 0
	errorItems := 0
	passItems := 0

	for _, report := range reports {
		for _, checker := range report.Status.Checkers {
			totalItems++
			switch checker.Status {
			case kubeproberv1.CheckerStatusWARN:
				warningItems++
			case kubeproberv1.CheckerStatusError:
				errorItems++
			case kubeproberv1.CheckerStatusPass, kubeproberv1.CheckerStatusInfo:
				passItems++
			}
		}
	}

	if totalItems > 0 {
		successRate = float64(passItems) / float64(totalItems) * 100
	}

	return totalItems, warningItems, errorItems, successRate
}
