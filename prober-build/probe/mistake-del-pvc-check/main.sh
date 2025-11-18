#!/bin/bash

#cluster_name=`kubectl get node -owide --no-headers |grep master |tail -n 1|awk '{print $1}'|awk -F '-' '{print $1"-"$2}'`
pvc_count=`kubectl get pvc -A|grep Terminating|wc -l`


if [[ $pvc_count -gt 0 ]];then
   echo "mistake-del-pvc-check" "error" "集群存在误删除pvc,请查看" "执行kubectl get pvc -A|grep Terminating查看"
else
   echo "mistake-del-pvc-check" "ok" "-" "-"

fi
