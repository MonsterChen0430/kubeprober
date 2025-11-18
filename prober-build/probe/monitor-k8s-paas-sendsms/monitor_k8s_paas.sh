function monitor_k8s_node_softirq() {
cat > /usr/local/nagios/libexec/monitor-k8s-node-softirq.sh <<\EOF
#!/bin/bash
uuid="zCdH81kcConDYys2Wx4zN"
Hostname=`hostname`
nics=`ifconfig | egrep "^(e|p).*RUNNING.*" | awk -F: '{print $1}'`
ok_msg=""
critical_msg=""
machine_type=$(sudo dmidecode --type 38 | grep IPMI | cut -d' ' -f1)
    if [ "$machine_type" != "IPMI" ];then
        output="主机:[$Hostname],Ok,Kvm does not support softirq."
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
        exit 0
    fi
if sudo systemctl is-active irqbalance &> /dev/null;then
    output="主机:[$Hostname],Critical,irqbalance service is running."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
fi
for nic in $nics;do
    irq_nums=`grep "${nic}-" /proc/interrupts | cut -d: -f1 | awk '{print $1}'`
    irq_number=$(echo $irq_nums | awk '{print NF}')
    irq_bind_repeate=$(grep ${nic}- /proc/interrupts  | cut -d: -f1 | while read i; do cat /proc/irq/$i/smp_affinity_list; done | sort -n  -k1 | uniq -d)
    irq_bind_num=$(echo $irq_bind_cpu | awk '{print NF}')
    if [ -z $irq_bind_repeate ];then
        ok_msg="$nic softirq binding correct;"$ok_msg
    else
        critical_msg="$nic softirq binding incorrect;"$critical_msg
    fi
done
if [ -n "$critical_msg" ] ;then
    output="主机:[$Hostname],Critical,$critical_msg"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],Ok,$ok_msg"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-node-softirq.sh ; then
   md5='5ec81804189e7949c31d43aaed32e69d'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-node-softirq.sh | awk '{print $1}'`
   if [[ $md5 != $md5_file ]];then
       monitor_k8s_node_softirq
       echo 'monitor_k8s_node_softirq' 'info' '-' 'monitor-k8s-node-softirq监控文件已自动下发'
   else
       echo 'monitor_k8s_node_softirq' 'ok' '-' '-'
   fi
else
   monitor_k8s_node_softirq
   echo 'monitor_k8s_node_softirq' 'error' '-' 'monitor-k8s-node-softirq监控文件不存在,已自动下发'
fi


function monitor_k8s_node_kubelet() {
cat > /usr/local/nagios/libexec/monitor-k8s-node-kubelet.sh <<\EOF
#!/bin/bash
uuid="3K3pnQlUv6Lg4fMeNeFe3"
Hostname=`hostname`
sudo systemctl status kubelet | grep "Active: active (running)" > /dev/null
if [ $(echo $?) -ne 0 ];then
    output="主机:[$Hostname],Critical,The kubelet is Not normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,The kubelet is normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-node-kubelet.sh ; then
   md5='08a9ec24bac4227eb32a8677c7bf504e'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-node-kubelet.sh | awk '{print $1}'`
   if [[ $md5 != $md5_file ]];then
       monitor_k8s_node_kubelet
       echo 'monitor_k8s_node_kubelet' 'info' '-' 'monitor-k8s-node-kubelet监控文件已自动下发'
   else
       echo 'monitor_k8s_node_kubelet' 'ok' '-' '-'
   fi
else
   monitor_k8s_node_kubelet
   echo 'monitor_k8s_node_kubelet' 'error' '-' 'monitor-k8s-node-kubelet监控文件不存在,已自动下发'
fi


