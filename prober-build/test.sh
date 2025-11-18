#!/bin/bash

task_list=$(cat /opt/probe-config | grep probe_task | awk '{print $2}')
IFS=',' read -ra tasks <<< "$task_list"
current_dir="$PWD"

function exec_tasks() {
    for task in "${tasks[@]}"; do
      if [ -e "$current_dir/$task/main.sh" ]; then
        cd "$current_dir/$task"
        echo "$task:"
        sh main.sh
      else
        echo "$task任务脚本不存在"
      fi
    done
}

echo "执行检查脚本:$task_list"
sh exec_tasks 2>&1 >> /opt/probe-result