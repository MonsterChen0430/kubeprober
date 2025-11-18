#!/bin/bash -x

masters=`kubectl get node -l node-role.kubernetes.io/master= --no-headers -owide |awk '{print $1 " " $6}'`


function apiserver_health() {
  masters=`kubectl get node -l node-role.kubernetes.io/master= --no-headers -owide |awk '{print $1 "," $6}'`

  for master in ${masters[@]};
  do
     #echo $master
     arr=(${master//,/ })
     node_name=${arr[0]}
     node_ip=${arr[1]}
     msg=`curl -k -s -S   https://${node_ip}:6443/healthz 2>/tmp/${node_ip}-apiserver.error`
     errMsg=$(< /tmp/${node_ip}-apiserver.error)
     if [[ -z $msg ]];
     then
       echo "apiserver_${node_name}" "error" "$errMsg"
     elif [[ ${msg} == "ok" ]];
     then
       echo "apiserver_${node_name}" "$msg" "$errMsg"
     else
       echo "apiserver_${node_name}" "error"  "$msg"
     fi
  done
}

# execute
apiserver_health
