package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

const E621_ADDR = "https://e621.net/"
const CDN_ADDR = "https://static1.e621.net/"

var originURL, _ = url.Parse(E621_ADDR)
var staticURL, _ = url.Parse(CDN_ADDR)
var transport = &http.Transport{
	MaxIdleConns: 4,
	MaxIdleConnsPerHost: 2,
	IdleConnTimeout: 5 * time.Second,
}
var pool = &bytePool{}

func main() {
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		BufferPool: pool,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(originURL)
			pr.Out.Host = originURL.Host
			
			pr.Out.Header.Set("Origin", originURL.Scheme+"://"+originURL.Host)

			if strings.Contains(pr.In.Header.Get("Accept"), "text/html") {
				pr.Out.Header.Del("Accept-Encoding")
			}
		},
		ModifyResponse: htmlRewriter,
	}
	http.HandleFunc("/", func(writer http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/sw.js" {
			writer.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			writer.Header().Set("Cache-Control", "no-cache")
			io.WriteString(writer, serviceWorkerJS)

			return
		}

		proxy.ServeHTTP(writer, req)
	})

	cdnProxy := &httputil.ReverseProxy{
		Transport: transport,
		BufferPool: pool,
		FlushInterval: -1,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(staticURL)
			pr.Out.Host = staticURL.Host

			pr.Out.URL.Path = strings.TrimPrefix(pr.In.URL.Path, "/cdn")
		},
	}
	http.HandleFunc("/cdn/", func(writer http.ResponseWriter, req *http.Request) {
		cdnProxy.ServeHTTP(writer, req)
	})

	log.Printf("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}