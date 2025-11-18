# Build the manager binary
FROM hub-dev.hexin.cn/tmp/golang:1.16.7 as builder

ARG PLUGIN_IMAGE_NAME
WORKDIR /workspace
ENV APP=${PLUGIN_IMAGE_NAME}
ENV GOPROXY http://repositories-public.myhexin.com:8087/repository/go-public

#GOINSECURE=gitlab.myhexin.com;
#GOSUMDB=off;
#GOENSECURE=gitlab.myhexin.com;
#GONOPROXY=gitlab.myhexin.com;
#GOPRIVATE=gitlab.myhexin.com,go.hexin.cn
COPY . /workspace
# Build
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -a -o ${APP} ./cmd/${APP}/${APP}.go

FROM hub-dev.hexin.cn/k8s/centos:7
ARG APP
ENV APP=${APP}
WORKDIR /


RUN touch /opt/readiness.sh
COPY --from=builder /workspace/${APP} .
COPY ./templates /templates
CMD [ "sh", "-c", "/${APP}"]