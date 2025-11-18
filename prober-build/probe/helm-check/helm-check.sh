release_list=( default/cluster-ha k8s-manager/k8s-manager k8s-manager/addon kruise-system/kruise kube-system/metrics-server prometheus/prometheus )

for release in  ${release_list[@]};
do
  arr=(${release//\//\ })
  err=`helm get ${arr[1]} -n${arr[0]} 1>/dev/null`
  if [[ -z $err ]];
  then
    echo "$release"  "PASS" "-"  "-"
  fi
done
