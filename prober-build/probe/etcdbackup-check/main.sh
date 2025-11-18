function check_etcdbackup() {
etcd_endpoint=`kubectl get pods -o wide -n kube-system  | grep apiserver | head -1  | awk '{print $1}' |xargs kubectl describe pods -n kube-system | grep "etcd-servers"|head -n 1 | awk -F '=' '{print $2}'`
cluster_name=`kubectl  get node -owide --no-headers |grep master |head -n 1|awk '{print $1}'|awk -F '-' '{print $1"-"$2}'`
host_ip=`ifconfig |egrep 'eth0|br0|ens5|bond0' -C 5|grep 'inet '|awk '{print $2}'`
etcd_server1=`echo $etcd_endpoint|awk -F ',' '{print $1}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server2=`echo $etcd_endpoint|awk -F ',' '{print $2}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
etcd_server3=`echo $etcd_endpoint|awk -F ',' '{print $3}'|sed -e 's/ht.*:\/\// /g;s/^[][ ]*//'|awk -F ':' '{print $1}'`
echo "grep -r etcd /etc/cron*|grep back|egrep -v '#|^$' > /dev/null
if [[ \$? -eq 0 ]];then
host_ip=\`ifconfig |egrep 'eth0|br0|ens5|bond0' -C 5|grep 'inet '|awk '{print \$2}'\`
etcdback=\`grep -r etcd /etc/cron*|grep back|egrep -v '#|^$'|awk '{print \$8}'\`
etcdbackfile=\`cat \$etcdback |grep endpoints |awk -F 'save' '{print \$NF}' | awk -F 'snap' '{print \$1}' |sed 's/ //g'|sort |uniq |head -n 1\`
if [[ \$etcdbackfile == '\$etcd_backup_file/' ]];then
etcdbackfile="/data/etcd_backup/"
fi
#datetime1=\`ls -larth \$etcdbackfile|grep -v part|grep db|tail -n 1|awk '{print \$6\"\"\$7}'|sed 's/月/-/'\`
host_name=\`hostname|awk -F '-' '{print \$1\"-\"\$2}'\`
datetime1=\`ls -larth --time-style=iso \$etcdbackfile|grep -v part|grep db|tail -n 1|awk '{print \$6}'|sed 's/^0//g'|sed 's/-0/-/'\`
datetime2=\`date +\"%m-%d\"|sed 's/^0//g'|sed 's/-0/-/'\`
if [[ \$datetime1 == \$datetime2 ]];then
echo \"\$host_name \$host_ip etcdbackup is\" \"ok\" \"-\" \"-\"
fi
else
exit 0
fi" > /tmp/another_script.sh
nsenter_pod=`kubectl  get pod -owide -nkubeprober --no-headers |grep nsenter|egrep "$etcd_server1|$etcd_server2|$etcd_server3"|awk '{print $1}'`
for pod in $nsenter_pod
do
        kubectl cp /tmp/another_script.sh -nkubeprober $pod:tmp/
        kubectl exec -it $pod -nkubeprober -- sh /tmp/another_script.sh >> /tmp/check.txt 2>&1
done
ls -larth /tmp/check.txt >/dev/null
if [[ $? -ne 0 ]];then
echo "$cluster_name" "error" "$cluster_name集群未开启etcd备份" "请登录相应master查看"
else
        cat /tmp/check.txt |grep 'etcdbackup is ok' >/dev/null
        if [[ $? -eq 0 ]];then
           echo "$cluster_name-etcdbackup" "ok" "-" "-"
        else
           echo "$cluster_name" "error" "$cluster_name集群未开启etcd备份" "请登录相应master查看"
        fi
fi
> /tmp/check.txt
}
check_etcdbackup
