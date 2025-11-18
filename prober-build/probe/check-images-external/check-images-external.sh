#!/bin/bash -x
images=`cat /usr/local/nagios/libexec/cluster_images_external.txt | tr -s ' ' '\n'`

IFS=$'\n' read -d '' -r -a image_array <<< "$images"
# 初始化缺少镜像的数组
missing_images=()
Hostname=`hostname`
# 检查每个镜像是否存在

for image in "${image_array[@]}"; do
  strip_prefix_image=$(echo $image | sed 's|^docker.io/||')
    if ! docker images --format "{{.Repository}}:{{.Tag}}" | grep "$image" > /dev/null && ! docker images --format "{{.Repository}}:{{.Tag}}" | grep "$strip_prefix_image" > /dev/null; then
        missing_images+=("$image")
    fi
done

# 如果有缺少的镜像，输出结果
if [ ${#missing_images[@]} -gt 0 ]; then
    echo ${Hostname}_node_check_images_external error "缺少外部镜像：${missing_images[*]}" "请在${Hostname}节点同步外部仓库镜像"
else
    echo ${Hostname}_node_check_images_external info "当前节点外部仓库镜像完整" ======
fi