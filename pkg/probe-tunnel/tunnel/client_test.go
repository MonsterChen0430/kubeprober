package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/rancher/remotedialer"
	"gitlab.myhexin.com/k8s/kubeprober/apistructs"
	kubeproberv1 "gitlab.myhexin.com/k8s/kubeprober/pkg/apis/kubeprober/v1"
	"io/ioutil"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/version"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/klog"
	"math/rand"
	"net/http"
	"net/url"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"testing"
	"time"
)

func TestClient(t *testing.T) {
	MockServer(context.Background(), &Config{
		Debug:           false,
		ProbeMasterAddr: "http://localhost:8088",
		ClusterName:     "dev",
		SecretKey:       "123",
	})
}
func OutOfClusterConfig(path string) *rest.Config {
	kubeConfig, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		fmt.Println(err)
	}
	return kubeConfig
}
func heartBeatMock(heartBeatAddr string, clusterName string, secretKey string) error {
	ctx := context.Background()
	var rsp *http.Response
	var err error
	var version *version.Info
	var nodes *v1.NodeList
	var checkerStatus string
	var caData []byte

	//if k8sRestClient, clientset, config, err = MockClientSet(); err != nil {
	//	return err
	//}
	if version, err = clientset.ServerVersion(); err != nil {
		return err
	}
	if nodes, err = clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{}); err != nil {
		return err
	}

	if checkerStatus, err = getCheckerStatus(k8sRestClient); err != nil {
		return err
	}

	caData, err = ioutil.ReadFile(k8sConfig.CAFile)
	if err != nil {
		klog.Errorf("could not find ca file %+v\n", err)
	}

	hbData := apistructs.HeartBeatReq{
		Name:           clusterName,
		SecretKey:      secretKey,
		Address:        k8sConfig.Host,
		ProbeNamespace: metav1.NamespaceDefault,
		CaData:         base64.StdEncoding.EncodeToString(caData),
		CertData:       base64.StdEncoding.EncodeToString(k8sConfig.CertData),
		KeyData:        base64.StdEncoding.EncodeToString(k8sConfig.KeyData),
		Token:          base64.StdEncoding.EncodeToString([]byte(k8sConfig.BearerToken)),
		Version:        version.String(),
		NodeCount:      len(nodes.Items),
		Checkers:       checkerStatus,
	}
	json_data, _ := json.Marshal(hbData)
	if rsp, err = http.Post(heartBeatAddr, "application/json", bytes.NewBuffer(json_data)); err != nil {
		return err
	}
	body, _ := ioutil.ReadAll(rsp.Body)
	if rsp.StatusCode != http.StatusOK {
		return errors.New(string(body))
	}
	rsp.Body.Close()
	return nil
}
func MockClientSet() (client.Client, *kubernetes.Clientset, *rest.Config, error) {
	var err error
	var config *rest.Config

	config = OutOfClusterConfig("D:\\repo\\gitrepo\\kubeprober\\cmd\\probe-master\\app\\config")

	config.AcceptContentTypes = "application/json"
	if clientset, err = kubernetes.NewForConfig(config); err != nil {
		return nil, nil, nil, err
	}

	scheme := runtime.NewScheme()
	kubeproberv1.AddToScheme(scheme)
	k8sRestClient, err = client.New(config, client.Options{Scheme: scheme})
	if err != nil {
		return nil, nil, nil, err
	}

	return k8sRestClient, clientset, config, nil
}
func MockServer(ctx context.Context, cfg *Config) {
	var clusterDialEndpoint string
	var clusterHeartBeatEndpoint string
	var clusterName string
	var err error

	if k8sRestClient, clientset, k8sConfig, err = MockClientSet(); err != nil {
		return
	}

	if cfg.ClusterName == "" {
		if clusterName, err = getClusterName(clientset); err != nil {
			klog.Error("[probe tunnel] clusterName is not set or configmaps dice-cluster-info not found")
			return
		}
	} else {
		clusterName = cfg.ClusterName
	}

	headers := http.Header{
		"X-Cluster-Name": {clusterName},
		"Secret-Key":     {cfg.SecretKey},
	}

	u, err := url.Parse(cfg.ProbeMasterAddr)
	if err != nil {
		klog.Errorf("[tunnel-client] get probe-master addr error: %+v\n", err)
		return
	}
	switch u.Scheme {
	case "http":
		clusterDialEndpoint = "ws://" + u.Host + u.Path + dailEndPointSuffix
		clusterHeartBeatEndpoint = "http://" + u.Host + u.Path + heartBeatEndPointSuffix
	case "https":
		clusterDialEndpoint = "wss://" + u.Host + u.Path + dailEndPointSuffix
		clusterHeartBeatEndpoint = "https://" + u.Host + u.Path + heartBeatEndPointSuffix
	}

	go func() {
		for {
			select {
			case <-time.After(30 * time.Second):
				if err := heartBeatMock(clusterHeartBeatEndpoint, clusterName, cfg.SecretKey); err != nil {
					klog.Errorf("[heartbeat] send heartbeat request error: %+v\n", err)
					break
				}
			}
		}
	}()
	for {
		remotedialer.ClientConnect(ctx, clusterDialEndpoint, headers, nil, func(proto, address string) bool {
			switch proto {
			case "tcp":
				return true
			case "unix":
				return address == "/var/run/docker.sock"
			case "npipe":
				return address == "//./pipe/docker_engine"
			}
			return false
		}, onConnect)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(rand.Int()%10) * time.Second):
			// retry connect after sleep a random time
		}
	}
}
