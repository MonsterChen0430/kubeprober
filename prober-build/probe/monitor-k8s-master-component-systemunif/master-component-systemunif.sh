#!/bin/bash -x

Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    exit 0
fi
whitelist=$1

if [[ -s /tmp/pod-information ]];then
    important=`sudo egrep  "($whitelist)" /tmp/pod-information | egrep -v 'local-volume-provisioner|InvalidImageName|Terminating|ImagePullBackOff|ErrImagePull|Completed|Evicted|ceph-osd|NAME' | awk '{split($4,A,"/");if(A[1]!=A[2]) print $1,$2}' | xargs ## xargs`
    if [ -n "$important" ];then
        output="$hostname Critical,The $important for the cluster important component is not functioning normally" 
        echo master_component_systemunif error $output 应用状态异常
        exit 0
    else
        output="$hostname OK,The POD for the cluster important component is functioning normally"
        echo master_component_systemunif info $output ======
        exit 0
    fi
fi