#!/bin/bash

node_list=`kubectl get node --no-headers | awk '{print $1}' `
nodes=''
for node in ${node_list[@]}
do
    nodes=$nodes"|"$node
done

instance_list=`kubectl get node -owide --no-headers | awk '{print $6}'`
instance=''
for i in ${instance_list[@]}
do
    instance=$instance"|"$i:9100
done

prometheus_svc=`kubectl get svc -nprometheus pro2-prometheus-server --no-headers | awk -F ':|[ ]+|/' '{print $3":"$5}'`
start_time=`date -d "-1 day 09:30:00" +%s`
end_time=`date -d "-1 day 09:35:00" +%s`


function get_cluster_cpu()
{
cpu_max=$(cat /opt/probe-config |grep cpu_min|awk '{print $2}')
cpu_min=$(cat /opt/probe-config |grep cpu_max|awk '{print $2}')
if [ ! -n "$cpu_max" ];then
    cpu_max0=0.42
    cpu_min0=0.41
else
    cpu_max0=$cpu_max
    cpu_min0=$cpu_min
fi
    curl -d "query=avg(sum(delta(node_cpu_seconds_total{mode!='idle'}[2m]) / 120) by (instance,cpu) / on(instance) group_left node_uname_info{nodename=~'${nodes:1}'})&start=$start_time&end=$end_time&step=15s"  "http://$prometheus_svc/api/v1/query_range" -s > /tmp/cluster_cpu.json
    max_cpu=`jq -r '.data.result[].values[][1]' /tmp/cluster_cpu.json | sort -nr | head -n1` 
#    avg_cpu=`jq -r '.data.result[].values[][1]' /tmp/cluster_cpu.json | awk '{sum+=$1} END {print sum/NR}'`

    if [ `expr $max_cpu \< $cpu_min0` -eq 1 ];then
        echo "cluster_max_cpu_usage ok 集群CPU使用率正常 -"
    elif [ `expr $max_cpu \< $cpu_max0` -eq 1 ] && [ `expr $max_cpu \>= $cpu_min0` -eq 1 ];then
        echo "cluster_max_cpu_usage info 集群CPU使用率接近阈值,当前值:$max_cpu 检查集群cpu使用率监控,评估是否需要扩容"
    else
        echo "cluster_max_cpu_usage error 集群CPU使用率超过阈值,当前值:$max_cpu 检查集群cpu使用率，评估是否需要扩容"
    fi
}

function get_cluster_load()
{
    curl -d "query=avg(node_load1{instance=~'${instance:1}'} / on(instance) group_left node_uname_info{nodename=~'${nodes:1}'})&start=$start_time&end=$end_time&step=15s"  "http://$prometheus_svc/api/v1/query_range" -s > /tmp/cluster_load.json

#    max_load=`jq -r '.data.result[].values[][1]' /tmp/cluster_load.json | sort -nr | head -n1`
    avg_load=`jq -r '.data.result[].values[][1]' /tmp/cluster_load.json | awk '{sum+=$1} END {print sum/NR}'`

    echo "cluster_avg_load ok 当前值:$avg_load -"
}


function get_node_load()
{
    curl -d "query=avg(node_load1{instance=~'${instance:1}'} / on(instance) group_left(nodename) node_uname_info{nodename=~'${nodes:1}'})by(nodename)&start=$start_time&end=$end_time&step=15s"  "http://$prometheus_svc/api/v1/query_range" -s > /tmp/node_load.json
    curl -d "query=sum(kube_node_status_capacity_cpu_cores) by (node)&start=$start_time&end=$end_time&step=15s" "http://$prometheus_svc/api/v1/query_range" -s > /tmp/node_cpu_cores.json

    n=0
    node_load_info=""
    for i in `jq -c '.data.result[]' /tmp/node_load.json`
    do
        node_name=`echo $i | jq -r '.metric[]'`
        cpu_cores=`jq -c '.data.result[]' /tmp/node_cpu_cores.json | grep $node_name | awk -F '[0-9]+,"|"]' '{print $2}'`
        max_load=`echo $i | jq -r '.values[][1]' | sort -nr | head -n1`
#        echo "node_max_load ok 节点：$node_name,最大负载为：$max_load"
        if [ `echo "$max_load> $cpu_cores" | bc` -eq 1 ];then
            load_info="$node_name: $max_load>$cpu_cores "
            node_load_info=$load_info";"$node_load_info
            let n=$n+1
#        else
#            echo "node_load_usage ok $node_name -"
        fi
    done

    if [ $n -gt 0 ];then
        echo "node_load_overrun_num info 负载超过cpu核数的机器数量:$n,详细列表为:[$node_load_info] 请检查负载异常节点的监控"
    else
        echo "node_load_overrun_num ok 节点负载正常  -"
    fi
}

