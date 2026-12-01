# 用法：make build SERVICE=order-service APP_VERSION=v1.9.0
SERVICE     ?= order-service
APP_VERSION ?= v1.8.0

build:
	cd src/$(SERVICE) && go clean && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build -ldflags "-s -w -X main.buildVersion=$(APP_VERSION)" -o $(SERVICE) .
	rm -rf dist && mkdir -p dist && cp src/$(SERVICE)/$(SERVICE) dist/
