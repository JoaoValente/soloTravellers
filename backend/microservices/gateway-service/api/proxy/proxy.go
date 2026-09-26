// Package proxy forwards gateway requests to the internal services.
package proxy

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// New returns a handler that reverse-proxies requests to target. If stripPrefix
// is not empty it is removed from the request path first.
//
// The internal services trust X-User-ID, so the proxy never forwards the
// client's Authorization header: auth middleware must already have replaced
// (or removed) X-User-ID before this handler runs.
func New(target, stripPrefix string) (gin.HandlerFunc, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	rp := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(targetURL)
			r.Out.URL.Path = strings.TrimPrefix(r.In.URL.Path, stripPrefix)
			r.Out.URL.RawPath = ""
			r.Out.Host = targetURL.Host
			r.Out.Header.Del("Authorization")
		},
		// The gateway owns CORS. Upstream CORS headers would be duplicated and
		// browsers reject a response carrying two Access-Control-Allow-Origin values.
		ModifyResponse: func(resp *http.Response) error {
			for name := range resp.Header {
				if strings.HasPrefix(http.CanonicalHeaderKey(name), "Access-Control-") {
					resp.Header.Del(name)
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("proxy error for %s %s: %v", r.Method, r.URL.Path, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":"service unavailable"}`))
		},
	}

	return func(c *gin.Context) {
		rp.ServeHTTP(c.Writer, c.Request)
	}, nil
}
