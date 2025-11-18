#!/bin/bash -x

Hostname=`hostname`
masters=`kubectl get node -l node-role.kubernetes.io/master= --no-headers -owide 2>/dev/null |awk '{print $1}' `
if ! echo -e "${Hostname}" | grep -q -Fx "$masters";then
  exit 0
fi 

limit_memory=`sudo cat /etc/kubernetes/manifests/kube-apiserver.yaml  | grep limits -A 2 | grep memory | awk '{print $2}' | sed -e 's/"//g;s/Gi//g'`

if [[ -z $limit_memory ]];then
  limit_memory=`sudo grep MemTotal /proc/meminfo |awk '{print $2}' | xargs -n 1 sh -c  'echo "scale=0;$0/1024/1024"|bc'`
fi

apiserver_pid=`sudo ps aux | grep apiserver | grep crt | awk '{print $2}' | sort |head -n 1`
sudo echo "" | telnet 127.0.0.1 6443 2>&1 | grep 'Escape character' >/dev/null 2>&1
if [[ $? -ne 0 ]] || [[ -z $apiserver_pid ]];then
    output="主机:[$Hostname],Critical,kube-apiserver-$(hostname)异常"
    echo ${Hostname}_apiserver_memory error $output 请尽快查看节点APIServer
    exit 0
else
    rss_memory=`grep -r VmRSS /proc/$apiserver_pid/status | awk '{print $2}' | xargs -n 1 sh -c 'echo "scale=2;$0/1024/1024"|bc'`
    memory_rate=`echo "$rss_memory $limit_memory" | xargs -n 2 sh -c 'echo "scale=1;$0/$1*100"|bc'`
    if [[ $(echo "$memory_rate >= 80.0"|bc) -eq 1 ]];then
        output="主机:[$Hostname],Critical,apiserver内存使用率过高,已达到${memory_rate}%,请查看"
        echo ${Hostname}_apiserver_memory error $output 请尽快查看节点APIServer
        exit 0    
    else
        output="主机:[$Hostname],Ok,kube-apiserver-$(hostname)正常"
        echo ${Hostname}_apiserver_memory info $output ======
        exit 0
    fi
fi