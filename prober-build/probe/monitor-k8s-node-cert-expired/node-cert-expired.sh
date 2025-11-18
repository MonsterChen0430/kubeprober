#!/bin/bash -x

Hostname=`hostname`
crt_file=/var/lib/kubelet/pki/kubelet-client-current.pem
end_date=$(sudo openssl x509 -in ${crt_file} -noout -dates|grep notAfter|awk -F'=' '{print $2}')
now=$[$(date '+%s' --date "${end_date}")-$(date '+%s')]
days=$[${now}/24/3600]
if [ "${days}" -gt 15 ];then
    output="主机:[$Hostname],the cert will be expired in ${days} days"
    echo ${Hostname}_node_cert_expired info $output ======
    exit 0
else
    output="主机:[$Hostname],the cert will be expired in ${days} days"
    echo ${Hostname}_node_cert_expired warn $output 请更新节点证书
    exit 0
fi