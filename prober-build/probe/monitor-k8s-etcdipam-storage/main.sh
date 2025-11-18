#!/bin/bash -x

kubectl probe  node   /checkers/monitor-k8s-etcdipam-storage/etcdipam-storage.sh $component