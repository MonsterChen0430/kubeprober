function check_compact() {

#    if [[ -e /etc/cni/net.d/00-thscni.conflist ]] || [[ -e /etc/cni/net.d/00-thscni.conf ]];then
	host_name=`hostname 2> /dev/null`
    ls -l /etc/cni/net.d/00-thscni.* >/dev/null 2>&1
        if [[ $? -eq 0 ]];then
    
        etcd_server1=`cat /etc/cni/net.d/00-thscni.* |grep etcdendpoints|sed -e 's/\[//;s/\],//;s/"etcdendpoints"://;s/"//g;s/^[][ ]*//'|awk -F ',' '{print "https://"$1}'|head -n 1`

        etcd_server_ip=`echo $etcd_server1|awk -F ':' '{print $2}'|sed 's/\/\///'`
        
        ip a |grep "${etcd_server_ip}" >/dev/null 2>&1

            if [[ $? -eq 0 ]];then

                etcd_server2=`cat /etc/cni/net.d/00-thscni.* |grep etcdendpoints|sed -e 's/\[//;s/\],//;s/"etcdendpoints"://;s/"//g;s/^[][ ]*//'|awk -F ',' '{print "https://"$2}'|head -n 1`

                etcd_server3=`cat /etc/cni/net.d/00-thscni.* |grep etcdendpoints|sed -e 's/\[//;s/\],//;s/"etcdendpoints"://;s/"//g;s/^[][ ]*//'|awk -F ',' '{print "https://"$3}'|head -n 1`            
                ver=$(ETCDCTL_API=3 /usr/local/bin/etcdctl --endpoints="${etcd_server1}" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem endpoint status --write-out="json" | egrep -o '"revision":[0-9]*' | egrep -o '[0-9].*')
                
                ETCDCTL_API=3 /usr/local/bin/etcdctl --command-timeout=300s --endpoints="$etcd_server1,$etcd_server2,$etcd_server3" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem compact $ver
                
                ETCDCTL_API=3 /usr/local/bin/etcdctl --command-timeout=300s --endpoints="$etcd_server1,$etcd_server2,$etcd_server3" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem defrag

                ETCDCTL_API=3 /usr/local/bin/etcdctl --command-timeout=300s --endpoints="$etcd_server1" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem alarm disarm

                sleep 30

                ver=$(ETCDCTL_API=3 /usr/local/bin/etcdctl --endpoints="${etcd_server1}" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem endpoint status --write-out="json" | egrep -o '"revision":[0-9]*' | egrep -o '[0-9].*')

                ETCDCTL_API=3 /usr/local/bin/etcdctl --command-timeout=300s --endpoints="$etcd_server1,$etcd_server2,$etcd_server3" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem compact $ver

                ETCDCTL_API=3 /usr/local/bin/etcdctl --command-timeout=300s --endpoints="$etcd_server1,$etcd_server2,$etcd_server3" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem defrag

                ETCDCTL_API=3 /usr/local/bin/etcdctl --command-timeout=300s --endpoints="$etcd_server1" --cacert=/etc/kubernetes/pki/etcd-ipam/ca.pem --cert=/etc/kubernetes/pki/etcd-ipam/client.pem --key=/etc/kubernetes/pki/etcd-ipam/client-key.pem alarm disarm

                echo "etcd_ipam_compact_${host_name}" "ok" "-" "-"

            else

                exit 0

            fi
     else

         exit 0

     fi


}
check_compact