function monitor_k8s_node_docker() {
cat > /usr/local/nagios/libexec/monitor-k8s-node-docker.sh <<\EOF
#!/bin/bash
#https://www.cnblogs.com/xwxz/p/13554777.html
#根据docker info来判断docker是否正常运行。docker运行成功时docker info返回值为0.否则相反。
uuid="MZ17te0doxPSoF-DAtF8N"
Hostname=`hostname`
sudo docker info &>/dev/null
if [ $(echo $?) -ne 0 ];then
    output="主机:[$Hostname],Critical,The docker is Not normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,The docker is normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-node-docker.sh ; then
   md5='cc3bd8fcd0c075a29cdc5b595986e8b0'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-node-docker.sh | awk '{print $1}'`
   if [[ $md5 != $md5_file ]];then
       monitor_k8s_node_docker
       echo 'monitor_k8s_node_docker' 'info' '-' 'monitor-k8s-node-docker监控文件已自动下发'
   else
       echo 'monitor_k8s_node_docker' 'ok' '-' '-'
   fi
else
   monitor_k8s_node_docker
   echo 'monitor_k8s_node_docker' 'error' '-' 'monitor-k8s-node-docker监控文件不存在,已自动下发'
fi


function monitor_k8s_node_cert_expired() {
cat > /usr/local/nagios/libexec/monitor-k8s-node-cert-expired.sh <<\EOF
#!/bin/bash
uuid="7tMgRi1HJO0tgttLVvNp7"
Hostname=`hostname`
crt_file=/var/lib/kubelet/pki/kubelet-client-current.pem
end_date=$(sudo openssl x509 -in ${crt_file} -noout -dates|grep notAfter|awk -F'=' '{print $2}')
now=$[$(date '+%s' --date "${end_date}")-$(date '+%s')]
days=$[${now}/24/3600]
if [ "${days}" -gt 15 ];then
    output="主机:[$Hostname],the cert will be expired in ${days} days."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
else
    output="主机:[$Hostname],the cert will be expired in ${days} days."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-node-cert-expired.sh ; then
   md5='09a35b398b161aad5cc59b6061b451d9'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-node-cert-expired.sh | awk '{print $1}'`
   if [[ $md5 != $md5_file ]];then
       monitor_k8s_node_cert_expired
       echo 'monitor_k8s_node_cert_expired' 'info' '-' 'monitor-k8s-node-cert-expired监控文件已自动下发'
   else
       echo 'monitor_k8s_node_cert_expired' 'ok' '-' '-'
   fi
else
   monitor_k8s_node_cert_expired
   echo 'monitor_k8s_node_cert_expired' 'error' '-' 'monitor-k8s-node-cert-expired监控文件不存在,已自动下发'
fi


function monitor_k8s_node_br0mac() {
cat > /usr/local/nagios/libexec/monitor-k8s-node-br0mac.sh <<\EOF
#!/bin/bash
uuid="txVrrWlvPuBf8TvROfdyM"
Hostname=`hostname`
sudo ip a show br0 > /dev/null 2>&1
if [[ $? -eq 0 ]];then
network=`ip addr|grep 'master br0'|grep -v veth|awk -F ': ' '{print $2}'|head -1`
a=`ifconfig $network | grep ether | awk '{print $2}'`
b=`ifconfig br0 | grep ether | awk '{print $2}'`
if [ $a = $b ];then
    output="主机:[$Hostname],Ok,br0 is bound mac"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
else
    output="主机:[$Hostname],Critical,br0 is not bound mac"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
fi
else
    output="主机:[$Hostname],Ok,Kvm does not support softirq"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-node-br0mac.sh ; then
   md5='a38e932123ab9745dbb3dbf1b2585b93'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-node-br0mac.sh | awk '{print $1}'`
   if [[ $md5 != $md5_file ]];then
       monitor_k8s_node_br0mac
       echo 'monitor_k8s_node_br0mac' 'info' '-' 'monitor-k8s-node-br0mac监控文件已自动下发'
   else
       echo 'monitor_k8s_node_br0mac' 'ok' '-' '-'
   fi
else
   monitor_k8s_node_br0mac
   echo 'monitor_k8s_node_br0mac' 'error' '-' 'monitor-k8s-node-br0mac监控文件不存在,已自动下发'   
fi


function monitor_k8s_master_pod_terminating() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-pod-terminating.sh <<\EOF
#!/bin/bash
# 监控Terminating状态的Pod数量
uuid="dfnk9UehsBg2PhmnW7oNg"
Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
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
    output="主机:[$Hostname],Critical,Terminating pod number is ${count},This is not normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,Terminating pod number is ${count},This is normal."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-pod-terminating.sh; then
   md5='7d8ee3b5f906e928de55db23a06985bc'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-pod-terminating.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_pod_terminating
        echo 'monitor_k8s_master_pod_terminating' 'info' '-' 'monitor-k8s-master-pod-terminating监控文件已自动下发'
    else
        echo 'monitor_k8s_master_pod_terminating' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_pod_terminating
    echo 'monitor_k8s_master_pod_terminating' 'error' '-' 'monitor-k8s-master-pod-terminating监控文件不存在,已自动下发'    
fi


function monitor_k8s_master_pod_imagepullerror() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-pod-imagepullerror.sh <<\EOF
#!/bin/bash
uuid="IOtof2I6WTjJoZhmSGwGos"
Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
pod=`sudo egrep ErrImagePull\|ImagePullBackOff /tmp/pod-information | awk '{print $1,$2}'| xargs ## xargs`
sudo egrep -q "ErrImagePull|ImagePullBackOff" /tmp/pod-information
if [ $? -eq 0 ];then
    output="主机:[$Hostname],Critical,The $pod could not pull image"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,All pod have been pulled to image"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-pod-imagepullerror.sh; then
   md5='4b28eac58e132e2d2b7c4440d66783c7'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-pod-imagepullerror.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_pod_imagepullerror
        echo 'monitor_k8s_master_pod_imagepullerror' 'info' '-' 'monitor-k8s-master-pod-imagepullerror监控文件已自动下发'
    else
        echo 'monitor_k8s_master_pod_imagepullerror' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_pod_imagepullerror
    echo 'monitor_k8s_master_pod_imagepullerror' 'error' '-' 'monitor-k8s-master-pod-imagepullerror监控文件不存在,已自动下发' 
fi


function monitor_k8s_master_node_state() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-node-state.sh <<\EOF
#!/bin/bash
# add by wangxianhong
# master上监控node节点是否Ready
uuid="RmslMJ_JJj069fyYnlwYP"
Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
notready_nodes=$(sudo kubectl get node | grep "NotReady" | awk '{print $1}' | xargs echo)
if [ -n "$notready_nodes" ];then
    output="主机:[$Hostname],Critical,$notready_nodes is NotReady"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,All nodes are Ready"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-node-state.sh; then
   md5='113f722fbf6328cc0a347e959a860710'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-node-state.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_node_state
        echo 'monitor_k8s_master_node_state' 'info' '-' 'monitor-k8s-master-node-state监控文件已自动下发'
    else
        echo 'monitor_k8s_master_node_state' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_node_state
    echo 'monitor_k8s_master_node_state' 'error' '-' 'monitor-k8s-master-node-state监控文件不存在,已自动下发' 	
fi


function monitor_k8s_master_ip_conflict() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-ip-conflict.sh <<\EOF
#!/bin/bash
#检测ip是否冲突
uuid="XiVRun8tMSJqCbLK7MT5e"
Hostname=`hostname`
ls -l /etc/cni/net.d/00-thscni.* >/dev/null 2>&1
if [[ $? -eq 0 ]];then
    contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
    if [[ $contro_manager_leader != $(hostname) ]];then
        output="主机:[$Hostname],Not Leader,skip."
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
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
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
        exit 2
    else
        output="主机:[$Hostname],OK,Business as usual"
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
        exit 0
    fi

else
    output="主机:[$Hostname],Ok,no etcdipam,no need check"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0

fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-ip-conflict.sh; then
   md5='4dfee70ccca39e4a012bc71effed6ca7'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-ip-conflict.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_ip_conflict
        echo 'monitor_k8s_master_ip_conflict' 'info' '-' 'monitor-k8s-master-ip-conflict监控文件已自动下发'
    else
        echo 'monitor_k8s_master_ip_conflict' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_ip_conflict
    echo 'monitor_k8s_master_ip_conflict' 'error' '-' 'monitor-k8s-master-ip-conflict监控文件不存在,已自动下发'
fi

function monitor_k8s_master_endpoints_update() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-endpoints-update.sh <<\EOF
#!/bin/bash
#检查endpoints是否不更新，若不更新则报警
uuid="mGg0yWavOcjNYiw6_7xb7"
Hostname=`hostname`
file_log="/tmp/check_endpoints_update.log"
> ${file_log}
sudo kubectl  logs kube-controller-manager-$(hostname)  -n kube-system --tail=100|grep -v Event| egrep -i 'Cannot change NodeName|Failed to update endpoint' > ${file_log}
num=`cat ${file_log}|wc -l`
now_time=`date +%Y%m%d%H%M`
if [ ${num} -ne 0 ];then
    cp ${file_log} ${file_log}_${now_time}
    output="主机:[$Hostname],Critical,Pod endpoints update was failed,Please check the alarm information: ${file_log}_${now_time}" 
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,Business as usual"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-endpoints-update.sh; then
   md5='9b13ba1e69247f55a79665cb4ef73fd0'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-endpoints-update.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_endpoints_update
        echo 'monitor_k8s_master_endpoints_update' 'info' '-' 'monitor-k8s-master-endpoints-update监控文件已自动下发'
    else
        echo 'monitor_k8s_master_endpoints_update' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_endpoints_update
    echo 'monitor_k8s_master_endpoints_update' 'error' '-' 'monitor-k8s-master-endpoints-update监控文件不存在,已自动下发'
fi

function monitor_k8s_master_component_systemunif() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-compotent-systemunif.sh <<\EOF
#!/bin/bash
#add by wangxianhong
uuid="b9N2LiUcPTbXxVKTGPFgA"
Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
whitelist=$1
if [[ ! -n $whitelist ]];then
    output="$hostname whitelist can not null"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
if [[ -s /tmp/pod-information ]];then
    important=`sudo egrep  "($whitelist)" /tmp/pod-information | egrep -v 'local-volume-provisioner|InvalidImageName|Terminating|ImagePullBackOff|ErrImagePull|Completed|Evicted|ceph-osd|NAME' | awk '{split($4,A,"/");if(A[1]!=A[2]) print $1,$2}' | xargs ## xargs`
    if [ -n "$important" ];then
        output="$hostname Critical,The $important for the cluster important component is not functioning normally" 
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
        exit 2
    else
        output="$hostname OK,The POD for the cluster important component is functioning normally"
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
        exit 0
    fi
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-compotent-systemunif.sh; then
   md5='c3f046a290483859d7a5c482f9d0c631'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-compotent-systemunif.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_component_systemunif
        echo 'monitor_k8s_master_component_systemunif' 'info' '-' 'monitor_k8s_master_component_systemunif监控文件已自动下发'
    else
        echo 'monitor_k8s_master_component_systemunif' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_component_systemunif
    echo 'monitor_k8s_master_component_systemunif' 'error' '-' 'monitor_k8s_master_component_systemunif监控文件不存在,已自动下发'
fi


function monitor_k8s_master_component_exist() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-component-exist.sh <<\EOF
#!/bin/bash
sudo rm -f /tmp/component-pod.error
component="
k8s-dashboard-api
k8s-event
log-pilot
coredns
kube-apiserver
kube-controller-manager
kube-proxy
kube-scheduler
metrics-server
node-local-dns
prometheus-alertmanager
prometheus-kube-state-metrics
prometheus-node-exporter
prometheus-server
"
uuid="zmhibe67fgWEI1TjorsXF"
Hostname=`hostname`
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
for i in `echo $component`;do
    grep $i /tmp/pod-information > /dev/null 2>&1
    if [ $? != 0 ];then
        echo $i >> /tmp/component-pod.error
    fi
done
if [  -s /tmp/component-pod.error ];then
    output="主机:[$Hostname],Critical,`cat /tmp/component-pod.error | xargs ## xargs` is Not exsit";
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,component-pod is ok"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-component-exist.sh; then
   md5='1bf792a74b97ac5a5f616d157e406afc'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-component-exist.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_component_exist
        echo 'monitor_k8s_master_component_exist' 'info' '-' 'monitor-k8s-master-component-exist监控文件已自动下发'
    else
        echo 'monitor_k8s_master_component_exist' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_component_exist
    echo 'monitor_k8s_master_component_exist' 'error' '-' 'monitor-k8s-master-component-exist监控文件不存在,已自动下发'	
fi


function monitor_k8s_master_certificates_expired() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-certificates-expired.sh <<\EOF
#!/bin/bash
CERT_DIR='/etc/kubernetes/pki'
TIME=`date  +%Y%m%d%H`
uuid="HNh014ZrMkfFNuTIET2xn"
Hostname=`hostname`
for crt_file in `find $CERT_DIR -name '*pem' -or -name '*crt'| grep -v key`;do
end_date=$(sudo /usr/bin/openssl x509 -in ${crt_file} -noout -dates|grep notAfter|awk -F'=' '{print $2}')
now=$[$(date '+%s' --date "${end_date}")-$(date '+%s')]
days=$[${now}/24/3600]
echo "$crt_file will be expired in ${days} days."  >> /tmp/$TIME
done
awk '{if($6 < 30) print}' /tmp/$TIME  >> /tmp/expires.$TIME
if [ -s "/tmp/expires.$TIME" ];then
    output="主机:[$Hostname],$(< /tmp/expires.$TIME)"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    rm -rf /tmp/$TIME
    rm -rf /tmp/expires.$TIME
    exit 2
else
    output="主机:[$Hostname],$(< /tmp/$TIME)"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    rm -rf /tmp/$TIME
    rm -rf /tmp/expires.$TIME
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-certificates-expired.sh; then
   md5='72925d23806ad5df6e9aa1b319ad4484'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-certificates-expired.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_certificates_expired
        echo 'monitor_k8s_master_certificates_expired' 'info' '-' 'monitor-k8s-master-certificates-expired监控文件已自动下发'
    else
        echo 'monitor_k8s_master_certificates_expired' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_certificates_expired
    echo 'monitor_k8s_master_certificates_expired' 'error' '-' 'monitor-k8s-master-certificates-expired监控文件不存在,已自动下发'
fi


function monitor_k8s_master_apiserver_memory() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-apiserver-memory.sh <<\EOF
#!/bin/bash
#add by wangxianhong
Hostname=`hostname`
uuid="POHiBgwOcfWc0dRYkt5M7"
limit_memory=`sudo cat /etc/kubernetes/manifests/kube-apiserver.yaml  | grep limits -A 2 | grep memory | awk '{print $2}' | sed -e 's/"//g;s/Gi//g'`

if [[ -z $limit_memory ]];then
  limit_memory=`sudo grep MemTotal /proc/meminfo |awk '{print $2}' | xargs -n 1 sh -c  'echo "scale=0;$0/1024/1024"|bc'`
fi

apiserver_pid=`sudo ps aux | grep apiserver | grep crt | awk '{print $2}' | sort |head -n 1`
sudo echo "" | telnet 127.0.0.1 6443 2>&1 | grep 'Escape character' >/dev/null 2>&1
if [[ $? -ne 0 ]] || [[ -z $apiserver_pid ]];then
    output="主机:[$Hostname],Critical,kube-apiserver-$(hostname)异常,请赶紧查看"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    rss_memory=`grep -r VmRSS /proc/$apiserver_pid/status | awk '{print $2}' | xargs -n 1 sh -c 'echo "scale=2;$0/1024/1024"|bc'`
    memory_rate=`echo "$rss_memory $limit_memory" | xargs -n 2 sh -c 'echo "scale=1;$0/$1*100"|bc'`
    if [[ $(echo "$memory_rate >= 80.0"|bc) -eq 1 ]];then
        output="主机:[$Hostname],Critical,apiserver内存使用率过高,已达到${memory_rate}%,请查看"
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
        exit 2    
    else
        output="主机:[$Hostname],Ok,kube-apiserver-$(hostname)正常"
        echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
        exit 0
    fi
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-apiserver-memory.sh; then
   md5='9d778f9b9f5ee014223c29aac1a37183'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-apiserver-memory.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_apiserver_memory
        echo 'monitor_k8s_master_apiserver_memory' 'info' '-' 'monitor-k8s-master-apiserver-memory监控文件已自动下发'
    else
        echo 'monitor_k8s_master_apiserver_memory' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_apiserver_memory
    echo 'monitor_k8s_master_apiserver_memory' 'error' '-' 'monitor-k8s-master-apiserver-memory监控文件不存在,已自动下发'
fi


function monitor_k8s_etcdipam_health() {
cat > /usr/local/nagios/libexec/monitor-k8s-etcdipam-health.sh <<\EOF
#!/bin/bash
# description: check etcd-ipam cluster if it is health
# add by wangxianhong
uuid="s5kvNvaxA8QBMi4NYmMo5"
Hostname=`hostname`
sudo docker ps |grep ipam >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-thsipam"
   exit 0
fi
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
sudo netstat -ntlp|grep 12379 >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-ipam"
   exit 0
fi
etcd_endpoint=`cat /usr/local/nagios/libexec/etcd_endpoint.txt`
etcd_server1=`echo $etcd_endpoint|awk -F ',' '{print $1}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server2=`echo $etcd_endpoint|awk -F ',' '{print $2}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server3=`echo $etcd_endpoint|awk -F ',' '{print $3}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_test_result=etcd-`date +%Y%m%d%H%M`.result
test_key=etcd-check-`date +%Y%m%d%H%M`-`hostname`
pki_file_path="/etc/kubernetes/pki/etcd-ipam"
sudo ls -l /etc/kubernetes/pki/etcd-ipam/ > /dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-ipam"
   exit 0
fi 
etcdctl_api="ETCDCTL_API=3"
sudo ls -l "${pki_file_path}/ca.pem" > /dev/null 2>&1
if [[ $? -eq 0 ]];then
   ca_file="ca.pem"
   client_file="client.pem"
   client_file_key="client-key.pem"
else
   ca_file="ca.crt"
   client_file="healthcheck-client.crt"
   client_file_key="healthcheck-client.key"
fi
local_ip=`sudo ifconfig |egrep 'eth0|br0|ens5' -C 5|grep 'inet '|awk '{print $2}'`
sudo ls -l /usr/local/bin/etcdctl > /dev/null
if [ $? -ne 0 ];then
   docker_pid=`sudo docker ps |grep etcd|grep -v pause|head -n 1|awk '{print $1}'`
   sudo docker cp ${docker_pid}:/usr/local/bin/etcdctl /usr/local/bin/
   etcdctl="/usr/local/bin/etcdctl"
else 
   etcdctl="/usr/local/bin/etcdctl"
fi
sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:12379,https://$etcd_server2:12379,https://$etcd_server3:12379"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} endpoint health &> /tmp/$etcd_test_result 
etcd_health_count=`grep "successfully committed proposal"  /tmp/$etcd_test_result -c`
if [ $etcd_health_count = 3 ];then
    sudo rm -rf /tmp/$etcd_test_result
    sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:12379,https://$etcd_server2:12379,https://$etcd_server3:12379"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} put $test_key $test_key > /dev/null 2>&1
    sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:12379,https://$etcd_server2:12379,https://$etcd_server3:12379"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} get $test_key > /tmp/$test_key 2>&1
    insert_key_count=`grep $test_key /tmp/$test_key -c`
        if [ $insert_key_count != 2 ];then
            echo "$test_key insert to /tmp/$test_key failed" >> /tmp/$test_key;
            output="Critical,etcdipam cluster is unhealth,insert key failed please check /tmp/$test_key"
            echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
            exit 2
        else
            sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:12379,https://$etcd_server2:12379,https://$etcd_server3:12379" --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key}  del $test_key > /tmp/$test_key 2>&1
            sudo rm -rf /tmp/$test_key;
            output="Ok, etcdipam cluster is health"
            echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
            exit 0
        fi
else
    output="`grep unhealthy /tmp/$etcd_test_result  | egrep -o "([0-9]{1,3}[\.]){3}[0-9]{1,3}"| sort | uniq | sort` is unhealthy,please check"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-etcdipam-health.sh; then
   md5='1f614fdf1ed4b90c79c39b9da8ee539b'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-etcdipam-health.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_etcdipam_health
        echo 'monitor_k8s_etcdipam_health' 'info' '-' 'monitor-k8s-etcdipam-health监控文件已自动下发'
    else
        echo 'monitor_k8s_etcdipam_health' 'ok' '-' '-'
    fi
else
    monitor_k8s_etcdipam_health
    echo 'monitor_k8s_etcdipam_health' 'error' '-' 'monitor-k8s-etcdipam-health监控文件不存在,已自动下发'
fi


function monitor_k8s_etcd_health() {
cat > /usr/local/nagios/libexec/monitor-k8s-etcd-health.sh <<\EOF
#!/bin/bash
# description: check etcd cluster if it is health
# add by wangxianhong
uuid="4_aUcTxGDkZPGIsmDJu_M"
Hostname=`hostname`
etcd_test_result=etcd-`date +%Y%m%d%H%M`.result
test_key=etcd-check-`date +%Y%m%d%H%M`-`hostname`
etcd_servers=$(sudo cat /etc/kubernetes/manifests/kube-apiserver.yaml|grep etcd-servers|grep 2379 | grep "etcd-servers=" | awk -F '=' '{print $2}')
etcd_server1=$(echo $etcd_servers | awk -F ',' '{print $1}')
etcd_server2=$(echo $etcd_servers | awk -F ',' '{print $2}')
etcd_server3=$(echo $etcd_servers | awk -F ',' '{print $3}')
pki_file_path="/etc/kubernetes/pki/etcd"
etcdctl_api="ETCDCTL_API=3"
sudo ls -l "${pki_file_path}/ca.pem" > /dev/null 2>&1
if [[ $? -eq 0 ]];then
   ca_file="ca.pem"
   client_file="client.pem"
   client_file_key="client-key.pem"
else
   ca_file="ca.crt"
   client_file="healthcheck-client.crt"
   client_file_key="healthcheck-client.key"
fi
local_ip=`sudo ifconfig |egrep 'eth0|br0|ens5' -C 5|grep 'inet '|awk '{print $2}'`
sudo ls -l /usr/local/bin/etcdctl > /dev/null
if [ $? -ne 0 ];then
   docker_pid=`sudo docker ps |grep etcd|grep -v pause|head -n 1|awk '{print $1}'`
   sudo docker cp ${docker_pid}:/usr/local/bin/etcdctl /usr/local/bin/
   etcdctl="/usr/local/bin/etcdctl"
else 
   etcdctl="/usr/local/bin/etcdctl"
fi
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
sudo $etcdctl_api $etcdctl --endpoints="$etcd_server1,$etcd_server2,$etcd_server3"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} endpoint health &> /tmp/$etcd_test_result 
etcd_health_count=`grep "successfully committed proposal"  /tmp/$etcd_test_result -c`
if [ $etcd_health_count = 3 ];then
    sudo rm -rf /tmp/$etcd_test_result
    sudo $etcdctl_api $etcdctl --endpoints="$etcd_server1,$etcd_server2,$etcd_server3"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} put $test_key $test_key > /dev/null 2>&1
    sudo $etcdctl_api $etcdctl --endpoints="$etcd_server1,$etcd_server2,$etcd_server3"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} get $test_key > /tmp/$test_key 2>&1
    insert_key_count=`grep $test_key /tmp/$test_key -c`
        if [ $insert_key_count != 2 ];then
            echo "$test_key insert to /tmp/$test_key failed" >> /tmp/$test_key;
            output="Critical,etcd cluster is unhealth,insert key failed please check /tmp/$test_key"
            echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}' 
            exit 2
        else
            sudo $etcdctl_api $etcdctl --endpoints="$etcd_server1,$etcd_server2,$etcd_server3" --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key}  del $test_key > /tmp/$test_key 2>&1
            sudo rm -rf /tmp/$test_key;
            output="Ok,etcd cluster is health"
            echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
            exit 0
        fi
