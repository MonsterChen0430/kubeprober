
# ProbeAgent Architecture
![ProbeAgent Architecture](../docs/assets/probe-agent.jpg)

## 拓展probe
### probe/下添加子目录 子目录即为之后巡检项的名称

### 子目录下创建main.sh

### main.sh(必须该名字)脚本逻辑编写

```
#!/bin/bash -x

#脚本内可以使用kubectl 权限受kubeprober-worker-role(ClusterRole) 限制
masters=`kubectl get node -l node-role.kubernetes.io/master= --no-headers -owide |awk '{print $1 " " $6}'`

function demo() {
  #  检查不通过
  echo "demo_1" "error" "有问题1" "解决问题1"
  echo "demo_2" "info"  "有问题2" "解决问题2"
  echo "demo_2" "warn"  "有风险"  "建议修复"
# 检查ok
  echo "demo_3" "ok" "-" "-"
}

# execute
demo

```
### 如果脚本需要在每个节点执行，那么main.sh写法如下
```
kubectl probe  node   /checkers/[子目录名]/[子目录下需要每个节点执行的脚本名]

```
###　真正执行的脚本内容照常编写即可