#!/bin/bash -x
# description: check etcd-ipam cluster if it is health

Hostname=`hostname`
sudo docker ps |grep ipam >/dev/null 2>&1
if [[ $? -ne 0 ]];then
   exit 0
fi
contro_manager_leader=`cat /usr/local/nagios/libexec/kube-controller-manager-leader.txt`
if [[ $contro_manager_leader != $(hostname) ]];then
    exit 0
fi
sudo netstat -ntlp|grep 12379 >/dev/null 2>&1
if [[ $? -ne 0 ]];then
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
            echo etcdipam_health error $output 集群etcdipam插入失败
            exit 0
        else
            sudo $etcdctl_api $etcdctl --endpoints="https://$etcd_server1:12379,https://$etcd_server2:12379,https://$etcd_server3:12379" --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key}  del $test_key > /tmp/$test_key 2>&1
            sudo rm -rf /tmp/$test_key;
            output="Ok, etcdipam cluster is health"
            echo etcdipam_health ok $output ======
            exit 0
        fi
else
    output="`grep unhealthy /tmp/$etcd_test_result  | egrep -o "([0-9]{1,3}[\.]){3}[0-9]{1,3}"| sort | uniq | sort` is unhealthy,please check"
    echo etcdipam_health error $output 请检查集群etcdipam
    exit 0
fi