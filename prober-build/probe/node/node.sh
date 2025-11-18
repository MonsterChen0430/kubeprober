#!/bin/bash

# 单机检查脚本
# 每个子检查脚本的输出规范：
# 检测通过              echo 检查项名 ok
# 检测不通过            echo 检查项名 error 错误信息
# 检查不通过但可以容忍    echo 检查项名 info 错误信息

# 检查 /etc/resolv.conf 是否存在问题
function check_resolv_file() {

    ## resolve.conf exists judge
    if [ ! -f /etc/resolv.conf ]; then
        echo "host_resolv_file" "error" "/etc/resolv.conf dose not exists" "-"
        return
    fi

    ## judge lock resolve.conf or not
    check_info=$(lsattr /etc/resolv.conf)
    result=$(echo $check_info | grep -o  "i")
    if [[ "$result" != "i" ]]
    then
        echo "host_resolv_file" "ok" "-" "-"
    else
        echo "host_resolv_file" "error" "/etc/resolv.conf have  locked" "-"
    fi
}

# 检查dns配置
function check_dns() {

    ## resolve.conf exists judge
    if [ ! -f /etc/resolv.conf ]; then
        echo "host_dns" "error" "/etc/resolv.conf dose not exists" "-"
        return
    fi

    result=$(cat /etc/resolv.conf | egrep '10.*.0.1|192.168|ec2.internal|119.29.29.29|114.114.114.114|8.8.8.8')
    if [[ "$result" != "" ]]
    then
        echo "host_dns" "ok" "-" "-"
    else
        echo "host_dns" "error" "dns设置错误 $result" "请到对应主机进行查看"
    fi
}

# 检查内存碎片
function check_buddy_info() {
    compact_flag=$(cat /proc/buddyinfo | grep "Normal" | awk '{
        if($NF == "0" && $(NF-1) == "0" && $(NF-2) == "0" && $(NF-3) == "0" && $(NF-4) == "0"){
            print "ok"
        } else {
            print "notok"
        }
    }')
    if [[ $compact_flag == "ok" ]]
    then
        echo "host_buddy_info" "info" "-" "节点内存碎片需要清理"
    else
        echo "host_buddy_info" "ok" "-" "-"
    fi
}

