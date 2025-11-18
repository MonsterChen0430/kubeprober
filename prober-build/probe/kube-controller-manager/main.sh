#!/bin/bash -x

function kube_controller_manager_health() {
  masters=`kubectl get node -l node-role.kubernetes.io/master= --no-headers -owide |awk '{print $1 "," $6}'`
  for master in ${masters[@]};
  do
     arr=(${master//,/ })
     node_name=${arr[0]}
     node_ip=${arr[1]}
     po=$(kubectl get pods -nkubeprober -l name=nsenter --no-headers -owide 2>>/tmp/${node_ip}-kube_controller_manager.error| grep $node_name | awk '{print $1}')
     if [ -z "$po" ]; then
       echo "kube_controller_manager_${node_name}" "warn" "not found pod 'nsenter', so could not GET https://127.0.0.1:10257/healthz for kube_controller_manager" "-"
       continue
     fi
     msg=$(kubectl exec -it -nkubeprober $po -- sh -c "curl -k -s -S https://127.0.0.1:10257/healthz" 2>>/tmp/${node_ip}-kube_controller_manager.error)
     errMsg=$(< /tmp/${node_ip}-kube_controller_manager.error)
     if [[ -z $msg ]]; then
       echo "kube_controller_manager_${node_name}" "error" "$errMsg"  "请查看${node_name}节点kube_controller_manager容器状态"
     elif [[ ${msg} == "ok" ]]; then
       echo "kube_controller_manager_${node_name}" "info" "$msg" "-"
     else
       echo "kube_controller_manager_${node_name}" "error"  "$msg"   "请查看${node_name}节点kube_controller_manager容器状态"
     fi
  done
}

function kube_controller_manager_leader_elect() {
  version14="Major:\"1\", Minor:\"14\""
  version21="Major:\"1\", Minor:\"21\""
  version=`kubectl version | grep "Server Version"`
  if [[ $version =~ $version14 ]]
  then
    leader_elect=`kubectl get ep -nkube-system kube-controller-manager -o json | jq -r '.metadata.annotations."control-plane.alpha.kubernetes.io/leader"'`
    leader=`echo ${leader_elect} | jq .holderIdentity`
    acquire_time=`echo ${leader_elect} | jq .acquireTime`
    renew_time=`echo ${leader_elect} | jq .renewTime`
    leader_transitions=`echo ${leader_elect} | jq .leaderTransitions`
    echo "kube_controller_manager-leader" "info"  "kube_controller_manager-${leader}" "-"
    echo "kube_controller_manager-acquire_time" "info"  "${acquire_time}" "-"
    echo "kube_controller_manager-renew_time" "info"  "${renew_time}" "-"
    echo "kube_controller_manager-leader_transitions" "info"  "${leader_transitions}" "-"
  elif [[ $version =~ $version21 ]]
  then
    leader=`kubectl get lease -nkube-system kube-controller-manager -o json | jq .spec.holderIdentity`
    acquire_time=`kubectl get lease -nkube-system kube-controller-manager -o json | jq .spec.acquireTime`
    renew_time=`kubectl get lease -nkube-system kube-controller-manager -o json | jq .spec.renewTime`
    leader_transitions=`kubectl get lease -nkube-system kube-controller-manager -o json | jq .spec.leaseTransitions`
    echo "kube_controller_manager-leader" "info"  "kube_controller_manager-${leader}" "-"
    echo "kube_controller_manager-acquire_time" "info"  "${acquire_time}" "-"
    echo "kube_controller_manager-renew_time" "info"  "${renew_time}" "-"
    echo "kube_controller_manager-leader_transitions" "info"  "${leader_transitions}" "-"
  else
    echo "kube_controller_manager-version" "warn"  "${version} kubernetes version is not 1.14 or 1.21" "-"
  fi
}

# execute
kube_controller_manager_health
kube_controller_manager_leader_elect