#!/bin/bash -x


function jobs_check() {
    echo "job_check:"
    job_msg=`kubectl get job -A  --no-headers 2>/tmp/err.log -ocustom-columns=:.metadata.namespace | uniq -c |awk '{print $2"="$1}'`
    errmsg=$(cat /tmp/err.log|egrep -v "^I")
    if [[ -n `echo $errmsg` ]];
    then
      echo "job_count_failed" "ERROR" "$errmsg" "/"
    fi
    count=0
    msg=
    for jobmsg in $job_msg;
    do
        arr=(${jobmsg//=/ })
        ns=${arr[0]}
        val=${arr[1]}
        count=`expr $count + $val`
        msg=$msg$jobmsg,
    done
    
    
    if [[  $count -ge 500 ]];
    then
      echo "job_count" "ERROR" "总数量:$count;$msg" "job数量达到上限(500),请及时处理"
    elif [[ $count -ge 400 ]];
    then
      echo "job_count" "WARN" "总数量:$count;$msg" "job数量接近上限(500),请注意job水位"
    else
      echo "job_count" "INFO" "总数量:$count;$msg" "/"
    fi
}
jobs_check

function ipvs_cnt_check() {
    echo "ipvs_check:"
    
}

