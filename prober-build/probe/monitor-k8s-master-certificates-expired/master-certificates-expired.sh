#!/bin/bash -x
CERT_DIR='/etc/kubernetes/pki'
CERT_DIR2='/etc/kubernetes'
TIME=`date  +%Y%m%d%H`
Hostname=`hostname`
for crt_file in `find $CERT_DIR -name '*pem' -or -name '*crt'| grep -v key`;do
end_date=$(sudo /usr/bin/openssl x509 -in ${crt_file} -noout -dates|grep notAfter|awk -F'=' '{print $2}')
now=$[$(date '+%s' --date "${end_date}")-$(date '+%s')]
days=$[${now}/24/3600]
echo "$crt_file will be expired in ${days} days."  >> /tmp/$TIME
done
for crt_file in `find $CERT_DIR2 -name '*conf'| grep -v key`;do
end_date=""
if [ -f "$(cat ${crt_file}| grep client-certificate|awk '{print $2}'|tr -d "[:space:]")" ]; then
  path_cert=$(sudo cat ${crt_file}| grep client-certificate|awk '{print $2}'|tr -d "[:space:]")
  end_date=$(sudo /usr/bin/openssl x509 -in ${path_cert} -noout -dates|grep notAfter|awk -F'=' '{print $2}')
else
  end_date=$(cat ${crt_file}| grep client-certificate|awk '{print $2}'|tr -d "[:space:]"| base64 -d|openssl x509 -noout -enddate|grep notAfter|awk -F'=' '{print $2}')
fi
now=$[$(date '+%s' --date "${end_date}")-$(date '+%s')]
days=$[${now}/24/3600]
echo "$crt_file will be expired in ${days} days."  >> /tmp/$TIME
done
awk '{if($6 < 30) print}' /tmp/$TIME  >> /tmp/expires.$TIME
if [ -s "/tmp/expires.$TIME" ];then
    output="主机:[$Hostname],$(< /tmp/expires.$TIME)"
    echo ${Hostname}_certificates_expired error $output 请及时重签证书
    rm -rf /tmp/$TIME
    rm -rf /tmp/expires.$TIME
    exit 0
else
    output="主机:[$Hostname],$(< /tmp/$TIME)"
    echo ${Hostname}_certificates_expired info $output ======
    rm -rf /tmp/$TIME
    rm -rf /tmp/expires.$TIME
    exit 0
fi