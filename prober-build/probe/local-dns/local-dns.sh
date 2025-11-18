#!/bin/bash
dns0=$1
dns1=$2
dns2=$3
namespace0=$(echo $dns0|awk  -F ',' '{print $1}')
namespace1=$(echo $dns1|awk  -F ',' '{print $1}')
namespace2=$(echo $dns2|awk  -F ',' '{print $1}')

name0=$(echo $dns0|awk  -F ',' '{print $2}')
name1=$(echo $dns1|awk  -F ',' '{print $2}')
name2=$(echo $dns2|awk  -F ',' '{print $2}')

dnsnamespace=($namespace0 $namespace1 $namespace2)
dnsname=($name0 $name1 $name2)
function  check_local_dns(){
for  i in `seq 0 2`;do
    cid=$(docker ps | grep log-pilot | grep 'k8s_log-pilot_log-pilot' | awk '{print $1}')
    docker  exec  $cid ping -c1 ${dnsname[i]}-0.${dnsname[i]}.${dnsnamespace[i]}.svc.cluster.local|grep '0% packet loss' > /dev/null 2>&1
    if [ $? -eq 0 ];then
        echo  "check_localdns_ping" ${dnsname[i]}  "ok" "-"
    else
        echo  "check_localdns_ping" ${dnsname[i]}   "error" "-"
    fi
    docker  exec  $cid nslookup ${dnsname[i]}-0.${dnsname[i]}.${dnsnamespace[i]}.svc.cluster.local 169.254.25.10 > /dev/null 2>&1
    if [ $? -eq 0 ];then
        echo  "check_localdns_nslookup" ${dnsname[i]}   "ok" "-"
    else
        echo  "check_localdns_nslookup" ${dnsname[i]}  "error" "-"
    fi
done
}
function  check_publiclocal_dns(){
    cid=$(docker ps | grep log-pilot | grep 'k8s_log-pilot_log-pilot' | awk '{print $1}')
    docker  exec  $cid ping -c1 ${dnsname[0]}-0.${dnsname[0]}.${dnsnamespace[0]}.svc.cluster.local|grep '0% packet loss' > /dev/null 2>&1
    if [ $? -eq 0 ];then
        echo  "check_localdns_ping" ${dnsname[0]}  "ok" "-"
    else
        echo  "check_localdns_ping" ${dnsname[0]}   "error" "-"
    fi
    docker  exec  $cid nslookup ${dnsname[0]}-0.${dnsname[0]}.${dnsnamespace[0]}.svc.cluster.local 169.254.25.10 > /dev/null 2>&1
    if [ $? -eq 0 ];then
        echo  "check_localdns_nslookup" ${dnsname[0]}   "ok" "-"
    else
        echo  "check_localdns_nslookup" ${dnsname[0]}  "error" "-"
    fi
}
if [[ "$name2" != "" ]];then
        check_local_dns
else
        check_publiclocal_dns

fi
