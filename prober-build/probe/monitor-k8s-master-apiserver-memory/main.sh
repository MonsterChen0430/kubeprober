#!/bin/bash -x

kubectl probe  node   /checkers/monitor-k8s-master-apiserver-memory/master-apiserver-memory.sh $component