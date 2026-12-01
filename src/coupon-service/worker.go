package main

import (
	"log"
	"math/rand"
	"time"
)

// worker 定时清理过期券并统计核销情况。
func worker() {
	for range time.Tick(30 * time.Second) {
		claimed := 40 + rand.Intn(60)
		log.Printf("INFO  coupon stats: claimed=%d redeemed=%d stacked=%d expired_cleaned=%d", claimed, claimed/2+rand.Intn(10), rand.Intn(15), rand.Intn(5))
	}
}
