#!/bin/bash -x
#  检查不通过的必须 要有错误信息和 修复建议
  echo "demo_1" "error" "有问题1" "解决问题1"
  echo "demo_1" "error" "有问题11" "解决问题1"
  echo "demo_1" "error" "有问题111" "解决问题1"
  echo "demo_2" "info" "有问题2" "解决问题2"
  echo "demo_2" "info" "有问题2" "解决问题2"
  echo "demo_2" "info" "有问题2" "解决问题3"
  echo "demo_2" "warn"  "有风险"  "建议修复"
# 检查ok的可以没有 错误信息 和 修复建议
  echo "demo_3" "ok" "-" "-"