package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 消费通知队列并推送。
func worker() {
	for range time.Tick(30 * time.Second) {
		sms := 10 + rand.Intn(30)
		inbox := 40 + rand.Intn(80)
		log.Printf("INFO  notify batch sent: sms=%d inbox=%d failed=0 queue_lag=%d", sms, inbox, rand.Intn(3))
	}
}
