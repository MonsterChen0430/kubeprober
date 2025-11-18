#!/bin/bash -x

function test_health() {

        masters=`kubectl get node -l gpushare=true |awk '{if (NR > 1) {print $1} }'|xargs |sed 's/ /|/g'`
        if [[ -z ${masters} ]];
        then
          echo "nvidia-runtime" "info" "不存在gpu节点" "-"
          return 0
        fi
        pod_node_names=`kubectl get pod -owide -nkubeprober | egrep  "$masters" | grep nsenter | awk -F " " '{print \$1","\$7}'`
        file="/etc/docker/daemon.json"
        for pod_node_name in $pod_node_names
        do
                pod_name=`echo $pod_node_name | cut -d \, -f 1`

                node_name=`echo $pod_node_name | cut -d \, -f 2`
                echo $pod_name
                echo $node_name
                context=`kubectl exec ${pod_name} -n kubeprober cat $file`
                error_code_file=`echo $?`
                if [ $error_code_file -ne 0 ]
                then
                        echo "nvidia-runtime_${node_name}" "error" "不存在json配置文件" "-"
                        continue
                fi
                pattern=`echo $context |jq -r '.["default-runtime"]'`
                error_code_json=`echo $?`
                if [ $error_code_json -ne 0 ]
                then
                        echo "nvidia-runtime_${node_name}" "error" "json配置文件解析出错" "-"
                        continue
                fi
                if [ -z $pattern ]
                then
                        echo "nvidia-runtime_${node_name}" "warn" "default-runtime无数据" "-"
                elif [ $pattern == "nvidia" ]
                then
                        echo "nvidia-runtime_${node_name}" "ok" "采用runtime为nvidia" "-"
                else
                        echo "nvidia-runtime_${node_name}" "info" "采用runtime不是nvidia" "-"
                fi
        done

}

test_health
