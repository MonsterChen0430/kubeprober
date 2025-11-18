#!/bin/bash -x

component=$(cat /opt/probe-config | grep component | awk -F ': ' '{print $2}')
kubectl probe  node   /checkers/monitor-k8s-master-component-exist/master-component-exist.sh $component