package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

type Proxy struct {
	Proxy *httputil.ReverseProxy
}

func NewProxy(backend string) *Proxy {

	url, _ := url.Parse(backend)

	proxy := httputil.NewSingleHostReverseProxy(url)

	return &Proxy{
		Proxy: proxy,
	}
}

func (p *Proxy) Forward(w http.ResponseWriter, r *http.Request) {
	p.Proxy.ServeHTTP(w, r)
}
