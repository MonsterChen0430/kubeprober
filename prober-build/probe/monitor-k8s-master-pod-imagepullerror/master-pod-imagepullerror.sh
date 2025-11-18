#!/bin/bash -x

Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
   exit 0
fi
pod=`sudo egrep ErrImagePull\|ImagePullBackOff /tmp/pod-information | awk '{print $1,$2}'| xargs ## xargs`
sudo egrep -q "ErrImagePull|ImagePullBackOff" /tmp/pod-information
if [ $? -eq 0 ];then
    output="Critical,The $pod could not pull image"
    echo master_pod_imagepullerror error $output 请处理镜像拉取报错的Pod
    exit 0
else
    output="OK,All pod have been pulled to image"
    echo master_pod_imagepullerror info $output ======
    exit 0
fi