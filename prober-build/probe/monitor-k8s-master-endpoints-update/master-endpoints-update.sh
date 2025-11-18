#!/bin/bash -x
#检查endpoints是否不更新，若不更新则报警

Hostname=`hostname`
Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    exit 0
fi
file_log="/tmp/check_endpoints_update.log"
> ${file_log}
sudo kubectl  logs kube-controller-manager-$(hostname)  -n kube-system --tail=100|grep -v Event| egrep -i 'Cannot change NodeName|Failed to update endpoint' > ${file_log}
num=`cat ${file_log}|wc -l`
now_time=`date +%Y%m%d%H%M`
if [ ${num} -ne 0 ];then
    cp ${file_log} ${file_log}_${now_time}
    output="主机:[$Hostname],Critical,Pod endpoints update was failed,Please check the alarm information: ${file_log}_${now_time}" 
    echo master_endpoints_update error $output 请检查集群Endpoints资源是否正常更新
    exit 0
else
    output="主机:[$Hostname],OK,Business as usual"
    echo master_endpoints_update info $output ======
    exit 0
fi