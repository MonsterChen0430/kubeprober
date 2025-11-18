#!/bin/bash -x

masters=`kubectl get node -l node-role.kubernetes.io/master= --no-headers -owide 2>/dev/null |awk '{print $1 "," $6}' `
by_passes=`kubectl get pod -nkube-system -l component=kube-apiserver-bypass --no-headers -owide  2>/dev/null  |awk '{print $1 "," $6}'`



function apiserver_health() {
  for master in ${masters[@]};
  do
     #echo $master
     arr=(${master//,/ })
     node_name=${arr[0]}
     name=kube-apiserver-${node_name}
     node_ip=${arr[1]}
     advice="请查看${node_name}节点apiserver容器状态"
     healthz ${name} ${node_ip} ${advice}
  done

  for by_pass in ${by_passes[@]};
  do
     arr=(${by_pass//,/ })
     name=${arr[0]}
     pod_ip=${arr[1]}
     advice="请查看该旁路apiserver容器状态"
     healthz ${name} ${pod_ip} ${advice}
  done
}


function healthz(){
  name=$1
  ip=$2
  advice=$3
  msg=`curl -k -s -S   https://${ip}:6443/healthz 2>/tmp/${name}.error`
       errMsg=$(< /tmp/${name}.error)
       if [[ -z $msg ]];
       then
         echo "${name}_healthz" "ERROR" "$errMsg"  ${advice}
       elif [[ ${msg} == "ok" ]];
       then
         echo "${name}_healthz" "ok" "-"  "-"
       else
         echo "${name}_healthz" "ERROR"  "$msg"   ${advice}
       fi
}
function apiserver_restart_count() {
  for master in ${masters[@]};
  do
         arr=(${master//,/ })
         node_name=${arr[0]}
         node_ip=${arr[1]}
         # 系统apiserver命名
         apiserver_name=kube-apiserver-${node_name}
         restart_count ${apiserver_name}  ${node_ip}
  done

  for by_pass in ${by_passes[@]};
  do
     arr=(${by_pass//,/ })
     name=${arr[0]}
     pod_ip=${arr[1]}
     restart_count ${name} ${pod_ip}
  done
}

function restart_count() {
      last_day=$(date -d "-1 day" "+%s")
      name=$1
      ip=$2
#      advice=$3
      msg=-
      advice=-
      print_level=INFO
      count=`kubectl get pod ${name} -nkube-system  -o jsonpath={.status.containerStatuses[0].restartCount} 2>/tmp/${name}-restart_count.error`
      errMsg=$(< /tmp/${name}-restart_count.error)
      if [[  $count == 0 ]];
      then
        count=0
        msg="累计重启:${count}"
      elif [[ $(grep '^[[:digit:]]*$' <<< ${count}) ]];
      then
        print_level=WARN
        msg="累计重启:${count}"
        start_time=`kubectl get pod ${name} -nkube-system  -o jsonpath="{.status.containerStatuses[0].state.running.startedAt}" 2>/dev/null`
        start_second=$(date -d "${start_time}" "+%s" )
        if [[ ${start_second} -ge ${last_day}  ]];
        then
            print_level=ERROR
            advice=请关注上次重启的原因
        status=`kubectl get pod ${name} -nkube-system  -o jsonpath="exitCode:"{.status.containerStatuses[0].lastState.terminated.exitCode},"reason:"{.status.containerStatuses[0].lastState.terminated.reason},"startedAt:"{.status.containerStatuses[0].lastState.terminated.startedAt},"finishedAt:"{.status.containerStatuses[0].lastState.terminated.finishedAt} 2>/dev/null`
        msg="累计重启:${count},上次容器状态:["${status}"]"
        fi
      else
        print_level=ERROR
        msg=${errMsg}
        advice="请根据报错信息进行定位修复"
      fi
      echo "${name}_restart" "${print_level}" "${msg}" "${advice}"
}

function apiserver_config_check() {
  configs=()
  for master in ${masters[@]};
  do
         arr=(${master//,/ })
         node_name=${arr[0]}
         node_ip=${arr[1]}
         # 系统apiserver命名
         apiserver_name=kube-apiserver-${node_name}
         config_check ${apiserver_name} ${node_ip}
  done
  for by_pass in ${by_passes[@]};
  do
     arr=(${by_pass//,/ })
     name=${arr[0]}
     pod_ip=${arr[1]}
     config_check ${name} ${pod_ip}
  done
}
function config_check() {
    name=$1
    ip=$2
    print_level=WARN
    err_msg=
    advice=请添加该配置
    config_array=`kubectl get pod ${name} -nkube-system  -o jsonpath={.spec.containers[0].command[*]} `
    if [[ ! "${config_array[@]}" =~ "--allow-privileged"  ]];
    then
    err_msg=${err_msg}" --allow-privileged"
    fi
    if [[ ! "${config_array[@]}" =~ "--insecure-port" ]];
    then
      err_msg=${err_msg}" --insecure-port"
    fi
    if [[ ! "${config_array[@]}" =~ "--audit-policy-file" ]];
    then
      err_msg=${err_msg}" --audit-policy-file"
    fi
    if [[ ! "${config_array[@]}" =~ "--audit-log-path" ]];
    then
      err_msg=${err_msg}" --audit-log-path"
    fi
    if [[ ! "${config_array[@]}" =~ "--audit-log-maxage" ]];
    then
      err_msg=${err_msg}" --audit-log-maxage"
    fi
    if [[ ! "${config_array[@]}" =~ "--audit-log-maxsize" ]];
    then
      err_msg=${err_msg}" --audit-log-maxsize"
    fi
    if [[ -n ${err_msg} ]];
    then
      err_msg=${err_msg}" not set "
    fi
    mount_array=`kubectl get pod ${apiserver_name}  -nkube-system  -o jsonpath={.spec.volumes[*]}`
    if [[ ! "${mount_array[@]}" =~ "name:audit" ]];
    then
      err_msg=${err_msg}"; audit file didn't mount"
    fi
    flag=
    for mount in ${mount_array[@]};
    do
      if [[  "${mount[@]}" =~ "audit-log"  ]];
      then
        flag=1
        if [[ ! "${mount_array[@]}" =~ (type:Directory.*audit-log|audit-log.*type:Directory) ]];
        then
          err_msg=${err_msg}"; audit log volume should be Directory type "
        fi
      fi
    done
    if [[ -z ${flag} ]];
    then
      err_msg=${err_msg}"; audit log didn't mount "
    fi
    if [[ -n ${err_msg} ]];
    then
      echo ${name}_config ${print_level} ${err_msg}  ${advice}
    fi
}

function audit_log_collect_check(){
    name=$1
    ip=$2
    env_names=(`kubectl get pod ${name} -nkube-system  -o jsonpath='{range .spec.containers[0].env[*]}{.name}{"\n"}{end}' |grep "aliyun_logs_audit" 2>/dev/null`)
    aliyun_logs_audit_exist=
    aliyun_logs_audit_tags_exist=
    for env in ${env_names[@]}
    do
      if [[ ${env} == "aliyun_logs_audit" ]];
      then
        aliyun_logs_audit_exist=true
      fi
            if [[ ${env} == "aliyun_logs_audit_tags" ]];
            then
              aliyun_logs_audit_tags_exist=true
            fi
    done
    if [[  -n ${aliyun_logs_audit_exist} && -n ${aliyun_logs_audit_tags_exist} ]];
    then
      echo "${name}_audit_log_collect" "PASS" "已设置审计日志收集配置" "-"
    else
      echo "${name}_audit_log_collect" "WARN" "未设置审计日志收集配置" "请设置aliyun_logs_audit和aliyun_logs_audit_tags环境变量"
    fi
}

  for master in ${masters[@]};
  do
         arr=(${master//,/ })
         node_name=${arr[0]}
         node_ip=${arr[1]}
         # 系统apiserver命名
         apiserver_name=kube-apiserver-${node_name}
         advice="请查看${node_name}节点apiserver容器状态"

         healthz ${apiserver_name} ${node_ip} ${advice}
         restart_count ${apiserver_name}  ${node_ip}
         config_check ${apiserver_name} ${node_ip}
         audit_log_collect_check ${apiserver_name} ${node_ip}
  done
  for by_pass in ${by_passes[@]};
  do
     arr=(${by_pass//,/ })
     apiserver_name=${arr[0]}
     pod_ip=${arr[1]}
     advice="请查看该旁路apiserver容器状态"
     healthz ${apiserver_name} ${pod_ip} ${advice}
     restart_count ${apiserver_name} ${pod_ip}
     config_check ${apiserver_name} ${pod_ip}
  done