#!/bin/bash -x

Hostname=`hostname`
sudo ip a show br0 > /dev/null 2>&1
if [[ $? -eq 0 ]];then
network=`ip addr|grep 'master br0'|grep -v veth|awk -F ': ' '{print $2}'|head -1`
a=`ifconfig $network | grep ether | awk '{print $2}'`
b=`ifconfig br0 | grep ether | awk '{print $2}'`
if [ $a = $b ];then
    output="主机:[$Hostname],Ok,br0 is bound mac"
    echo ${Hostname}_node_br0mac info $output ======
    exit 0
else
    output="主机:[$Hostname],Critical,br0 is not bound mac"
    echo ${Hostname}_node_br0mac error $output 请绑定MAC地址
    exit 0
fi
else
    output="主机:[$Hostname],Ok,Kvm does not support softirq"
    echo ${Hostname}_node_br0mac warn $output ======
    exit 0
fi
