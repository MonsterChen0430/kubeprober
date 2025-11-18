#!/bin/bash -x

master=''

tmpError=/tmp/scheduler_error.log

echo > $tmpError

function getMasterFromEndpointLock() {
  annotations=$(kubectl get ep -nkube-system kube-scheduler --no-headers -o custom-columns=id:.metadata.annotations 2>>$tmpError)
  master=$(echo $annotations | awk -F: '{print $3}' | awk -F, '{print $1}' | sed 's/\"//g' | awk -F_ '{print $1}')
}

function getMasterFromLeaseLock() {
  id=$(kubectl  get lease -nkube-system kube-scheduler -ocustom-columns=:.spec.holderIdentity 2>>$tmpError)
  master=$(echo $id | awk -F_ '{print $1}')
}

function health() {
  errorLog=/tmp/${master}-scheduler.error
  nsenter=$(kubectl get pods -nkubeprober -l name=nsenter --no-headers -owide 2>>$tmpError| grep $master | awk '{print $1}')
  if [ -z "$nsenter" ]; then
      echo "kube-scheduler_${master}" "warn" "not found pod 'nsenter', so could not GET /healthz for kube-scheduler" "-"
      return
  fi
  msg=$(kubectl exec -it -nkubeprober $nsenter -- sh -c "curl -k -s -S https://127.0.0.1:10259/healthz" 2>$errorLog)
  errMsg=$(< $errorLog)
  if [ -z "$msg" ]; then
      echo "kube-scheduler_${master}" "error" "$errMsg" "-"
      return
  fi
  if [ "$msg" = "ok" ]; then
      echo "kube-scheduler_${master}" "info" "$msg" "-"
      return
  fi
  echo "kube-scheduler_${master}" "error" "$msg" "-"
}

function checkHealth() {
  ep=$(kubectl get ep -nkube-system kube-scheduler --no-headers 2>>$tmpError)
  if [ -n "$ep" ]; then
      getMasterFromEndpointLock
  else
      getMasterFromLeaseLock
  fi

  if [ -z "$master" ]; then
      echo "kube-scheduler" "error" "not fount leader" "-"
      return
  fi

  podName=$(kubectl get pods -nkube-system -l component=kube-scheduler --no-headers -owide 2>>$tmpError | grep $master | awk '{print $1}')
  phase=$(kubectl get pods -nkube-system $podName -o custom-columns=:.status.phase 2>>$tmpError)
  if [ "${phase:1}" != "Running" ]; then
      echo "kube-scheduler_${master}" "error" "the master kube-scheduler is not Running" "-"
      return
  fi

  health
}

# entry point
checkHealth
