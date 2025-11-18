#!/bin/bash

# 逻辑：找出master，随便找一个跳进它里边儿的nscenterpod，然后解析/root/.kube/config文件里的证书信息，提取出过期时间，然后实现巡检

function check_kube_config_expired() {
	cluster_name=`kubectl  get node -owide --no-headers |grep master |head -n 1|awk '{print $1}'|awk -F '-' '{print $1"-"$2}'`
	host_ip=`ifconfig |egrep 'eth0|br0' -C 5|grep 'inet '|awk '{print $2}'`
	masters=`kubectl get nodes -owide | grep master | awk -F " " '{print $6}' | awk '{printf $0","}'`
	master1=`echo $masters|awk -F ',' '{print $1}'`
	master2=`echo $masters|awk -F ',' '{print $2}'`
	master3=`echo $masters|awk -F ',' '{print $3}'`
	echo "
	#!/bin/bash
	TIME=\`date +%Y%m%d%H\`
	echo '' > /tmp/\$TIME
	for crt_content in \`sudo grep certificate /root/.kube/config |awk '{print \$2}'\`;do
		crt_file=\`sudo grep \$crt_content /root/.kube/config | awk -F '[ -]' '{print \$5""\$6}'\`
		echo \$crt_content | base64 -d > /tmp/\$crt_file;
		end_date=\$(sudo /usr/bin/openssl x509 -in /tmp/\$crt_file -noout -dates|grep notAfter|awk -F '=' '{print \$2}')
		now=\$[\$(date '+%s' --date \"\${end_date}\")-\$(date '+%s')]
		days=\$[\${now}/24/3600]
		echo \"\$crt_file will be expired in \${days} days.\" >> /tmp/kube-config-\$TIME
	done
	# 直接输出，在外层判断
	echo \"\$(< /tmp/kube-config-\$TIME)\"
	rm -rf /tmp/kube-config-\$TIME
    rm -rf /tmp/kube-config-expires-\$TIME
	" > /tmp/another_script.sh
	nsenter_pod=`kubectl  get pod -owide -nkubeprober --no-headers |egrep "$master1|$master2|$master3"|awk '{print $1}'`
	for pod in $nsenter_pod
	do
		kubectl cp /tmp/another_script.sh -nkubeprober $pod:tmp/
		kubectl exec -it $pod -nkubeprober -- sh /tmp/another_script.sh >> /tmp/check.txt 2>&1
	done
	count=0
	if [ -s /tmp/check.txt ];then
		for expire_info in `awk '{print $1"_"$6}' /tmp/check.txt`;
		do
			expire_day=`echo $expire_info | awk -F "_" '{print $2}'`
			item_name=`echo $expire_info | awk -F "_" '{print $1}'`
			if [ $expire_day -gt 30 ];then
				count=$(($count+1))
			elif [ $expire_day -gt -1 ];then
				echo "$cluster_name kube-config检查" "error" "$cluster_name集群kube-config项目$item_name还有$expire_day天过期" "请登录相应master查看"
			else
				echo "$cluster_name kube-config检查" "error" "$cluster_name集群kube-config项目$item_name已过期$expire_day天" "请登录相应master查看" 
			fi
		done
	else
		echo "$cluster_name kube-config检查" "error" "/tmp/check.txt为空，请检查程序" "请登录相应master查看"
		exit 2
	fi
	if [ $count -ge $((`cat /tmp/check.txt | wc -l`)) ];then
		echo "$cluster_name kube-config检查" "ok" "-" "-" 
	else
		echo "$cluster_name kube-config检查" "error" "$cluster_name kube-config项目巡检项有问题" "请联系相关运维人员"
	fi
	rm -rf /tmp/check.txt
}


check_kube_config_expired