# 检查内核参数
function check_kernel_param() {
    kernel=$(uname -r | egrep -m 1 -o '[0-9]+(\.[0-9]+)+' | head -n 1)
    if echo "$kernel" | grep -E "^5.*|^4.*" >/dev/null 2>/dev/null; then
	check_list0=(
		"net.ipv4.ip_local_port_range=1024,65535" \
		"net.ipv4.tcp_mem=4194304,6291456,8388608" \
		"net.ipv4.tcp_rmem=4096,87380,16777216" \
		"net.ipv4.tcp_wmem=4096,65535,16777216")
        check_list=(
		"net.ipv4.ip_forward=1" \
		"net.ipv4.tcp_synack_retries=2" \
		"net.ipv4.tcp_syn_retries=2" \
		"net.ipv4.tcp_fin_timeout=5" \
		"net.ipv4.tcp_keepalive_time=600" \
		"net.ipv4.tcp_max_orphans=262144" \
		"net.ipv4.tcp_no_metrics_save=1" \
		"net.ipv4.tcp_timestamps=1" \
		"net.ipv4.tcp_retrans_collapse=0" \
		"net.ipv4.tcp_window_scaling=1" \
		"net.ipv4.tcp_max_tw_buckets=30000" \
		"net.ipv4.tcp_max_syn_backlog=102400" \
		"net.core.rmem_default=1048576" \
		"net.core.netdev_max_backlog=102400" \
		"net.core.rmem_max=16777216" \
		"net.core.wmem_default=1048576" \
		"net.core.optmem_max=20480" \
		"net.core.wmem_max=16777216" \
		"net.core.somaxconn=65535" \
		"fs.file-max=2097152" \
		"vm.swappiness=0" \
		"net.bridge.bridge-nf-call-ip6tables=1" \
		"net.bridge.bridge-nf-call-iptables=1" \
		"fs.inotify.max_user_instances=128" \
		"net.ipv6.conf.lo.disable_ipv6=0" \
		"net.ipv6.conf.all.disable_ipv6=0" \
        "kernel.pid_max=458752" \
		"net.ipv6.conf.all.forwarding=0" )
    fi
    local check_result
    for item in  ${check_list[@]}
    do
        key=$(echo $item | awk -F"=" '{print $1}')
        vakue=$(echo $item | awk -F"=" '{print $2}')
        if [[ $(sysctl -n $key 2>/dev/null) != $vakue ]]
        then
           #sed -i "/$key/d" /etc/sysctl.conf
           #echo $key=$vakue >> /etc/sysctl.conf
           #echo "$key" "info"  "$vakue" "已校正内核参数"
           echo "$key" "info"  "$vakue" "请校正内核参数"
        fi
    done
    for item0 in  "${check_list0[@]}"
    do
        key=$(echo $item0 | awk -F"=" '{print $1}')
        vakue=$(echo $item0 | awk -F '='  '{print $2}'|awk   -F ',' '{print $1,$2,$3}')
        syskey=$(sysctl -n $key|awk '{print $1,$2,$3}' 2>/dev/null)
        if [ "$syskey" != "$vakue" ]
        then
           #sed -i "/$key/d" /etc/sysctl.conf
           #echo $key=$vakue >> /etc/sysctl.conf
           #echo "$key" "info"  "$vakue" "已校正内核参数"
           echo "$key" "info"  "$vakue" "请校正内核参数"
        fi
    done
    #sysctl -p >/dev/null 2>&1

    # ipvsadm udp timeout 巡检
    if [[ $(ipvsadm -l --timeout|awk '{print $NF}') != "300" ]]
    then
            check_result=$check_result", ipvsadm_udp_timeout"
    fi
    if [[ $check_result == "" ]]
    then
        echo "host_kernel_param" "ok" "-" "-"
    else
        echo "host_kernel_param" "error" ${check_result:1:65535}" is not correct" "-"
    fi

}


function check_not_k8s_container() {
    # check by container label and create time
    old=$(date +"%Y-%m-%d" -d "-1day")
    if docker ps --format "table {{.Names}}\t{{.CreatedAt}}\t{{.Labels}}"|tail -n +2|egrep -iv "io.kubernetes.pod.name|apiserver-nginx-proxy"| awk '{if ($2<"'$old'") {print $1 " not_k8s_container"}}'|grep "not_k8s_container" >/dev/null 2>&1; then
        echo host_not_k8s_container info "节点存在不是k8s相关的容器，存在人为创建的容器" "-"
    else
        echo host_not_k8s_container ok  "-" "-"
    fi
}

function check_ipvs_module() {
    module_num=$(lsmod | awk '{print $1}' | grep -Eo "^ip_vs$|^ip_vs_rr$|^ip_vs_sh$|^ip_vs_wrr$"  | wc -l)
    if [[ $module_num == 4 ]]; then
        echo host_ipvs_module ok "-" "-"
    else
        echo host_ipvs_module error "Lack of some ipvs module [ip_vs,ip_vs_rr,ip_vs_sh,ip_vs_wrr]" "请开启ipvs的内核模块"
    fi
}

function check_zombie_process_num() {
    num=$(ps -ef | grep defunct | grep -v grep | wc -l)
    if [[ $num -gt 50 ]]; then
        echo host_zombie_process error "僵尸进程的数量超过50个" "请及时修复"
    else
        echo host_zombie_process ok "-" "-"
    fi
}

