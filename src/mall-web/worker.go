package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 输出页面访问统计。
func worker() {
	for range time.Tick(30 * time.Second) {
		log.Printf("INFO  page views: home=%d detail=%d cart=%d checkout=%d", 300+rand.Intn(200), 500+rand.Intn(300), 80+rand.Intn(60), 30+rand.Intn(30))
	}
}
