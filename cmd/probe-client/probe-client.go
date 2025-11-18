package main

import (
	"context"
	"fmt"
	"gitlab.myhexin.com/k8s/kubeprober/pkg/client/clientset/versioned"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	client := versioned.NewForConfigOrDie(OutOfClusterConfig("D:\\repo\\gitrepo\\kubeprober\\cmd\\probe-client\\config"))
	probes, err := client.KubeproberV1().Probes("default").List(context.Background(), metav1.ListOptions{})

	fmt.Println(err)
	fmt.Println(probes)
}
func OutOfClusterConfig(path string) *rest.Config {
	kubeConfig, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		fmt.Println(err)
	}
	return kubeConfig
}
