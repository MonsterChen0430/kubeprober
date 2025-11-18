#!/bin/bash -x
#检测ip是否冲突

Hostname=`hostname`
ls -l /etc/cni/net.d/00-thscni.* >/dev/null 2>&1
if [[ $? -eq 0 ]];then
    contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
    if [[ $contro_manager_leader != $(hostname) ]];then
        exit 0
    fi
    file_log="/tmp/check_ip_conflict.log"
    node_ip=`sudo cat /usr/local/nagios/libexec/allnode.txt|awk -F '.' '{print $1"."$2"."$3".*"}'|sort|uniq|xargs|sed 's/ /|/g'`
    sudo cat /tmp/pod-information | egrep -v "prometheus\|k8s-manager\|kube-system"|egrep -v "${node_ip}"| grep Running|awk '{print $5}'|sort |uniq -c |sort -n -k 1|grep -vE 'none|IP'|awk '$1 > 1 {print $0}' > ${file_log}
    num=`cat ${file_log}|wc -l`
    #num="1"
    now_time=`date +%Y%m%d%H%M`
    if [ ${num} -ne 0 ];then
        cp ${file_log} ${file_log}_${now_time}
        output="主机:[$Hostname],CRITICAL,Pod IP conflict,Please check the alarm information : ${file_log}_${now_time}" 
        echo master_ip_conflict error $output 请检查IP冲突的Pod并释放某一实例
        exit 0
    else
        output="主机:[$Hostname],OK,Business as usual"
        echo master_ip_conflict info $output ======
        exit 0
    fi

else
    exit 0
fi