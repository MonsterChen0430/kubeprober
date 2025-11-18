#!/bin/bash -x
components=$(cat /opt/probe-config | grep component_creation_time_validation | awk '{print $2}')

if [ -z "$components" ]; then
  components="
  calico-node
fi

pattern=""
for c in $components; do
  pattern="${pattern}${c}.*|"
done
if [ ! -z "$pattern" ]; then
  pattern=${pattern%|}
fi

pods=$(kubectl get pod -A -o wide --no-headers | egrep "$pattern" | awk '{print $1, $2, $6}')
threshold="350d"
warn_threshold="330d"

convert_to_seconds() {
  local duration=$1
  local total_seconds=0

  while [[ $duration =~ ([0-9]+)([dhms]) ]]; do
    case "${BASH_REMATCH[2]}" in
      d) total_seconds=$((total_seconds + ${BASH_REMATCH[1]} * 1440 * 60)) ;;
      h) total_seconds=$((total_seconds + ${BASH_REMATCH[1]} * 60 * 60)) ;;
      m) total_seconds=$((total_seconds + ${BASH_REMATCH[1]} * 60)) ;;
      s) total_seconds=$((total_seconds + ${BASH_REMATCH[1]})) ;;
    esac
    duration=${duration#*${BASH_REMATCH[0]}}
  done
  echo $total_seconds
}

time_threshold=$(convert_to_seconds "$threshold")
warn_time_threshold=$(convert_to_seconds "$warn_threshold")
pod_list=""
warn_pod_list=""

while IFS= read -r line; do
  ns=$(echo "$line" | awk '{print $1}')
  pod_name=$(echo "$line" | awk '{print $2}')
  t=$(echo "$line" | awk '{print $3}')
  t_seconds=$(convert_to_seconds "$t")
  if (( t_seconds > time_threshold )); then
    pod_list="${pod_list}${ns}/${pod_name},"
    continue
  fi
  if (( t_seconds > warn_time_threshold )); then
    warn_pod_list="${warn_pod_list}${ns}/${pod_name},"
  fi
done <<< "$pods"

# 打印调试信息
#echo "Pod List: $pod_list"
#echo "Warn Pod List: $warn_pod_list"

if [[ ! -z "$pod_list" ]]; then
  pod_list=${pod_list%,}
  output="Pod 超过 $threshold 未重启，已经超时，请立即处理: $pod_list"
  echo "master_component_creation_time_validation_error error $output 请立即重启上述 Pod"
fi

if [[ ! -z "$warn_pod_list" ]]; then
  warn_pod_list=${warn_pod_list%,}
  output="Pod 超过 $warn_threshold 未重启，即将超时，请及时处理: $warn_pod_list"
  echo "master_component_creation_time_validation_warn error $output 请及时重启上述 Pod"
fi

if [[ -z "$pod_list" && -z "$warn_pod_list" ]]; then
  output="集群中不存在需要手动按时重启的 Pod"
  echo "master_component_creation_time_validation info $output ======"
fi