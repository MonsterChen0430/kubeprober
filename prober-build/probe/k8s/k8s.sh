#!/bin/bash -x

function   is_allnamespace_podready(){
    declare -a ready_replicas=$(kubectl get po  --all-namespaces --no-headers |grep -v 'Completed\|probe\|Evicted'|awk -F '/|[ ]+' '{if ($3 != $4) print $1,$2,$3,$4,$5}')
    notready_pod=$(echo ${ready_replicas[@]})
    podname=$(echo ${ready_replicas[@]}|tr ' ' '\n' | xargs -n 5|awk '{if ($1=="default") print $2}')
    if [ ! -n "$notready_pod" ];then
        echo notready_pod  ok "-" "-"
    else
        echo notready_pod  error  当前集群状态异常的列表是${ready_replicas[@]}  请及时处理该异常Pod
    fi
}
function  cluster_taint(){
   taint_node=$(kubectl get node -o custom-columns=Name:.metadata.name,Taint:.spec.taints|grep -v 'none\|node-role.kubernetes.io/master\|evictor\|Name'|wc -l)
   if [ $taint_node  -eq 0 ];then
	echo  taint_node   ok "-"
   else
        echo taint_node info "$taint_node 节点存在不正常的污点" "请到具体集群查看"
   fi
}
function is_daemonset_ready() {
    if [[ $# == 1 ]]; then
        namespace=default
    else
        namespace=$2
    fi
    desiredNumberScheduled=$(kubectl get ds $1 -n $namespace -o jsonpath={.status.desiredNumberScheduled} 2> /dev/null)
    if [ $? -ne 0 ]; then        # maybe some components not exists anymore or renamed in some versions
        return
    fi
    numberReady=$(kubectl get ds $1 -n $namespace -o jsonpath={.status.numberReady})
    observedGeneration=$(kubectl get ds $1 -n $namespace -o jsonpath={.status.observedGeneration})
    if [[ -z $observedGeneration ]]; then
        echo $1 error "empty observedGeneration"
        return
    fi
    if [ $desiredNumberScheduled != $numberReady ]; then
        echo $1 error "desiredNumberScheduled != numberReady"
    else
        echo $1 ok
    fi
}


# check whether k8s core components status
function check_k8s_status() {
    is_components_healthy

    is_daemonset_ready calico-node kube-system
    is_daemonset_ready coredns kube-system
    is_daemonset_ready kube-proxy kube-system
    is_daemonset_ready nginx-ingress-controller kube-system

    is_deployment_ready calico-kube-controllers kube-system
}

# check k8s node ready status
function check_node_ready() {
    no_ready_nodes=`kubectl get node -l ecs!=true -o jsonpath='{range .items[*]}{.metadata.name}{" "}{range .status.conditions[?(@.type=="Ready")]}{.status}{"\n"}{end}{end}' | egrep 'False|Unknown' |awk '{print $1}'   2>/dev/null`

    if [[ -n ${no_ready_nodes} ]]; then
        echo k8s-nodeready error "存在notready的节点,[${no_ready_nodes[@]}]" "请检查notready原因"
    else
        echo k8s-nodeready ok  "-" "-"
    fi
}

# now only check whether cpu/mem resource & limit set
function check_resource() {
    if [[ $# != 5 ]]; then
        echo $2_$3 error "not enough params" "-"
        return 1
    fi

    res=$(kubectl get $1 -n $5 $2)
    if [[ "$res" == "" ]]; then
      #不存在的资源调过检查
      return 0
    fi

    res=
    if [[ $1 == "cronjob" ]];
    then
      res=$(kubectl get $1 -n $5 $2 -o jsonpath="{.spec.jobTemplate.spec.template.spec.containers[?(@.name=='$2')].resources.$3.$4}")
    else
      res=$(kubectl get $1 -n $5 $2 -o jsonpath="{.spec.template.spec.containers[?(@.name=='$2')].resources.$3.$4}")
    fi
    if [[ "$res" == "" ]]; then
        echo k8s-$2_$3_$4 info "$3_$4 not set" "请设置具体资源限制值"
    else
        echo k8s-$2_$3_$4 ok "-" "-"
    fi
}

# check whether k8s core components' resource set
function check_k8s_components_resources() {
    if [[ "$cluster_name" == terminus-captain || "$cluster_name" == baosheng-edge || "$is_cs" == true ]]; then
        return 0
    fi
    # 参数依次为 资源类型 资源名称   requests\limits  cpu\memory  命名空间
    check_resource ds kube-proxy requests cpu kube-system
    check_resource ds kube-proxy requests memory kube-system
    check_resource ds kube-proxy limits cpu kube-system
    check_resource ds kube-proxy limits memory kube-system

    check_resource deploy coredns requests cpu kube-system
    check_resource deploy coredns requests memory kube-system
    check_resource deploy coredns limits cpu kube-system
    check_resource deploy coredns limits memory kube-system

}

# check whether node is cordon
function check_node_cordon() {
    cordon_node=$(kubectl get nodes -o wide | grep -v NAME  | grep SchedulingDisabled | awk '{print $1}' | tr "\n" " ")
    if [ "$cordon_node" != "" ] >/dev/null 2>&1; then
        echo check_node_cordon error "there exists node: $cordon_node SchedulingDisabled" "非特殊情况请将节点uncordon"
    else
        echo check_node_cordon ok "-" "-"
    fi
}


function check_k8s_manager_resources() {
    check_k8s_manager_resources_by_type deploy
    check_k8s_manager_resources_by_type ds
    check_k8s_manager_resources_by_type sts
    check_k8s_manager_resources_by_type cronjob
}
function check_k8s_manager_resources_by_type() {
    arrs=(`kubectl get $1 -nk8s-manager -o jsonpath='{range .items[*]}{.metadata.name}{","}{"cpu:"}{.spec.template.spec.containers[0].resources.limits.cpu}{",memory:"}{.spec.template.spec.containers[0].resources.limits.memory}{"\n"}{end}' 2>/dev/null`)
    cpu_limit_not_set=()
    memory_limit_not_set=()
    for line in ${arrs[@]};
    do
      args=(${line//,/ })
      resource_name=${args[0]}
      cpu=${args[1]#cpu:}
      memory=${args[2]#memory:}
      if [[ -z $cpu ]];
      then
        cpu_limit_not_set[${#cpu_limit_not_set[@]}]=${resource_name}
      fi
      if [[ -z $memory ]];
      then
        memory_limit_not_set[${#memory_limit_not_set[@]}]=${resource_name}
      fi
    done
    if [[ -n ${cpu_limit_not_set} ]];
    then
      echo $1_cpu_limit_in_k8s-manager info "those resources cpu limit not set: [${cpu_limit_not_set[@]}]" "请设置具体资源限制值"
    else
      echo $1_cpu_limit_in_k8s-manager PASS "-" "-"
    fi
    if [[ -n ${memory_limit_not_set} ]];
    then
      echo $1_memory_limit_in_k8s-manager info "those resources memory limit not set: [${memory_limit_not_set[@]}]" "请设置具体资源限制值"
    else
      echo $1_memory_limit_in_k8s-manager PASS "-" "-"
    fi
}
#Checck  node ready
check_node_ready
# Check allnamespace fail po
is_allnamespace_podready
#Check  whether node is cordon
check_node_cordon
#now only check whether cpu/mem resource & limit set
check_k8s_components_resources
check_k8s_manager_resources
#Check whether the node has abnormal tains
cluster_taint
