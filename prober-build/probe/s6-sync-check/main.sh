#!/bin/bash

kubectl get pod -l name=nsenter -nkubeprober -ocustom-columns=:.metadata.name,:.spec.nodeName 2>/dev/null > /tmp/nsenter-list
label_values=($(echo $@) )
dashboard_ip=`kubectl get svc -nk8s-manager -lapp=k8s-dashboard-api --no-headers |awk 'NR==1{print $3}' 2>/dev/null`
data=
for label in ${label_values[@]};
do
  data=${data}"${label}"
done
args=`echo ${label_values[@]} | sed 's/\ /,/g'`
curl -XGET  http://${dashboard_ip}:8086/api/v1/pod/lifecycle/data --data ${args} 2>/dev/null > /tmp/pod-detail-data
data=(`cat /tmp/pod-detail-data`)
last_app=pod_detail
for pod_detail in ${data[@]};
do
  message=
  pod_detail_arr=(${pod_detail//,/ })
  app=${pod_detail_arr[0]}
  node=${pod_detail_arr[1]}
  containers_detail=(${pod_detail_arr[2]//;/ })
  nsenter_pod=`cat /tmp/nsenter-list |grep ${node} |awk '{print $1}'`
  for container_detail in ${containers_detail[@]};
  do
    container_detail_arr=(${container_detail//=/ })
    container_name=${container_detail_arr[0]}
    container_id=${container_detail_arr[1]}
    kubectl exec -i $nsenter_pod -nkubeprober -- sh -c  'tail -n 1 $(docker inspect '${container_id}'  |jq -r .[].GraphDriver.Data.MergedDir)/etc/s6/init/init-stage3|grep -q s6-sync 2>/dev/null' 2>/dev/null
    if [[ $? != 0 ]];
      then
        continue
      fi
      message=${message}"(${CLUSTER})集群(${container_name})容器使用s6-sync存在问题;"
  done
  if [[ -n $message  ]];
  then
      echo "$app" "ERROR" "$message" "请升级基础镜像"
  else
      echo "$app" "PASS"  "(${CLUSTER})集群正常" "-"
  fi
done
