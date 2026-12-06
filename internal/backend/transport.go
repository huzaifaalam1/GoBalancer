package backend

import (
	"net"
	"net/http"
	"time"
)

var proxyTransport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   3 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,

	MaxIdleConns:          100,
	MaxIdleConnsPerHost:   20,
	IdleConnTimeout:       90 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	TLSHandshakeTimeout:   5 * time.Second,
	ForceAttemptHTTP2:     true,
}
