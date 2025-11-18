package deployment_service_checker

import (
	"gitlab.myhexin.com/k8s/kubeprober/probers/k8s/control-plane/config"
)

var cfg *config.Conf

func init() {
	cfg = &config.Cfg
}
