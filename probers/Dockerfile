FROM hub.hexin.cn:9082/k8s/alpine:v3.9 AS builder

# specify the probe to build
ARG PROBER
# specify the apps under probe to build, all if not specified
ARG APPS
ENV PROBER=${PROBER}
ENV APPS=${APPS}

COPY probers /

RUN  cd /probers && \
     echo "workdir: $(pwd)"     && \
        echo "content: $(ls -lh)"  && \
        ./build.sh --prober=${PROBER} --apps=${APPS}




FROM hub.hexin.cn:9082/tmp/probe-baseimage:gc-build


COPY --from=builder /checkers checkers
COPY probers/run.sh /checkers/run.sh

WORKDIR /checkers
RUN chmod +x /checkers/run.sh

CMD [ "sh", "-c", "/checkers/run.sh"]

