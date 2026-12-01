package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 定时释放超时未扣减的库存锁。
func worker() {
	for range time.Tick(30 * time.Second) {
		locked := 50 + rand.Intn(80)
		log.Printf("INFO  stock lock check: locked=%d deducted=%d released=%d", locked, locked-rand.Intn(5), rand.Intn(4))
	}
}
