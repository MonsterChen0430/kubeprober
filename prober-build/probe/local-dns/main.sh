#!/bin/bash
dnsmessage=$(kubectl get sts --no-headers  --all-namespaces |grep 1/1|head  -n 3|awk '{print $1 "," $2}')
dns0=$(echo $dnsmessage |awk '{print $1}')
dns1=$(echo $dnsmessage |awk '{print $2}')
dns2=$(echo $dnsmessage |awk '{print $3}')
kubectl probe node /checkers/local-dns/local-dns.sh $dns0 $dns1 $dns2
