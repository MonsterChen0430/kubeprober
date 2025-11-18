package v1

import (
	"bytes"
	"github.com/gosuri/uitable"
	"html/template"
	"sort"
	"strconv"
)

const Format = `
<style>
    table, th, td {
        border: 1px solid;
        border-collapse: collapse;
    }

    ul li {
        padding: 10px 0px;
    }

    th, td {
        padding: 4px 14px;
    }
</style>

<h3>巡检报告</h3>
<ul>
    <li>本次巡检项列表</li>
    <table>
        <tr>
            <th>巡检项名称</th>
            <th>描述</th>
        </tr>
        {{ $first := index . 0}}
        {{ range $k ,$v  := $first.Spec.Probes  }}

        <tr>
            <td>{{$v.Name}}</td>
            <td>{{$v.Description}}</td>
        </tr>
        {{ end }}

    </table>
    <li>巡检概要</li>
    <table>
        <tr>
            <th>集群名称</th>
            <th>巡检项数量</th>
            <th>检查条目数</th>
            <th>ERROR数</th>
            <th>WARN数</th>
            <th>通过率</th>
        </tr>
        {{ range $k,$v := . }}
        <tr>
            <td>{{$v.Spec.Cluster}}</td>
            <td>{{$v.Spec.Result.ProbeCount}}</td>
            <td>{{$v.Spec.Result.ItemsCount}}</td>
            <td>{{$v.Spec.Result.ErrorCount}}</td>
            <td>{{$v.Spec.Result.WarningCount}}</td>
            <td>{{$v.Spec.Result.PassingRate}}%</td>
        </tr>
        {{ end }}

    </table>
    {{ range $k,$v := . }}
    <li>{{$v.Spec.Cluster}}集群</li>
    <table>
        <tr>
            <th>巡检项名称</th>
            <th>检查项</th>
            <th>状态</th>
            <th>信息</th>
            <th>建议</th>
        </tr>
        {{ range $b,$c := .Status.Checkers }}
        <tr>
            <td>{{$c.ProbeName}}</td>
            <td>{{$c.Name}}</td>
        {{ if eq $c.Status "ERROR"}}
            <td  bgcolor="#FF5050">{{$c.Status}}</td>
        {{ else if eq $c.Status "WARN" }}
            <td bgcolor="#FFEF00">{{$c.Status}}</td>
        {{ else if eq $c.Status "INFO" }}
            <td bgcolor="#6BA5DD">{{$c.Status}}</td>
        {{ else if eq $c.Status "PASS" }}
            <td bgcolor="#45F745">{{$c.Status}}</td>
        {{end}}
            <td>{{$c.Message}}</td>
            <td>{{$c.Advice}}</td>
        </tr>
        {{ end }}
    </table>
    {{ end }}
</ul>
`

// FormatWithTerminalStyle  command line style
func (in ProbeReport) FormatWithTerminalStyle() string {
	cluster := in.Spec.Cluster

	result := uitable.New()
	result.MaxColWidth = 45
	result.Wrap = true
	rs := in.Spec.Result
	result.AddRow("CLUSTER", cluster, "PROBE_COUNT", rs.ProbeCount, "CHECK_ITEMS", rs.ItemsCount,
		"ERROR_COUNT", rs.ErrorCount, "WARNING_COUNT", rs.WarningCount, "PASS_RATE", strconv.Itoa(rs.PassingRate)+"%")
	table := uitable.New()
	table.MaxColWidth = 45
	table.Wrap = true
	table.AddRow("CLUSTER", "PROBE_NAME", "CHECKER", "STATUS", "MESSAGE", "ADVICE")
	uitable.NewRow()
	checkers := in.Status.Checkers
	sort.Slice(checkers, func(i, j int) bool {
		s1, s2 := checkers[i].Status, checkers[j].Status
		return s1.Priority() >= s2.Priority()
	})
	for _, checker := range in.Status.Checkers {
		table.AddRow(cluster, checker.ProbeName, checker.Name, checker.Status, checker.Message, checker.Advice)
	}
	return result.String() + "\n" + table.String()
}

// FormatWithHtmlTemplate format with specific template
func (in ProbeReport) FormatWithHtmlTemplate() string {
	// todo html template should be used
	return in.FormatWithTerminalStyle()
}

type ProbeReports []*ProbeReport

func (in ProbeReports) FormatByHtmlTemplate() []byte {
	//tmp, _ := template.ParseFiles("../../../../templates/report.html")
	//tmp, _ := template.ParseFiles("/templates/report.html")
	in.Sort(true)
	tmp, _ := template.New("").Parse(Format)
	var buf = bytes.NewBuffer([]byte{})
	_ = tmp.Execute(buf, in)
	return buf.Bytes()
}

// Sort  Desc 根据严重等级降序  false 升序
func (in ProbeReports) Sort(Desc bool) {
	for i := range in {
		checkers := in[i].Status.Checkers
		sort.Slice(checkers, func(i, j int) bool {
			check1, check2 := checkers[i], checkers[j]
			if Desc {
				return check1.Status.Priority() >= check2.Status.Priority()
			} else {
				return check1.Status.Priority() < check2.Status.Priority()
			}
		})
		in[i].Status.Checkers = checkers
	}

}
