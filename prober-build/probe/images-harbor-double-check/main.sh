#!/bin/bash -x

harbor_address=$(cat /opt/probe-config | grep harbor_address | awk '{print $2}')
harbor_user=$(cat /opt/probe-config | grep harbor_user | awk '{print $2}')
harbor_password=$(cat /opt/probe-config | grep harbor_password | awk '{print $2}')

kubectl probe node /checkers/images-harbor-double-check/images-harbor-double-check.sh $harbor_address $harbor_user $harbor_password