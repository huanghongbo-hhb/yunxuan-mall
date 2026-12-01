// order-service: 订单服务：下单、订单状态流转
package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

// buildVersion 在构建时通过 -ldflags 注入，见 Makefile。
var buildVersion = "v1.8.0"

const (
	serviceName = "order-service"
	listenAddr  = ":8080"
)

func main() {
	log.SetFlags(0)
	log.SetOutput(new(logWriter))
	rand.Seed(time.Now().UnixNano())

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/v1/info", func(w http.ResponseWriter, r *http.Request) {
		host, _ := os.Hostname()
		json.NewEncoder(w).Encode(map[string]string{
			"service": serviceName,
			"version": version(),
			"pod":     host,
		})
	})

	loadConfig()
	go worker()

	log.Printf("INFO  %s %s started, listening on %s", serviceName, version(), listenAddr)
	if err := http.ListenAndServe(listenAddr, mux); err != nil {
		log.Fatalf("FATAL http server exited: %v", err)
	}
}

func version() string {
	if v := os.Getenv("APP_VERSION"); v != "" {
		return v
	}
	return buildVersion
}

type logWriter struct{}

func (logWriter) Write(b []byte) (int, error) {
	return os.Stdout.Write(append([]byte(time.Now().In(cst).Format("2006-01-02T15:04:05.000+08:00")+" "), b...))
}

var cst = time.FixedZone("CST", 8*3600)
