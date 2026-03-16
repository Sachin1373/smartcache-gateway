package gateway

import (
	"fmt"
	"net/http"

	"github.com/Sachin1373/smartcache-gateway/internal/cache"
	"github.com/Sachin1373/smartcache-gateway/internal/proxy"
)

type Gateway struct {
	Cache *cache.Cache
	Proxy *proxy.Proxy
}

func NewGateway(c *cache.Cache, p *proxy.Proxy) *Gateway {
	return &Gateway{
		Cache: c,
		Proxy: p,
	}
}

func (g *Gateway) Handle(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Inside gateway :")
	key := GenerateCacheKey(r)

	// Try cache
	val, err := g.Cache.Get(key)

	if err == nil {

		fmt.Println("CACHE HIT")

		w.Write([]byte(val))
		return
	}

	fmt.Println("CACHE MISS")

	rec := NewRecorder(w)

	g.Proxy.Forward(rec, r)

	body := rec.Body.String()

	g.Cache.Set(key, body)
}
