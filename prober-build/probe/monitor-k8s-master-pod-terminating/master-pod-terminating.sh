#!/bin/bash -x
# 监控Terminating状态的Pod数量

Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    exit 0
fi
    Terminating_node=`sudo egrep Terminating /tmp/pod-information | awk '{print $1,$2,$6}' | awk '{a[$3]++}END{for(i in a){print i,a[i]}}' | awk '$2>=20{print $1}'`
for node in ${Terminating_node}
    do
    sudo kubectl get node -owide $node | grep NotReady >/dev/null 2>&1
    if [[ $? -eq 0 ]] && [[ -n ${node} ]] ;then
      sudo kubectl get pod -owide -A | grep -w "$node" | grep Terminating | awk '{print $1,$2}' | xargs -r -n2 sudo kubectl  delete pod --force --grace-period=0 -n
    fi
done
count=$(sudo grep Terminating /tmp/pod-information | wc -l)
if [ "${count}" -ge 40 ];then
    output="Critical,Terminating pod number is ${count},This is not normal"
    echo master_pod_terminating error $output 请处理集群未正常销毁的Pod
    exit 0
else
    output="OK,Terminating pod number is ${count},This is normal."
    echo master_pod_terminating info $output ======
    exit 0
fi