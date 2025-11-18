#!/bin/bash -x
# master上监控node节点是否Ready

Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
  echo ${Hostname}_node_state ok 当前主机非主节点 ======
  exit 0
fi
notready_nodes=$(sudo kubectl get node | grep "NotReady" | awk '{print $1}' | xargs echo)
if [ -n "$notready_nodes" ];then
  output="主机:[$Hostname],Critical,$notready_nodes is NotReady"
  echo ${Hostname}_node_state error $output 请查看该Node的运行状态
  exit 0
else
  output="主机:[$Hostname],OK,All nodes are Ready"
  echo ${Hostname}_node_state info $output ======
  exit 0
fi