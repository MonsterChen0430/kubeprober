#!/bin/bash -x
whiteList=$(cat /opt/probe-config | grep component-whitelist | awk '{print $2}')
kubectl probe  node   /checkers/monitor-k8s-master-component-systemunif/master-component-systemunif.sh $whiteList