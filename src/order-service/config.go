package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

const defaultConfigFile = "/workspace/config.yaml"

// loadConfig 读取随镜像发布的运行配置（简单的 key: value 格式）。
func loadConfig() map[string]string {
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		path = defaultConfigFile
	}
	cfg := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		log.Printf("WARN  config file %s not found, using defaults", path)
		return cfg
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			cfg[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	log.Printf("INFO  loaded config %s: order_timeout=%sm max_items=%s coupon_stack=%s",
		path, cfg["order_timeout_minutes"], cfg["max_items_per_order"], cfg["coupon_stack_enabled"])
	return cfg
}
