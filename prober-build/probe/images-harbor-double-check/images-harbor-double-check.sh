#!/bin/bash

# Harbor仓库地址（传入参数）
HARBOR_ADDRESS=$1
HARBOR_USERNAME=$2
HARBOR_PASSWORD=$3

# Harbor API的基本信息
HARBOR_API_URL="http://$HARBOR_ADDRESS/api/v2.0"
Hostname=`hostname`


PUSH_STATUS=""
PUSH_FAILED=""


# 检查是否传入了Harbor地址
if [ -z "$HARBOR_ADDRESS" ]; then
    echo images_harbor_check_${Hostname} error "缺少镜像仓库地址"
    exit 0
fi

# 获取当前节点上的所有Docker镜像
get_local_images() {
    docker images --format "{{.Repository}}:{{.Tag}}" | grep "$HARBOR_ADDRESS/"
}

# 检查镜像是否存在于Harbor仓库
check_image_in_harbor() {
    local image_name=$1
    local project=$(echo "$image_name" | cut -d'/' -f2 | cut -d':' -f1)
    local repo=$(echo "$image_name" | cut -d'/' -f3 | cut -d':' -f1)
    local tag=$(echo "$image_name" | cut -d'/' -f3 | cut -d':' -f2)
    
    if [ "$tag" = "<none>" ]; then
      return 0
    fi

    local url="$HARBOR_API_URL/projects/$project/repositories/$repo/artifacts/$tag"
    local status_code=$(curl -s -o /dev/null -w "%{http_code}" -u "$HARBOR_USERNAME:$HARBOR_PASSWORD" "$url")

    if [ "$status_code" -eq 200 ]; then
        return 0
    else
        return 1
    fi
}

# 推送镜像到Harbor
push_image_to_harbor() {
    local image_name=$1
    #echo "$(date): Pushing $image_name to Harbor..." 
    docker push "$image_name" >> /dev/null 2>&1
    if [ $? -eq 0 ]; then
        #echo "$(date): Successfully pushed $image_name" 
        PUSH_STATUS+="$image_name 推送成功;"
    else
        #echo "$(date): Failed to push $image_name" 
        PUSH_FAILED+="$image_name 推送失败;"
    fi
}

# 主逻辑
main() {
   local images=$(get_local_images)

    if [ -z "$images" ]; then
        echo images_harbor_check_${Hostname} info "$NODE_NAME 节点未发现 $HARBOR_ADDRESS 相关镜像"
        exit 0
    fi

    for image in $images; do
        #echo "Checking image: $image"
        if check_image_in_harbor "$image"; then
            echo "Image $image already exists in Harbor. Skipping..." >> /dev/null
        else
            echo "Image $image does not exist in Harbor. Pushing..." >> /dev/null
            push_image_to_harbor "$image"
        fi
    done
    
    
    if [ -n "$PUSH_STATUS" ]; then
        echo images_harbor_check_info_${Hostname} info ${PUSH_STATUS}
    fi
    if [ -n "$PUSH_FAILED" ]; then
        echo images_harbor_check_error_${Hostname} error ${PUSH_FAILED} "请手动同步相关镜像"
    fi
    if [[ -z "$PUSH_STATUS" && -z "$PUSH_FAILED" ]]; then
      echo images_harbor_check_status_${Hostname} ok "无需同步镜像" ======
      return 0
    fi
}

# 执行主逻辑
main