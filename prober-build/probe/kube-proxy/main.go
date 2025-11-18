package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// output
// kube-proxy状态 info '最近更新时间2022-03-22 08:30:32' '-'
// kube-proxy状态 error 'k8s-dev-12-199 最近更新时间2022-03-21 08:30:32;k8s-dev-12-200 最近更新时间2022-03-22 08:30:32' '请查看k8s-dev-12-199的kube-proxy更新情况'
// kube-proxy状态 error 'k8s-dev-12-199:10256/healthz 接口返回异常 {%s}' '请检查k8s-dev-12-199 kube-proxy 状态'
// kube-proxy状态 warning 'kube-proxy最近更新时间2022-03-22 08:30:32 已超过 2h 没有更新' '建议检查确认'

// 1、找到所有节点
// 2、遍历curl，解析lastUpdated和currentTime并缓存,如果有解析失败的直接 error 告警
// 3、对缓存结果排序
// 4、找到所有与最新更新记录相差超过10min的节点，error 告警
// 5、如果所有节点都超过2h没有更新，并且近2h内有新的Pod创建，error告警

type Level string

const (
	ERROR         Level = "error"
	WARNING       Level = "warning"
	INFO          Level = "info"
	OK            Level = "ok"
	exceptionCode int   = 2
	normalCode    int   = 0
)

type UpdateInfo struct {
	lastUpdate  time.Time
	currentTime time.Time
	node        corev1.Node
	LastUpdate  string `json:"lastUpdated"`
	CurrentTime string `json:"currentTime"`
}

type UpdateInfos []UpdateInfo

var maxSkew int64
var maxPeriod int64

func main() {

	flag.Int64Var(&maxSkew, "maxSkew", 600, "")
	flag.Int64Var(&maxPeriod, "maxPeriod", 7200, "")

	healthFlag := true
	nodes, err, code := listNode()
	if err != nil {
		kubeProxyPrint(ERROR, fmt.Sprintf("获取节点信息异常:%v", err), "检查APIServer是否正常")
		os.Exit(code)
	}
	updateInfos := UpdateInfos{}
	for _, node := range nodes {
		updateInfo, err, _ := parseKubeProxyHealthz(node)
		if err != nil {
			kubeProxyPrint(ERROR, fmt.Sprintf("解析kube-proxy healthz 接口结果失败：%v", err), "检查节点kube-proxy状态及功能")
			healthFlag = false
			continue
		}
		updateInfos = append(updateInfos, updateInfo)
	}
	if len(updateInfos) == 0 {
		kubeProxyPrint(ERROR, "未获取任何 kube-proxy healthz 接口结果", "")
		os.Exit(exceptionCode)
	}

	sort.Slice(updateInfos, func(i, j int) bool {
		if updateInfos[i].lastUpdate.Unix() > updateInfos[j].lastUpdate.Unix() {
			return false
		}
		return true
	})

	latestInfoTime := updateInfos[len(updateInfos)-1].lastUpdate.Unix()
	if time.Now().Unix()-latestInfoTime > maxPeriod {
		kubeProxyPrint(ERROR, fmt.Sprintf("所有kube-proxy在近 %ss 内为更新", maxPeriod), "")
		os.Exit(exceptionCode)
	}

	for _, updateInfo := range updateInfos {
		if latestInfoTime-updateInfo.lastUpdate.Unix() > maxSkew {
			//echo 相差超过10min
			kubeProxyPrint(
				ERROR,
				fmt.Sprintf(
					"节点:%v 更新时间为 %v ,距离节点:%v 最近更新时间: %v 超过%v秒",
					updateInfo.node.Name,
					updateInfo.lastUpdate.Format("2006-01-02 15:04:05"),
					updateInfos[len(updateInfos)-1].node.Name,
					updateInfos[len(updateInfos)-1].lastUpdate.Format("2006-01-02 15:04:05"),
					maxSkew),
				"建议检查节点%v")
			healthFlag = false
			continue
		}
		break
	}

	if healthFlag {
		kubeProxyPrint(OK, "", "")
		os.Exit(normalCode)
	}
	os.Exit(exceptionCode)
}

func parseKubeProxyHealthz(node corev1.Node) (UpdateInfo, error, int) {
	ui := UpdateInfo{}
	ip := ""
	for _, address := range node.Status.Addresses {
		if address.Type == corev1.NodeInternalIP {
			ip = address.Address
		}
	}
	resp, err := http.Get(fmt.Sprintf("http://%s:10256/healthz", ip))
	if err != nil {
		return UpdateInfo{}, err, exceptionCode
	}
	b, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return UpdateInfo{}, err, exceptionCode
	}
	err = json.Unmarshal(b, &ui)
	if err != nil {
		return UpdateInfo{}, err, exceptionCode
	}
	if ui.LastUpdate == "" || ui.CurrentTime == "" {
		return UpdateInfo{}, fmt.Errorf("解析healthz接口响应失败：%v", string(b)), exceptionCode
	}
	layout := "2006-01-02 15:04:05.999999999 -0700 MST"
	r := regexp.MustCompile(` m=(.)+`)
	lastUpdateTime, _ := time.Parse(layout, strings.Replace(ui.LastUpdate, string(r.Find([]byte(ui.LastUpdate))), "", -1))
	currentTime, _ := time.Parse(layout, strings.Replace(ui.LastUpdate, string(r.Find([]byte(ui.LastUpdate))), "", -1))
	ui.lastUpdate = lastUpdateTime
	ui.currentTime = currentTime
	ui.node = node
	return ui, err, normalCode
}

func listNode() ([]corev1.Node, error, int) {
	client, err, code := newClient()
	if err != nil {
		return nil, err, code
	}

	requirement, err := labels.NewRequirement("ecs", selection.NotIn, []string{"true"})
	if err != nil {
		return nil, err, code
	}
	notSelector := labels.NewSelector().Add(*requirement)
	nodeList, err := client.CoreV1().Nodes().List(v1.ListOptions{
		LabelSelector: notSelector.String(),
	})
	if err != nil {
		return nil, err, code
	}
	return nodeList.Items, nil, normalCode
}

func newClient() (*kubernetes.Clientset, error, int) {
	var (
		err        error
		config     *rest.Config
		kubeconfig *string
	)
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	flag.Parse()
	if config, err = rest.InClusterConfig(); err != nil {
		if config, err = clientcmd.BuildConfigFromFlags("", *kubeconfig); err != nil {
			return nil, err, exceptionCode
		}
	}
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err, exceptionCode
	}

	return clientset, nil, normalCode
}

func kubeProxyPrint(level Level, msg, suggestion string) {
	if msg == "" {
		msg = "-"
	}
	if suggestion == "" {
		suggestion = "-"
	}
	fmt.Printf("kube-proxy %s %s %s\n", level, msg, suggestion)
}
