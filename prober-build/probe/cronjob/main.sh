#!/bin/bash -x



job_num_before_clear=`kubectl get job -A  --no-headers 2>/dev/null |wc -l`
echo "job_num_before_clear" "INFO" "${job_num_before_clear}" "-"

kubectl get job -nkubeprober  --no-headers  |grep '1/1' |awk '{print $1}'|xargs -i kubectl delete job {} -nkubeprober 1>/dev/null 2>&1

job_num_after_clear=`kubectl get job -A  --no-headers 2>/dev/null |wc -l`
echo "job_num_after_clear" "INFO" "${job_num_after_clear}" "-"

kubectl get cronjob  -A  -ocustom-columns=name:.metadata.name,cron:.spec.schedule,lastScheduleTime:.status.lastScheduleTime --no-headers 2>/dev/null |awk '{print "cronjobName:"$1", INFO cron:"$2" "$3" "$4" "$5" "$6",lastScheduleTime:"$7" -"}'

#for cronjob_meta in ${cronjobs[@]};
#do
#  metas=(${cronjob_meta//,/ })
#  echo "${metas[0]}" "INFO" "${metas[1]} ${metas[2]} ${metas[3]} ${metas[4]} ${metas[5]} ${metas[6]};${metas[7]}" "-"
#  done


