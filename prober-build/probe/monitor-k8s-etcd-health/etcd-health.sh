#!/bin/bash -x
# description: check etcd cluster if it is health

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
            echo etcd_health error $output 集群etcd插入失败
            exit 0
        else
            sudo $etcdctl_api $etcdctl --endpoints="$etcd_server1,$etcd_server2,$etcd_server3" --cacert=${pki_file_path}/${ca_file} --cert=${pki_file_path}/${client_file}  --key=${pki_file_path}/${client_file_key}  del $test_key > /tmp/$test_key 2>&1
            sudo rm -rf /tmp/$test_key;
            output="Ok,etcd cluster is health"
            echo etcd_health info $output ======
            exit 0
        fi
else
    output="`grep unhealthy /tmp/$etcd_test_result  | egrep -o "([0-9]{1,3}[\.]){3}[0-9]{1,3}"| sort | uniq | sort` is unhealthy,please check"
    echo etcd_health error $output 请检查集群etcd    
    exit 0
fi