package gateway

import (
	"crypto/sha1"
	"fmt"
	"net/http"
)

func GenerateCacheKey(r *http.Request) string {

	data := r.Method + ":" + r.URL.RequestURI()
	hash := sha1.Sum([]byte(data))

	return fmt.Sprintf("%x", hash)
}
