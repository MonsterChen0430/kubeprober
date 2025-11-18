

masters=`kubectl get node -l node-role.kubernetes.io/master --no-headers -owide 2>/dev/null | awk '{print $1}'`
for master in ${masters[@]};
do
  node=`kubectl get pods -l name=nsenter -n kubeprober  --no-headers 2>/dev/null |grep ${master}`
  if [[ -z ${node} ]];
  then
    echo "${master}-helm"  "ERROR" "this master node do have nsenter pod " "-"
    continue
  fi
  kubectl cp /checkers/helm-check/helm-check.sh ${node}:/tmp/helm-check.sh -nkubeprober 2>/dev/null
#  kubectl cp ./helm-check.sh ${node}:/tmp/helm-check.sh -nkubeprober
  kubectl exec  $node -nkubeprober -- bash /tmp/helm-check.sh 2>/dev/null
done
