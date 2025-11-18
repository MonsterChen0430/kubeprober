package main

import (
	"fmt"

	"github.com/sirupsen/logrus"

	proberchecker "gitlab.myhexin.com/k8s/kubeprober/pkg/probe-checker"
	"gitlab.myhexin.com/k8s/kubeprober/probers/k8s/control-plane/config"
	svc "gitlab.myhexin.com/k8s/kubeprober/probers/k8s/control-plane/deplyment_service_checker"
	dns "gitlab.myhexin.com/k8s/kubeprober/probers/k8s/control-plane/dns_resolution_checker"
)

func main() {
	var (
		err error
		s   *svc.DeployServiceChecker
		d   *dns.DnsChecker
	)

	defer func() {
		if err != nil {
			panic(err)
		}
	}()

	// load config
	config.Load()
	err = config.ParseConfig()
	if err != nil {
		err = fmt.Errorf("parse config failed, error: %v", err)
		return
	}
	// check log debug level
	if config.Cfg.Debug {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Debug("DEBUG MODE")
	}

	// create checkers
	// deployment service checker
	s, err = svc.NewChecker()
	if err != nil {
		err = fmt.Errorf("new deployment service checker failed, error: %v", err)
		return
	}

	// dns checker
	d, err = dns.NewChecker()
	if err != nil {
		err = fmt.Errorf("new dns checker failed, error: %v", err)
		return
	}

	// run checkers
	err = proberchecker.RunCheckers(proberchecker.CheckerList{s, d})
	if err != nil {
		err = fmt.Errorf("run deployment service checker failed, error: %v", err)
		return
	}
	logrus.Infof("run deployment service checker successfully")
}