function get_master_detail()
{
    node_list=`kubectl get node --no-headers | grep master | awk '{print $1}'`
    nodes=''
    for node in ${node_list[@]}
    do
        nodes=$nodes"|"$node
    done

    instance_list=`kubectl get node -owide --no-headers | grep master | awk '{print $6}'`
    instance=''
    for i in ${instance_list[@]}
    do
        instance=$instance"|"$i:9100
    done


    curl -d "query=node_memory_MemAvailable_bytes{instance=~'${instance:1}'} / on(instance) group_left node_uname_info{nodename=~'${nodes:1}'}&start=$start_time&end=$end_time&step=15s"  "http://$prometheus_svc/api/v1/query_range" -s > /tmp/master_memory.json

    curl -d "query=sum((avg(delta(node_cpu_seconds_total{mode='idle', instance=~'${instance:1}'}[2m]) / 120) by (instance) * 100 )) by (instance)&start=$start_time&end=$end_time&step=15s"  "http://$prometheus_svc/api/v1/query_range" -s > /tmp/master_cpu_idle.json

    curl -d "query=sum(rate(node_network_receive_bytes_total{device=~'br0|eth0|p4p1|p4p2|p1p1|p1p2', instance=~'${instance:1}'}[5m]) / on(instance) group_left node_uname_info{nodename=~'${nodes:1}'})  by (instance,device) > 0&start=$start_time&end=$end_time&step=15s"  "http://$prometheus_svc/api/v1/query_range" -s > /tmp/master_traffic.json

    #cpu
    for i in `jq -c '.data.result[]' /tmp/master_cpu_idle.json`
    do
        node_ip=`echo $i | jq -r '.metric[]' | awk -F ':' '{print $1}'`
        idle_cpu=`echo $i | jq -r '.values[][1]' | awk '{sum+=$1} END {print sum/NR}'`
        avg_cpu=`echo "100 - $idle_cpu" | bc`
        if [ `echo "$avg_cpu < 70" | bc` -eq 1 ];then
            echo "master_cpu_usage-$node_ip ok 节点cpu使用正常  -"
        elif [ `echo "$avg_cpu >= 70" | bc` -eq 1 ];then
            echo "master_cpu_usage-$node_ip error master节点$node_ip-cpu使用率超过阈值,当前值:$avg_cpu% 检查cpu过高节点的监控"
        fi
    done

    #memory
    for i in `jq -c '.data.result[]' /tmp/master_memory.json`
    do
        node_ip=`echo $i | jq -r '.metric.instance' | awk -F ':' '{print $1}'`
        node_name=`kubectl get node -owide | grep $node_ip | awk '{print $1}'`
        mem_avail=`echo $i | jq -r '.values[][1]' | awk '{sum+=$1} END {print (sum/NR)/(1024*1024*1024)}'`
        mem_total=`curl -d "query=sum(kube_node_status_capacity_memory_bytes{node='$node_name'}) by (node)" "http://$prometheus_svc/api/v1/query" -s | jq -r '.data.result[].value[1]' | awk '{print $1/(1024*1024*1024)}'`

        if [ `echo "scale=4; ($mem_avail / $mem_total) > 0.3" | bc ` -eq 1 ];then
            echo "master_memory_usage-$node_ip ok 节点内存使用正常 -"
        elif  [ `echo "scale=4; ($mem_avail / $mem_total) <= 0.3" | bc` -eq 1 ];then
            echo master_memory_usage-$node_ip error master节点$node_ip-内存使用率超过阈值,当前值:`echo "scale=4; 100 - ($mem_avail / $mem_total)*100" | bc`"% 检查内存过高节点的监控"
        fi
    done

    #network
    for i in `jq -c '.data.result[]' /tmp/master_traffic.json`
    do
        node_ip=`echo $i | jq -r '.metric.instance' | awk -F ':' '{print $1}'`
        traffic_max=`echo $i | jq -r '.values[][1]' | sort -nr | head -n1 | awk '{print $1*8/(1024*1024)}'`
        if [ `echo "$traffic_max < 700" | bc ` -eq 1 ];then
            echo "master_traffic-$node_ip ok 节点网络带宽正常 -"
        elif [ `echo "$traffic_max >= 700" | bc ` -eq 1 ];then
            echo master_traffic-$node_ip error master节点$node_ip"网络带宽超过阈值,当前值:$traffic_max"Mb 检查带宽异常节点的监控
        fi
    done

}



get_cluster_cpu
get_cluster_load
get_node_load
get_master_detail
