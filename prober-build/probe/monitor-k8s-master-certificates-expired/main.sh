#!/bin/bash -x

kubectl probe  node   /checkers/monitor-k8s-master-certificates-expired/master-certificates-expired.sh $component