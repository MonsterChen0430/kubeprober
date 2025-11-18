FROM hub-dev.hexin.cn/tmp/golang:1.16.7 AS builder

# specify the probe to build
ARG PROBER
# specify the apps under probe to build, all if not specified
ARG APPS
ENV PROBER=probe
ENV APPS=${APPS}
ENV GOPROXY http://repositories-public.myhexin.com:8087/repository/go-public
COPY . /probers/

RUN  cd /probers && \
     echo "workdir: $(pwd)"     && \
        echo "content: $(ls -lh)"  && \
       bash ./build.sh --prober=${PROBER} --apps=${APPS}




FROM hub-dev.hexin.cn/k8s/probe-baseimage:latest

COPY --from=builder /checkers checkers
COPY run.sh /checkers/run.sh

WORKDIR /checkers
RUN chmod +x /checkers/run.sh /bin/kubectl /bin/report-status

ENTRYPOINT ["/checkers/run.sh"]

