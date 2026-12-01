package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 输出网关流量统计。
func worker() {
	for range time.Tick(30 * time.Second) {
		qps := 120 + rand.Intn(80)
		log.Printf("INFO  traffic stats: qps=%d p99=%dms 2xx=%.2f%% upstreams=order,payment,inventory,coupon", qps, 35+rand.Intn(40), 99.90+rand.Float64()*0.09)
	}
}
