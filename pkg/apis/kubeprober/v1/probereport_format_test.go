package v1

import (
	"fmt"
	"testing"
)

func TestProbeReportFormat(t *testing.T) {
	reports := ProbeReports{}
	reports = append(reports, genProbeReport("nodecheck"))
	reports = append(reports, genProbeReport("apiserver-health"))
	fmt.Println(string(reports.FormatByHtmlTemplate()))
}

func genProbeReport(name string) *ProbeReport {
	report := &ProbeReport{}
	report.Name = name
	report.Spec.Cluster = name
	report.Spec.Result = ProbeReportResult{
		ProbeCount:   10,
		ItemsCount:   11,
		ErrorCount:   11,
		WarningCount: 11,
		PassingRate:  90,
	}
	report.Status.Checkers = []ProbeCheckerStatus{
		{ProbeName: name + "4", Name: name + "demo4", Status: "WARN", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "7", Name: name + "demo5", Status: "PASS", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "3", Name: name + "demo3", Status: "WARN", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "1", Name: name + "demo1", Status: "ERROR", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "2", Name: name + "demo2", Status: "ERROR", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "5", Name: name + "demo5", Status: "WARN", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "6", Name: name + "demo5", Status: "INFO", Message: "出错了！！！！", Advice: "没有建议"},
	}
	return report
}
