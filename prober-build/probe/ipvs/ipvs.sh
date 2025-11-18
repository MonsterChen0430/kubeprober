#!/bin/bash

proxy_mode=$1

#which ipvs >/dev/null 2>&1 || timeout 30 yum install -y ipvsadm >/dev/null 2>&1
ipvs_count=`ipvsadm -Ln | wc -l`


if [ -z "$proxy_mode" ] && [ $ipvs_count -gt 10 ];then
    echo ipvs_status ok ipvs规则数量正常 ======
elif [ -z "$proxy_mode" ] && [ $ipvs_count -le 10 ];then
    echo ipvs_status error ipvs未开启 检查ipvs配置是否开启
else
    echo iptables_status ok iptables正常
fi
