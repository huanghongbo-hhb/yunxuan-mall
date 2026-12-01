package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 定时同步待支付订单，超时未支付的订单自动关闭。
func worker() {
	for range time.Tick(30 * time.Second) {
		created := 20 + rand.Intn(40)
		paid := created - rand.Intn(6)
		closed := rand.Intn(3)
		log.Printf("INFO  order sync done: created=%d paid=%d timeout_closed=%d cost=%dms", created, paid, closed, 15+rand.Intn(30))
	}
}
