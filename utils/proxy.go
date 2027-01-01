package utils

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func ProxyToService(targetBaseUrl string, pathPrefix string) http.HandlerFunc {

	target, err := url.Parse(targetBaseUrl)

	if err != nil {
		fmt.Println("Error parsing target URL:", err)
		return nil
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Director = nil
	proxy.Rewrite = func(r *httputil.ProxyRequest) {

		originalPath := r.In.URL.Path

		strippedPath := strings.TrimPrefix(originalPath, pathPrefix)

		r.SetURL(target)

		r.Out.URL.Path = target.Path + strippedPath

		r.Out.Host = target.Host

		if userId, ok := r.In.Context().Value("userID").(string); ok {
			r.Out.Header.Set("X-User-ID", userId)
		}

	}

	return proxy.ServeHTTP
}
