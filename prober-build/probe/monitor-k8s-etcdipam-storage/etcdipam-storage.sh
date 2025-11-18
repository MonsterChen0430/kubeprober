#!/bin/bash -x
# description: check etcd-ipam cluster if it is health

Hostname=`hostname`
sudo docker ps |grep ipam >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   exit 0
fi
contro_manager_leader=`sudo cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    exit 0
fi
sudo netstat -ntlp|grep 12379 >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   exit 0
fi
etcd_endpoint=`sudo cat /usr/local/nagios/libexec/etcd_endpoint.txt`
etcd_server1=`echo $etcd_endpoint|awk -F ',' '{print $1}'| sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server2=`echo $etcd_endpoint|awk -F ',' '{print $2}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server3=`echo $etcd_endpoint|awk -F ',' '{print $3}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_test_result=etcd-`date +%Y%m%d%H%M`.result
test_key=etcd-check-`date +%Y%m%d%H%M`-`hostname`
pki_file_path="/etc/kubernetes/pki/etcd-ipam"
sudo ls -l /etc/kubernetes/pki/etcd-ipam/ > /dev/null 2>&1
if [[ $? -ne 0 ]];then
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
      exit 0;
    fi
if [[ $(echo "$size >= 1.6"|bc) -eq 1 ]];then
   output="Critical,etcdipam storage is not enough, size:${size}"
   echo etcdipam_storage error $output 集群etcdipam容量不足
   exit 0
else
    output="Ok,etcdipam storage is enough size:$size_details"
    echo etcdipam_storage ok $output ======
    exit 0
fi