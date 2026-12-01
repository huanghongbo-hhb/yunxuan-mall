FROM koderover.tencentcloudcr.com/koderover-demo/ubuntu:20.04

ARG service
ENV SERVICE=${service}

WORKDIR /workspace

COPY src/${service}/${service} /workspace/${service}

CMD ["/bin/sh", "-c", "/workspace/${SERVICE}"]
