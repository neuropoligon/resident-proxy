package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"os"
	"strings"
	"time"
)

func main() {
	url := flag.String("url", "", "HTTPS URL")
	path := flag.String("out", "NUL", "output file")
	flag.Parse()

	start := time.Now()
	var peer string
	var tlsSeconds float64
	req, err := http.NewRequest(http.MethodGet, *url, nil)
	if err != nil || req.URL.Scheme != "https" || req.URL.Host == "" {
		os.Exit(2)
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			peer, _, _ = net.SplitHostPort(info.Conn.RemoteAddr().String())
			tlsSeconds = time.Since(start).Seconds()
		},
	}))
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	client := http.Client{Transport: transport, Timeout: 35 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("000|%s|%.3f|%s\n", peer, tlsSeconds, strings.ReplaceAll(err.Error(), "|", " "))
		os.Exit(1)
	}
	defer resp.Body.Close()
	if *path == "NUL" {
		_, err = io.Copy(io.Discard, io.LimitReader(resp.Body, 8192))
	} else {
		var body []byte
		body, err = io.ReadAll(io.LimitReader(resp.Body, 8192))
		if err == nil {
			err = os.WriteFile(*path, body, 0600)
		}
	}
	if err != nil {
		fmt.Printf("000|%s|%.3f|response body failed\n", peer, tlsSeconds)
		os.Exit(1)
	}
	fmt.Printf("%d|%s|%.3f|\n", resp.StatusCode, peer, tlsSeconds)
}
