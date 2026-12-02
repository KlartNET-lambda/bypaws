package main

import (
	"bytes"
	"io"
	"net/http"
	"strings"
)

var (
	headTag = []byte("<head>")
	injectedHead = []byte(`<head><script>navigator.serviceWorker.register("/sw.js")</script>`)
)

// 서비스 워커 스크립트 주입
func htmlRewriter(res *http.Response) error {
	if !strings.Contains(res.Header.Get("Content-Type"), "text/html") {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	res.Body.Close()
	if err != nil {
		return err
	}

	out := bytes.Replace(body, headTag, injectedHead, 1)

	res.Header.Del("Content-Security-Policy")
	res.Header.Del("Content-Length")
	res.ContentLength = -1
	res.Body = io.NopCloser(bytes.NewReader(out))

	return nil
}