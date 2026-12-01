# 用法：make build SERVICE=order-service
SERVICE ?= order-service

build:
	cd src/$(SERVICE) && go clean && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(SERVICE) .
	rm -rf dist && mkdir -p dist && cp src/$(SERVICE)/$(SERVICE) dist/
