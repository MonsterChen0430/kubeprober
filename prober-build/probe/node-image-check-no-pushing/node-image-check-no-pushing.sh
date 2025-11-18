#!/bin/sh

# Harbor仓库地址（传入参数）
HARBOR_ADDRESS=$1
HARBOR_USERNAME=$2
HARBOR_PASSWORD=$3

# Harbor API的基本信息
HARBOR_API_URL="http://$HARBOR_ADDRESS/api/v2.0"
HOSTNAME=`hostname`
PUSH_STATUS=""

# 检查是否传入了Harbor地址
if [ -z "$HARBOR_ADDRESS" ]; then
    echo node_image_check_no_pushing_error_${HOSTNAME} error "缺少镜像仓库地址"
    exit 0
fi

# 获取当前节点上的所有Docker镜像
get_local_images() {
    docker images --format "{{.Repository}}:{{.Tag}}" |grep -v ":<none>" | grep "$HARBOR_ADDRESS/"
}

# 检查镜像是否存在于Harbor仓库
check_image_in_harbor() {
    local image_name=$1
    local project repo tag
    tag=${image##*:}
    if [ "$tag" = "<none>" ];then
      return 0
    fi
    image_temp=${image%:*}
    
    project=$(echo "$image_temp" | awk -F'/' '{print $2}')
    repo=$(echo "$image_temp" | cut -d'/' -f3-)
    repo=$(echo "$repo"| sed 's#/#%252F#g')

    local url="$HARBOR_API_URL/projects/$project/repositories/$repo/artifacts/$tag"
    local response=$(curl -s -o /dev/null -w "%{http_code} %{time_total}" -u "$HARBOR_USERNAME:$HARBOR_PASSWORD" "$url")
    local status_code=$(echo $response | awk '{print $1}')
    local total_time=$(echo $response | awk '{print $2}')
    total_time_sum=$(echo "$total_time_sum + $total_time" | bc)
    if [ "$status_code" -eq 200 ]; then
        return 0
    else
        return 1
    fi
}

# 主逻辑
main() {
   local images=$(get_local_images)

    if [ -z "$images" ]; then
        echo node_image_check_no_pushing_info_${HOSTNAME} info "$NODE_NAME 节点未发现 $HARBOR_ADDRESS 相关镜像" ======
        exit 0
    fi

    for image in $images; do
        if check_image_in_harbor "$image"; then
            echo "Image $image already exists in Harbor. Skipping..." >> /dev/null
        else
            echo "Image $image does not exist in Harbor. Pushing..." >> /dev/null
            PUSH_STATUS+="$image"$'\n'  
        fi
    done
    IMAGES_NUM=$(echo "$images"| wc -l)
    if [ -n "$PUSH_STATUS" ]; then
        echo node_image_check_no_pushing_error_${HOSTNAME} error ${PUSH_STATUS} "请手动同步相关镜像"
    else
         echo node_image_check_no_pushing_info_${HOSTNAME} info "校验节点镜像数量:$IMAGES_NUM" ======
    fi
}

# 执行主逻辑
main