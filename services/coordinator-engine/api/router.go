package api

import (
	"coordinator/service"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/crawl", service.CrawlHandler)
	mux.HandleFunc("/search", service.SearchHandler)
	mux.Handle("/metrics", promhttp.Handler())
	return mux
}