function check_iptables_forward() {
    if /usr/bin/env iptables -nL|grep 'Chain FORWARD (policy ACCEPT)' >/dev/null 2>&1; then
        echo host_iptables_forward ok "-" "-"
    else
        echo host_iptables_forward info "Chain FORWARD (policy ACCEPT) does not exist" "-"
    fi
}
# 节点mem异常是否异常
function check_system_mem() {
    tail -n 5000 /var/log/messages| grep -iE "unable to allocate memory|cannot allocate memory" >>/dev/null 2>&1 && echo "host_system_mem" "info" "unable to allocate memory|cannot allocate memory" && return
    echo "host_system_mem" "ok" "-" "-"
}
#cheeck ntpserver
function check_ntpserver(){
   ntpresult=$(tail -n 200 /var/log/cron |grep ntpdate)
   if  [[ "$ntpresult" != "" ]];then
	      echo  ntpdate_crontab  ok "-" "-"
   else
        if timeout 3 ntpdate 192.168.0.2 >/dev/null 2>&1;then
           grep -q ntpdate /etc/crontab || echo '*/5 * * * * root ntpdate 192.168.0.2 && hwclock -w >/dev/null 2>&1 ' >> /etc/crontab
           echo  ntpdate_crontab  error "时间同步服务未设置" "已设置"
        elif timeout 3 ntdate pool.ntp.org >/dev/null 2>&1;then
           grep -q ntpdate /etc/crontab || echo '*/5 * * * * root ntpdate pool.ntp.org && hwclock -w >/dev/null 2>&1 ' >> /etc/crontab
           echo  ntpdate_crontab  error "时间同步服务未设置" "已设置"
        else
           echo  ntpdate_crontab  error "时间同步服务设置不成功" "请设置时间同步"
        fi
   fi
}
#check chronyd
function check_chronyd(){
  chronyd_status=`systemctl is-active chronyd`
  
  if [ "$chronyd_status" == "active" ]; then
      leap_status=`chronyc tracking | grep "Leap status" | awk -F ':' '{print $NF}'`

      if [ "$leap_status" == " Not synchronised" ]; then
          echo time_sync_status error "时间同步状态异常，请检查" "-"
      else
          time_offset=`chronyc tracking | grep "System time" | awk '{print $4}'`
          if [ `echo "$time_offset > 0.002" | bc` -eq 1 ]; then
               echo time_sync_status error "当前和时间同步服务器偏差超过2ms，请检查" "-"
          else
               echo time_sync_status ok "-" "-"
          fi
      fi
  else
      echo time_sync_status error "时间同步服务chronyd未运行，请检查" "-"
  
  fi
}

# chechk hxagent install
function check_hxagent_install(){
    if ps aux |grep hxagent|grep  -v grep >/dev/null  2>&1;then
	echo hxagent_install ok "-" "-"
    else
 	echo  hxagent_install  error    "hxagent 服务未安装或进程异常退出" "-"
    fi
}
#check  lb  kubelet
function check_lb_kubelet(){
   if grep -E '127.0.0.1:6445|apiserver.cluster.local:6443' /etc/kubernetes/kubelet.conf >/dev/null 2>&1;then
	echo "lb_kubelet"   "ok" "-" "-"
   else
	echo  "check_lb_kubelet"  "error"  "kubelet.conf中未设置LB地址" "参考其他node节点设置正确的lb地址,可参考http://172.20.200.191:8003/pages/viewpage.action?pageId=557744179"
  fi
}
## docker层面检查
function check_docker_status() {
    if systemctl is-active docker | grep active > /dev/null 2>&1; then
        echo host_dockerstatus ok "-" "-"
    else
        echo host_dockerstatus error "docker not running" "-"
    fi
}

function check_container_number() {
    num=$(docker info -f '{{.Containers}}')
    if [[ $num -gt 300 ]]; then
        echo host_container info "docker 容器的数量(包括退出状态的) 超过了 300" "-"
    else
        echo host_container ok "-" "-"
    fi
}

