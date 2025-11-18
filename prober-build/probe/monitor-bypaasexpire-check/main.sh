function check_bypass_certificates_expired() {	
	TIME=`date  +%Y%m%d%H`
	EXPIRFLOOR=30
	cluster_name=`kubectl  get node -owide --no-headers |grep master |head -n 1|awk '{print $1}'|awk -F '-' '{print $1"-"$2}'`
	sudo kubectl get secret apiserver-pki -n kube-system -o yaml >/dev/null 2>&1
	if [ $? -ne 0 ];then
		echo "$cluster_name" "ok" "$cluster_name集群没有设置apiserver-pki" "-"
		exit 0
	fi
	for crt_file in `sudo kubectl get secret apiserver-pki -n kube-system -o yaml | awk '{print $1}' | egrep 'crt|pem' |grep -v key | awk -F':' '{print $1}'`;do
		end_date=$(sudo kubectl get secret apiserver-pki -n kube-system -o yaml | grep $crt_file | awk '{print $2}' | base64 -d | openssl x509 -noout -enddate |awk -F'=' '{print $2}')
		now=$[$(date '+%s' --date "${end_date}")-$(date '+%s')]
		days=$[${now}/24/3600]
		echo "apiserver-bypass $crt_file will be expired in ${days} days."  >> /tmp/bypaas-$TIME
	done

	expire_day=`echo "$(< /tmp/bypaas-$TIME)" | grep apiserver.crt | awk -F " " '{print $7}'`
	if [ $expire_day -gt $EXPIRFLOOR ];then
		echo "$cluster_name" "ok" "-" "-"
	else
		if [ $expire_day -gt 0 ];then
			echo "$cluster_name" "error" "$cluster_name集群apiserver-pki证书还有$expire_day天过期" "请登录相应master查看"
		else
			expired_day=`echo $expire_day | sed 's/-//g'`
			echo "$cluster_name" "error" "$cluster_name集群apiserver-pki证书已过期$expired_day天" "请登录相应master查看"
		fi
	fi
	rm -f /tmp/bypaas-$TIME
	exit 0
	

}

check_bypass_certificates_expired