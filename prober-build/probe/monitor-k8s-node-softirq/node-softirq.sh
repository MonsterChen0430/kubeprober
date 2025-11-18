#!/bin/bash -x

Hostname=`hostname`
nics=`ifconfig | egrep "^(e|p).*RUNNING.*" | awk -F: '{print $1}'`
ok_msg=""
critical_msg=""
machine_type=$(sudo dmidecode --type 38 | grep IPMI | cut -d' ' -f1)
    if [ "$machine_type" != "IPMI" ];then
        echo ${Hostname}_node_softirq info kvm不支持软中断 ======
        exit 0
    fi
if sudo systemctl is-active irqbalance &> /dev/null;then
    output="Critical,irqbalance service is running."
    echo ${Hostname}_node_softirq error $output 考虑关闭中断平衡守护进程
    exit 0
fi
for nic in $nics;do
    irq_nums=`grep "${nic}-" /proc/interrupts | cut -d: -f1 | awk '{print $1}'`
    irq_number=$(echo $irq_nums | awk '{print NF}')
    irq_bind_repeate=$(grep ${nic}- /proc/interrupts  | cut -d: -f1 | while read i; do cat /proc/irq/$i/smp_affinity_list; done | sort -n  -k1 | uniq -d)
    irq_bind_num=$(echo $irq_bind_cpu | awk '{print NF}')
    if [ -z $irq_bind_repeate ];then
        ok_msg="$nic softirq binding correct;"$ok_msg
    else
        critical_msg="$nic softirq binding incorrect;"$critical_msg
    fi
done
if [ -n "$critical_msg" ] ;then
    output="Critical,$critical_msg"
    echo ${Hostname}_node_softirq error $output 请检查软中断绑定
    exit 0
else
    output="Ok,$ok_msg"
    echo ${Hostname}_node_softirq info $output 软中断正常
    exit 0
fi

