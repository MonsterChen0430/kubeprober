#!/bin/bash -x
sudo rm -f /tmp/component-pod.error
component=$1
component=$(echo $component|sed 's/,/\'$'\n''/g')
if [[ ! -n component ]];then
    component="
    k8s-dashboard-api
    k8s-event
    log-pilot
    coredns
    kube-apiserver
    kube-controller-manager
    kube-proxy
    kube-scheduler
    metrics-server
    node-local-dns
    prometheus-alertmanager
    prometheus-kube-state-metrics
    prometheus-node-exporter
    prometheus-server
    "
fi

Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    exit 0
fi
for i in `echo $component`;do
    grep $i /tmp/pod-information > /dev/null 2>&1
    if [ $? != 0 ];then
        echo $i >> /tmp/component-pod.error
    fi
done
if [  -s /tmp/component-pod.error ];then
    output="Critical,`cat /tmp/component-pod.error | xargs ## xargs` is Not exsit";
    echo master_component_exist error $output 请检查系统组件状态
    exit 0
else
    output="OK,component-pod [ $component ] is ok"
    echo master_component_exist info $output ======
    exit 0
fi
