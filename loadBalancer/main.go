package main

import (
	"flag"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"loadbalancer/balancer"
)

var port = flag.String("port", "8080", "load balancer port")
var backends = flag.String("backends", "", "comma seprated backend URLs")

func main() {
	flag.Parse()

	serverPool := &balancer.ServerPool{}

	for _, backendURL := range strings.Split(*backends, ",") {
		parsedURL, err := url.Parse(backendURL)
		if err != nil {
			log.Fatal(err)
		}

		proxy := httputil.NewSingleHostReverseProxy(parsedURL)

		serverPool.AddBackend(&balancer.Backend{
			URL:          parsedURL,
			ReverseProxy: proxy,
		})
	}

	serverPool.StartHealthCheck()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		backend := serverPool.GetNextPeer()
		if backend == nil {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		backend.ReverseProxy.ServeHTTP(w, r)
	})

	log.Println("Load balancer running on port", *port)
	log.Fatal(http.ListenAndServe(":"+*port, handler))

}