else
    output="`grep unhealthy /tmp/$etcd_test_result  | egrep -o "([0-9]{1,3}[\.]){3}[0-9]{1,3}"| sort | uniq | sort` is unhealthy,please check"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}' 
    exit 2
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-etcd-health.sh; then
   md5='fae4d202ce9cf801a435b39d3b724a93'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-etcd-health.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_etcd_health
        echo 'monitor_k8s_etcd_health' 'info' '-' 'monitor-k8s-etcd-health监控文件已自动下发'
    else
        echo 'monitor_k8s_etcd_health' 'ok' '-' '-'
    fi
else
    monitor_k8s_etcd_health
    echo 'monitor_k8s_etcd_health' 'error' '-' 'monitor-k8s-etcd-health监控文件不存在,已自动下发'
fi


function monitor_k8s_etcdevent_health() {
cat > /usr/local/nagios/libexec/monitor-k8s-etcdevent-health.sh <<\EOF
#!/bin/bash
# description: check etcd cluster if it is health
# add by wangxianhong
uuid="tavmqUP69T31pa6qyIDdw"
Hostname=`hostname`
sudo docker ps |grep etcd-event >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-event"
   exit 0
fi
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
sudo cat /etc/kubernetes/manifests/kube-apiserver.yaml|grep events# >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-event"
   exit 0
else 
   event_port=`sudo cat /etc/kubernetes/manifests/kube-apiserver.yaml|grep events#|awk -F ':' '{print $NF}'`
fi
etcd_endpoint=`sudo cat /usr/local/nagios/libexec/etcd_endpoint.txt`
etcd_server1=`echo $etcd_endpoint|awk -F ',' '{print $1}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server2=`echo $etcd_endpoint|awk -F ',' '{print $2}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server3=`echo $etcd_endpoint|awk -F ',' '{print $3}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_test_result=etcd-`date +%Y%m%d%H%M`.result
test_key=etcd-check-`date +%Y%m%d%H%M`-`hostname`
pki_file_path=`sudo docker ps|grep event|awk '{print $1}'|xargs sudo docker inspect |grep peer-key-file |awk -F '=' '{print $2}'| awk  -F '/' '{print "/"$2"/"$3"/"$4"/"$5}'|head -n 1`
sudo ls -l ${pki_file_path} > /dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-event"
   exit 0
fi 
etcdctl_api="ETCDCTL_API=3"
sudo ls -l ${pki_file_path}/ca.pem > /dev/null 2>&1
if [[ $? -eq 0 ]];then
   ca_file="ca.pem"
   client_file="client.pem"
   client_file_key="client-key.pem"
else
   ca_file="ca.crt"
   client_file="healthcheck-client.crt"
   client_file_key="healthcheck-client.key"
fi
local_ip=`sudo ifconfig |egrep 'eth0|br0|ens5' -C 5|grep 'inet '|awk '{print $2}'`
sudo ls -l /usr/local/bin/etcdctl > /dev/null
if [ $? -ne 0 ];then
   docker_pid=`sudo docker ps |grep etcd|grep -v pause|head -n 1|awk '{print $1}'`
   sudo docker cp ${docker_pid}:/usr/local/bin/etcdctl /usr/local/bin/
   etcdctl="/usr/local/bin/etcdctl"
else
   etcdctl="/usr/local/bin/etcdctl"
fi
sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:${event_port},https://$etcd_server2:${event_port},https://$etcd_server3:${event_port}"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} endpoint health &> /tmp/$etcd_test_result 
etcd_health_count=`grep "successfully committed proposal"  /tmp/$etcd_test_result -c`
if [ $etcd_health_count = 3 ];then
    sudo rm -rf /tmp/$etcd_test_result
    sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:${event_port},https://$etcd_server2:${event_port},https://$etcd_server3:${event_port}"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} put $test_key $test_key > /dev/null 2>&1
    sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:${event_port},https://$etcd_server2:${event_port},https://$etcd_server3:${event_port}"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} get $test_key > /tmp/$test_key 2>&1
    insert_key_count=`grep $test_key /tmp/$test_key -c`
        if [ $insert_key_count != 2 ];then
            echo "$test_key insert to /tmp/$test_key failed" >> /tmp/$test_key;
            output="Critical,etcdevent cluster is unhealth,insert key failed please check /tmp/$test_key"
            echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}' 
            exit 2
        else
            sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:${event_port},https://$etcd_server2:${event_port},https://$etcd_server3:${event_port}" --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key}  del $test_key > /tmp/$test_key 2>&1
            sudo rm -rf /tmp/$test_key;
            output="Ok,etcdevent cluster is health"
            echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
            exit 0
        fi
