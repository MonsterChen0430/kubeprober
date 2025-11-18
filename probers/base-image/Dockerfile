FROM hub-dev.hexin.cn/baseimages/alpine:3.9
WORKDIR /

COPY bin/kubectl /bin
COPY bin/report-status /bin
COPY bin/kubectl-probe* /usr/local/bin/
RUN chmod 755 /usr/local/bin/kubectl-probe*
RUN echo "http://repositories-public.myhexin.com:8081/repository/apk-alpine-proxy/v3.9/main" > /etc/apk/repositories  && \
    echo "http://repositories-public.myhexin.com:8081/repository/apk-alpine-proxy/v3.9/community" >> /etc/apk/repositories &&  \
    apk update && \
    apk add --no-cache jq mysql-client bash curl bc coreutils