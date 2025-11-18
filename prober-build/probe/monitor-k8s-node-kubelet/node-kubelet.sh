#!/bin/bash -x

Hostname=`hostname`
sudo systemctl status kubelet | grep "Active: active (running)" > /dev/null
if [ $(echo $?) -ne 0 ];then
    output="主机:[$Hostname],Critical,The kubelet is Not normal"
    echo ${Hostname}_node_kubelet error $output 请检查节点Kubelet运行状态
    exit 0
else
    output="主机:[$Hostname],OK,The kubelet is normal"
    echo ${Hostname}_node_kubelet info $output ======
    exit 0
fi