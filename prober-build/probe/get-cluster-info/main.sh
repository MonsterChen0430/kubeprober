#!/bin/bash -x


namespaces="k8s-manager,kube-system"
namespaces=$(echo $namespaces| sed 's/,/\'$'\n''/g')
if [ -z "$namespaces" ];then
    namespaces=$(kubectl get ns --no-headers | awk '{print $1}')  
fi
exclude_harbors="hub.hexin.cn:9544"
exclude_harbors=$(cecho $exclude_harbors| sed 's/,/\'$'\n''/g')
exclude_pattern=""
if [ ! -z "$exclude_harbors" ];then 
  for harbor in $exclude_harbors;do
    exclude_pattern="${exclude_pattern}${harbor}/|"
  done
  exclude_pattern=${exclude_pattern%|}
fi

images=""
for ns in $namespaces;do
  temp_images=$(kubectl get pods -n "$ns" -o jsonpath={.items[*].spec.containers[*].image}| tr -s '[[:space:]]' '\n' |sort -u |grep -vE "$exclude_pattern")
  temp_init_images=$(kubectl get pods -n "$ns" -o jsonpath={.items[*].spec.initContainers[*].image}| tr -s '[[:space:]]' '\n' |sort -u |grep -vE "$exclude_pattern")
  if [[ -n "$temp_init_images" ]];then
    if [[ -n "$temp_images" ]];then
      temp_images=$(printf "%s\n%s" "$temp_images" "$temp_init_images")
    else
      temp_image=$temp_init_images
    fi
  fi
  if [[ -n "$images" ]];then
    images=$temp_images
  else
    images=$(printf "%s\n%s" "$images" "$temp_images")
  fi 
done
images=$(echo $images| grep -v '^$' | sort -u)

sudo kubectl get ep -n kube-system |grep kube-controller-manager >/dev/null
if [[ $? -eq 0 ]];then
  manager_leader=$(sudo kubectl get ep -n kube-system  kube-controller-manager -o jsonpath='{.metadata.annotations.control-plane\.alpha\.kubernetes\.io/leader}' | jq '.holderIdentity'  | sed 's/\"//g'  | awk -F '_' '{print $1}')
  echo $(sudo kubectl get ep -n kube-system  kube-controller-manager -o jsonpath='{.metadata.annotations.control-plane\.alpha\.kubernetes\.io/leader}' | jq '.holderIdentity'  | sed 's/\"//g'  | awk -F '_' '{print $1}')
else 
  manager_leader=$(sudo kubectl  get lease -nkube-system  kube-controller-manager |grep -v HOLDER|awk -F '_' '{print $1}'|awk '{print $2}')
  echo $(sudo kubectl  get lease -nkube-system  kube-controller-manager |grep -v HOLDER|awk -F '_' '{print $1}'|awk '{print $2}')
fi
allnode=$(sudo kubectl  get node -owide --no-headers|awk '{print $6}')
echo $(sudo kubectl  get node -owide --no-headers|awk '{print $6}')
etcd=$(sudo kubectl get pods -o wide -n kube-system  | grep apiserver | egrep -v "bypass|gateway"| head -1  | awk '{print $1}' |xargs sudo  kubectl describe pods -n kube-system | grep "etcd-servers"|head -n 1 | awk -F '=' '{print $2}')
echo $(sudo kubectl get pods -o wide -n kube-system  | grep apiserver | egrep -v "bypass|gateway"| head -1  | awk '{print $1}' |xargs sudo  kubectl describe pods -n kube-system | grep "etcd-servers"|head -n 1 | awk -F '=' '{print $2}')
master_node=$(kubectl get node -l node-role.kubernetes.io/master --no-headers| awk '{print $1}')
for node in $master_node;do
  pod=$(kubectl get pod -n kubeprober --no-headers -o wide|grep Running| grep nsenter| grep $node| awk '{print $1}')
  kubectl exec -n kubeprober $pod -- sh -c "echo \"$manager_leader\" > /usr/local/nagios/libexec/kube-controller-manager-leader.txt"
  kubectl exec -n kubeprober $pod -- sh -c "echo \"$allnode\" > /usr/local/nagios/libexec/allnode.txt"
  kubectl exec -n kubeprober $pod -- sh -c "echo \"$etcd\" > /usr/local/nagios/libexec/etcd_endpoint.txt"
  kubectl exec -n kubeprober $pod -- sh -c "echo \"$images\" > /usr/local/nagios/libexec/cluster_images_external.txt"
done