function check_image_number() {
    num=$(docker info -f '{{.Images}}')
    if [[ $num -gt 400 ]]; then
        echo host_image  "docker 镜像的数量超过了400"  info  -
    else
        echo host_image ok "-" "-"
    fi
}
function check_docker_dir() {
    docker_data_dir=${docker_data_dir:="/data/docker"}
    docker_data_dir0=/ths_ssd/docker/
    dataroot=$(docker info -f '{{.DockerRootDir}}')
    if [[ $dataroot = $docker_data_dir ]] || [[ $dataroot = $docker_data_dir0 ]] ; then
        echo host_dockerdir ok  "-" "-"
    else
        echo host_dockerdir error "docker data-root should be '$docker_data_dir'" "-"
    fi
}
function check_docker_notify() {
    if grep -q 'Type=notify' /etc/systemd/system/docker.service /etc/systemd/system/multi-user.target.wants/docker.service  >/dev/null 2>&1; then
        echo docker_service_notify ok "-" "-"
    else
        echo docker_service_notify error "docker service is not Type=notify" "-"
    fi
}
function checknode_cfq() {
    name=`hostname`	
    lsblk -d -o name,rota|egrep '[a-z] +0'|awk '{print $1}' > /dev/null
    if [[ $? -eq 0 ]];then
        for disk in `lsblk -d -o name,rota|egrep '[a-z] +0'|awk '{print $1}'`
           do
		cat /sys/block/$disk/queue/scheduler|egrep '\[noop'		
		if [[ $? -ne 0 ]];then
		   echo noop > /sys/block/$disk/queue/scheduler
		   echo $name $disk "调度算法错误,已修复"
		else
 		   echo $name ok "-" "-"
		fi
	   done
    fi
}
function check_node_kernel_reuse() {
kernel=`uname -r`
now=`sysctl -n net.ipv4.vs.conn_reuse_mode`
if [ $kernel = "4.14.105-19-0021" ];then
    if [ $now -eq 0 ];then
      grep net.ipv4.vs.conn_reuse_mode=1 /etc/sysctl.d/99-sysctl.conf &> /dev/null
      if [ $(echo $?) = 0 ];then
        sysctl -p /etc/sysctl.d/99-sysctl.conf
		echo k8s-node conn_reuse_mode "not set" "已修复"
      else
        echo "net.ipv4.vs.conn_reuse_mode = 1" >> /etc/sysctl.d/99-sysctl.conf
        sysctl -w net.ipv4.vs.conn_reuse_mode=1
		echo k8s-node conn_reuse_mode "not set" "已修复"
      fi
	else
		echo check_node_kernel_reuse ok "-" "-"  
	fi  		
fi
}
function check_bindirq() {
host_name=`hostname`
bond_ethr=`ifconfig | egrep "^(e|p).*RUNNING.*" | awk -F: '{print $1}'|head -n 1`
bond_ethr_num=`ethtool -l $bond_ethr | grep Combined|head -n 1|awk '{print $2}'`
if [[ $bond_ethr_num -gt 1 ]];then
    irq_num=`grep "${bond_ethr}-" /proc/interrupts  | awk '{print $1*1}'|head -n 1`
    num=`cat /proc/irq/$irq_num/smp_affinity_list`
    if [[ $num -eq 0 ]] || [[ $num -eq 1 ]];then
        echo "check_bindirq" "ok" "-" "-"
    else
        echo "check_bindirq" "error" "$host_name网卡多队列绑定错误" "请登录主机查看"
    fi
else
    echo "check_bindirq" "ok" "$host_name不支持网卡多队列绑定" "-"

fi
}
check_node_kernel_reuse
checknode_cfq
check_lb_kubelet
#check_ntpserver
check_chronyd
check_resolv_file
check_dns
check_buddy_info
check_kernel_param
check_not_k8s_container
check_ipvs_module
check_zombie_process_num
check_iptables_forward
check_system_mem
check_docker_status
check_container_number
check_image_number
check_docker_notify
check_bindirq
