#!/bin/bash -x

function gpu_usage() {
        name="gpu_usage"
        domain_name=`cat /checkers/gpu-usage/domain-list |grep $CLUSTER |awk '{print $2}'`
        if [[ -z  $domain_name ]];
        then
          echo "$name" "info" "该集群不在清单中" "-"
          return 0
        fi
        res=`curl http://$domain_name/api/v1/query?query=sum%28DCGM_FI_DEV_FB_USED%29%2F%28sum%28DCGM_FI_DEV_FB_FREE%29%2Bsum%28DCGM_FI_DEV_FB_USED%29%29 `
        error_code=`echo $?`
        if [ $error_code -ne 0 ]
        then
                echo $name "error" "请求出错" "请检查网络状态及url是否正确"
        else
                usage=`echo $res |jq '.data.result' |jq '.[0].value'|jq -r '.[1]'`
                error_code_json=`echo $?`
                if [ $error_code_json -ne 0 ]
                then
                        echo $name "error" "json配置文件解析出错或读取未存在字段" "-"
                else
                        usage=`echo "$usage * 100 / 1" |bc`
                        if [ $usage -ge 90 ]
                        then
                                echo $name "error" "gpu占用率为$usage%,超出90%" "-"
                        elif [ $usage -ge 80 ]
                        then
                                echo $name "warn" "gpu占用率为$usage%,超出80%" "-"
                        else
                                echo $name "ok" "gpu占用率为$usage%" "-"
                        fi
                fi

        fi

}

gpu_usage
