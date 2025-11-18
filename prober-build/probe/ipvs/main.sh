proxy_modes=$(cat /opt/probe-config | grep proxy_mode | awk '{print $2}')
kubectl probe  node   /checkers/ipvs/ipvs.sh  $proxy_modes
