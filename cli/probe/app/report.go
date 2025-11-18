package app

import (
	"context"
	"fmt"
	"github.com/gosuri/uitable"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"gitlab.myhexin.com/k8s/kubeprober/cli/probe/tunnel-client/clusterdialer"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog"
	"os"
	"path/filepath"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sort"
	"strconv"
	"strings"
)

func init() {
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		userHomeDir = ""
	}
	kubeConfig := filepath.Join(userHomeDir, ".kube", "config")
	config, err := rest.InClusterConfig()
	if err != nil {
		config, err = clientcmd.BuildConfigFromFlags("", kubeConfig)
		if err != nil {
			klog.Errorf("[remote dialer server] get kubernetes client config error: %+v\n", err)
			return
		}
	}
	scheme := runtime.NewScheme()
	kubeproberv1.AddToScheme(scheme)
	k8sRestClient, err = client.New(config, client.Options{Scheme: scheme})
	if err != nil {
		return
	}
}

var ReportCmd = &cobra.Command{
	Use:   "report",
	Short: "Print probe report of every cluster in probetask or specific cluster",
	Long:  "Print probe report of every cluster in probetask or specific cluster",
	PreRun: func(cmd *cobra.Command, args []string) {
		clusterdialer.SessionInit(masterAddress)

	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return GetReportByTask(taskName, clusterName)
	},
}

func GetReportByTask(taskName, clusterName string) error {

	ctx := context.Background()
	if taskName == "" {
		return errors.New("--task was required")
	}
	nsedName := types.NamespacedName{}
	if strings.Contains(taskName, "/") {
		arr := strings.Split(taskName, "/")
		nsedName.Namespace = arr[0]
		nsedName.Name = arr[1]
	} else {
		fmt.Printf("use default namespace for this probetask %s\n", taskName)
		nsedName.Namespace = metav1.NamespaceDefault
		nsedName.Name = taskName
	}
	task := &kubeproberv1.ProbeTask{}
	// get ProbeTask resource
	if err := k8sRestClient.Get(ctx, nsedName, task); err != nil {
		fmt.Printf("Get cluster info error: %+v\n", err)
		return err
	}
	clusterNames := task.Spec.Cluster
	// get cluster resource
	if inCluster := false; clusterName != "" {
		for _, name := range clusterNames {
			if clusterName == name {
				inCluster = true
				break
			}
		}
		if !inCluster {
			return errors.New(fmt.Sprintf("%s not in task cluster scope : %s", clusterName, clusterNames))
		}
		clusterNames = []string{clusterName}
	}
	var clusters []kubeproberv1.Cluster
	for _, name := range clusterNames {
		var cluster kubeproberv1.Cluster
		if err := k8sRestClient.Get(ctx, types.NamespacedName{Namespace: metav1.NamespaceDefault, Name: name}, &cluster); err != nil {
			return err
		}
		clusters = append(clusters, cluster)
	}
	// 获取所有客户端
	for _, cluster := range clusters {
		c, err := GenerateProbeClient(&cluster)
		if err != nil {
			fmt.Printf("get client failed, cluster: %s ,reason: %s\n", cluster.Name, err)
		}
		namespacedName := types.NamespacedName{
			Name:      taskName,
			Namespace: cluster.Spec.ClusterConfig.ProbeNamespaces,
		}
		// 查询巡检报告
		getProbeReport(ctx, c, cluster.Name, namespacedName)
	}
	return nil
}

func getProbeReport(ctx context.Context, c client.Client, cluster string, namespacedName types.NamespacedName) {
	var report kubeproberv1.ProbeReport
	if err := c.Get(ctx, namespacedName, &report); err != nil {
		fmt.Printf("get report error , cluster: %s,reason: %s\n", cluster, err)
		return
	}
	PrintReport(report)
}
func PrintReport(report kubeproberv1.ProbeReport) {
	cluster := report.Spec.Cluster

	result := uitable.New()
	result.MaxColWidth = 45
	result.Wrap = true
	rs := report.Spec.Result
	result.AddRow("CLUSTER", cluster, "PROBE_COUNT", rs.ProbeCount, "CHECK_ITEMS", rs.ItemsCount,
		"ERROR_COUNT", rs.ErrorCount, "WARNING_COUNT", rs.WarningCount, "PASS_RATE", strconv.Itoa(rs.PassingRate)+"%")
	table := uitable.New()
	table.MaxColWidth = 45
	table.Wrap = true
	table.AddRow("CLUSTER", "PROBE_NAME", "CHECKER", "STATUS", "MESSAGE", "ADVICE")
	uitable.NewRow()
	checkers := report.Status.Checkers
	sort.Slice(checkers, func(i, j int) bool {
		s1, s2 := checkers[i].Status, checkers[j].Status
		return s1.Priority() >= s2.Priority()
	})
	for _, checker := range report.Status.Checkers {
		table.AddRow(cluster, checker.ProbeName, checker.Name, checker.Status, checker.Message, checker.Advice)
	}
	fmt.Println(report.FormatWithHtmlTemplate())
}