else
    output="`grep unhealthy /tmp/$etcd_test_result  | egrep -o "([0-9]{1,3}[\.]){3}[0-9]{1,3}"| sort | uniq | sort` is unhealthy,please check"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-etcdevent-health.sh; then
   md5='286653876ca6e6d669d27bb067e0bef7'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-etcdevent-health.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_etcdevent_health
        echo 'monitor_k8s_etcdevent_health' 'info' '-' 'monitor-k8s-etcdevent-health监控文件已自动下发'
    else
        echo 'monitor_k8s_etcdevent_health' 'ok' '-' '-'
    fi
else
    monitor_k8s_etcdevent_health
    echo 'monitor_k8s_etcdevent_health' 'error' '-' 'monitor-k8s-etcdevent-health监控文件不存在,已自动下发'	
fi


function monitor_k8s_etcdipam_storage() {
cat > /usr/local/nagios/libexec/monitor-k8s-etcdipam-storage.sh <<\EOF
#!/bin/bash
# description: check etcd-ipam cluster if it is health
# add by wangxianhong
uuid="IqR91EE5u6TBBnoWABFIT"
Hostname=`hostname`
sudo docker ps |grep ipam >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-thsipam"
   exit 0
fi
contro_manager_leader=`sudo cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
sudo netstat -ntlp|grep 12379 >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-ipam"
   exit 0
fi
etcd_endpoint=`sudo cat /usr/local/nagios/libexec/etcd_endpoint.txt`
etcd_server1=`echo $etcd_endpoint|awk -F ',' '{print $1}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server2=`echo $etcd_endpoint|awk -F ',' '{print $2}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server3=`echo $etcd_endpoint|awk -F ',' '{print $3}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_test_result=etcd-`date +%Y%m%d%H%M`.result
test_key=etcd-check-`date +%Y%m%d%H%M`-`hostname`
pki_file_path="/etc/kubernetes/pki/etcd-ipam"
sudo ls -l /etc/kubernetes/pki/etcd-ipam/ > /dev/null 2>&1
if [[ $? -ne 0 ]];then
   echo "no etcd-ipam"
   exit 0
fi 
etcdctl_api="ETCDCTL_API=3"
sudo ls -l "${pki_file_path}/ca.pem" > /dev/null 2>&1
if [[ $? -eq 0 ]];then
   ca_file="ca.pem"
   client_file="client.pem"
   client_file_key="client-key.pem"
else
   ca_file="ca.crt"
   client_file="healthcheck-client.crt"
   client_file_key="healthcheck-client.key"
fi
local_ip=`sudo ifconfig |egrep 'eth0|br0|ens5' -C 5|grep 'inet '|awk '{print $2}'`
sudo ls -l /usr/local/bin/etcdctl > /dev/null
if [ $? -ne 0 ];then
   docker_pid=`sudo docker ps |grep etcd|grep -v pause|head -n 1|awk '{print $1}'`
   sudo docker cp ${docker_pid}:/usr/local/bin/etcdctl /usr/local/bin/
   etcdctl="/usr/local/bin/etcdctl"
else 
   etcdctl="/usr/local/bin/etcdctl"
fi
size_details=`sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:12379,https://$etcd_server2:12379,https://$etcd_server3:12379"  --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key} endpoint status | awk -F ',' '{print $4}'|sed 's/^ //g'|awk 'NR % 3 == 1 {max_line = $0; max_val = $1; next} NR % 3 == 2 && $1 > max_val {max_line = $0; max_val = $1; next} NR % 3 == 0 {print max_line}'`
size_units=`echo $size_details|awk '{print $2}'`
    if [[ $size_units == "GB" ]];then
      size=`echo $size_details|awk '{print $1}'`           
    elif [[ $size_units == "MB" ]];then
      size=`echo $size_details|awk '{print $1/1000}'`
    elif [[ $size_units == "KB" ]];then
      size=`echo $size_details|awk '{print $1/1000000}'`   
    else
      echo "etcdipam-storage is enough"
      exit 0;
    fi
if [[ $(echo "$size >= 1.6"|bc) -eq 1 ]];then
   output="Critical,etcdipam storage is not enough, size:${size}"
   echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
   exit 2
else
    output="Ok,etcdipam storage is enough size:$size_details"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-etcdipam-storage.sh; then
   md5='8ce3bb471d9e7e6fe25ae74c79442729'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-etcdipam-storage.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_etcdipam_storage
        echo 'monitor_k8s_etcdipam_storage' 'info' '-' 'monitor-k8s-etcdipam-storage.sh监控文件已自动下发'
    else
        echo 'monitor_k8s_etcdipam_storage' 'ok' '-' '-'
    fi
else
    monitor_k8s_etcdipam_storage
    echo 'monitor_k8s_etcdipam_storage' 'error' '-' 'monitor-k8s-etcdipam-storage.sh监控文件不存在,已自动下发'
fi


function get_cluster_info() {
cat > /usr/local/nagios/libexec/get-cluster-info.sh <<\EOF
    sudo kubectl get ep -n kube-system |grep kube-controller-manager >/dev/null
    if [[ $? -eq 0 ]];then
        sudo kubectl get ep -n kube-system  kube-controller-manager -o jsonpath='{.metadata.annotations.control-plane\.alpha\.kubernetes\.io/leader}' | jq '.holderIdentity'  | sed 's/\"//g'  | awk -F '_' '{print $1}' > /usr/local/nagios/libexec/kube-controller-manager-leader.txt
    else 
        sudo kubectl  get lease -nkube-system  kube-controller-manager |grep -v HOLDER|awk -F '_' '{print $1}'|awk '{print $2}' > /usr/local/nagios/libexec/kube-controller-manager-leader.txt
    fi
sudo kubectl  get node -owide --no-headers|awk '{print $6}' > /usr/local/nagios/libexec/allnode.txt
sudo kubectl get pods -o wide -n kube-system  | grep apiserver | egrep -v "bypass|gateway"| head -1  | awk '{print $1}' |xargs sudo  kubectl describe pods -n kube-system | grep "etcd-servers"|head -n 1 | awk -F '=' '{print $2}' > /usr/local/nagios/libexec/etcd_endpoint.txt
EOF
}
if test -f /usr/local/nagios/libexec/get-cluster-info.sh; then
   md5='722494b255b76e80b84ff043740d1697'
   md5_file=`md5sum /usr/local/nagios/libexec/get-cluster-info.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        get_cluster_info
        echo 'get_cluster_info' 'info' '-' 'get-cluster-info监控文件已自动下发'
    else
        echo 'get_cluster_info' 'ok' '-' '-'
    fi
else
    get_cluster_info
    echo 'get_cluster_info' 'error' '-' 'get-cluster-info监控文件不存在,已自动下发'
fi

function monitor_k8s_master_import_event() {
cat > /usr/local/nagios/libexec/monitor-k8s-master-import-event.sh <<\EOF
#!/bin/bash
#add by wangxianhong 20240109
uuid="GhdB7p9nASHfJxJHyjftp"
Hostname=`hostname`
Event=$1
if [[ -z $Event ]];then
    output="event can not null"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    output="主机:[$Hostname],Not Leader,skip."
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
import_event=`sudo kubectl get events -A | egrep "$Event"`
if [ -n "$import_event" ];then
    output="主机:[$Hostname],Critical,The cluster has event '"$Event"',please check"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,The cluster event is functioning normally"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-master-import-event.sh; then
   md5='e6f12319d46408615caf0c546349a2d7'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-master-import-event.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_import_event
        echo 'monitor_k8s_master_import_event' 'info' '-' 'monitor_k8s_master_import_event监控文件已自动下发'
    else
        echo 'monitor_k8s_master_import_event' 'ok' '-' '-'
    fi
else
    monitor_k8s_master_import_event
    echo 'monitor_k8s_master_import_event' 'error' '-' 'monitor_k8s_master_import_event监控文件不存在,已自动下发'
fi
# todo 确认该告警是否还存在 找不到这个uuid了 
function monitor_k8s_node_du_lockcount() { 
cat > /usr/local/nagios/libexec/monitor-k8s-node-du-lockcount.sh <<\EOF
#!/bin/bash
uuid="jFqKM-P6bpD8xJtOk9uR7"
Hostname=`hostname`
count=`sudo ps aux  |grep 'du -x' | grep -v grep |  wc -l `
if [[ $count -gt  20 ]];then
    output="主机:[$Hostname],Critical,The du lock count is $count,This is not normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 2}}]}'
    exit 2
else
    output="主机:[$Hostname],OK,The du lock count is $count ,This is normal"
    echo '{"output":"'${output}'", "metrics": [{"tag": {"alert_uuid":"'${uuid}'"},"data": {"_exit_status": 0}}]}'
    exit 0
fi
EOF
}
if test -f /usr/local/nagios/libexec/monitor-k8s-node-du-lockcount.sh; then
   md5='6eb9534a8fe51d62b1391e5bfecd56ad'
   md5_file=`md5sum /usr/local/nagios/libexec/monitor-k8s-node-du-lockcount.sh | awk '{print $1}'`
    if [[ $md5 != $md5_file ]];then
        monitor_k8s_master_import_event
        echo 'monitor_k8s_node_du_lockcount' 'info' '-' 'monitor_k8s_node_du_lockcount监控文件已自动下发'
    else
        echo 'monitor_k8s_node_du_lockcount' 'ok' '-' '-'
    fi
else
    monitor_k8s_node_du_lockcount
    echo 'monitor_k8s_node_du_lockcount' 'error' '-' 'monitor_k8s_node_du_lockcount监控文件不存在,已自动下发'
fi
chmod +x /usr/local/nagios/libexec/monitor-k8s-*
