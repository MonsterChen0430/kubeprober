#!/bin/bash

res=`ps -ef |grep kubelet|grep node-ip=`
if [[ -z $res ]]
then
  echo  kubelet-ip-config  ok "kubelet啟動參數未指定ip" "-"
  exit 0
fi

substr=${res#*--node-ip=}
final=${substr%%\ *}
br0=`ip a`
if [[ $br0 != *$final* ]]
then
  echo "kubelet-ip-config" "error" "kubelet node-ip配置与节点绑定的ip可能不一致" "请对比kubelet配置与节点ip"
fi
