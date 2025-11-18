#!/bin/bash -x
#https://www.cnblogs.com/xwxz/p/13554777.html
#根据docker info来判断docker是否正常运行。docker运行成功时docker info返回值为0.否则相反。

Hostname=`hostname`
sudo docker info &>/dev/null
if [ $(echo $?) -ne 0 ];then
    output="主机:[$Hostname],Critical,The docker is Not normal"
    echo ${Hostname}_node_docker error $output 请检查节点Docker运行状态
    exit 0
else
    output="主机:[$Hostname],OK,The docker is normal"
    echo ${Hostname}_node_docker info $output ======
    exit 0
fi