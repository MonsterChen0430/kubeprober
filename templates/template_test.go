package templates

import (
	"bytes"
	"fmt"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	"html/template"
	"io/fs"
	"io/ioutil"
	"testing"
)

func TestName(t *testing.T) {
	reports := []kubeproberv1.ProbeReport{}
	reports = append(reports, genProbeReport("nodecheck"))
	reports = append(reports, genProbeReport("apiserver-health"))
	tmp, _ := template.ParseFiles("D:\\repo\\gitrepo\\kubeprober\\templates\\report.html")
	var buf = bytes.NewBuffer([]byte{})
	fmt.Println(tmp.Execute(buf, reports))
	fmt.Println(buf.String(), "-------------")
	ioutil.WriteFile("demo.html", buf.Bytes(), fs.ModePerm)
}
func genProbeReport(name string) kubeproberv1.ProbeReport {
	report := kubeproberv1.ProbeReport{}
	report.Name = name
	report.Spec.Cluster = name
	report.Spec.Probes = []kubeproberv1.ProbeInner{
		{Name: name + "1", Description: name + "description"},
		{Name: name + "2", Description: name + "description"},
	}
	report.Spec.Result = kubeproberv1.ProbeReportResult{
		ProbeCount:   10,
		ItemsCount:   11,
		ErrorCount:   11,
		WarningCount: 11,
		PassingRate:  90,
	}
	report.Status.Checkers = []kubeproberv1.ProbeCheckerStatus{
		{ProbeName: name + "1", Name: name + "demo1", Status: "ERROR", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "2", Name: name + "demo2", Status: "ERROR", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "3", Name: name + "demo3", Status: "WARN", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "4", Name: name + "demo4", Status: "WARN", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "5", Name: name + "demo5", Status: "INFO", Message: "出错了！！！！", Advice: "没有建议"},
		{ProbeName: name + "5", Name: name + "demo5", Status: "PASS", Message: "出错了！！！！", Advice: "没有建议"},
	}
	return report
}
