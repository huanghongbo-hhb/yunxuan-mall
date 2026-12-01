FROM koderover.tencentcloudcr.com/koderover-demo/ubuntu:20.04

ARG service

WORKDIR /workspace

# 构建阶段会把对应服务的可执行文件放到 dist/ 下
COPY dist/ /workspace/
COPY configs/${service}.yaml /workspace/config.yaml
