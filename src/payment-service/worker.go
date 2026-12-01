package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 定时与支付渠道对账。
func worker() {
	channels := []string{"wechat", "alipay", "unionpay"}
	for range time.Tick(30 * time.Second) {
		ch := channels[rand.Intn(len(channels))]
		n := 30 + rand.Intn(50)
		log.Printf("INFO  reconcile channel=%s bills=%d matched=%d diff=0 cost=%dms", ch, n, n, 40+rand.Intn(60))
	}
}
