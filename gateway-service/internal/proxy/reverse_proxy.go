package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func NewReverseProxy(target string, trimPrefix string) (*httputil.ReverseProxy, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			originalPath := pr.In.URL.Path
			rewrittenPath := strings.TrimPrefix(originalPath, trimPrefix)
			if rewrittenPath == "" {
				rewrittenPath = "/"
			}

			pr.Out.URL.Scheme = targetURL.Scheme
			pr.Out.URL.Host = targetURL.Host
			pr.Out.URL.Path = joinURLPath(targetURL.Path, rewrittenPath)
			pr.Out.URL.RawPath = pr.Out.URL.Path
			pr.Out.URL.RawQuery = pr.In.URL.RawQuery

			// Сохраняем host upstream-сервиса
			pr.Out.Host = targetURL.Host

			pr.SetXForwarded()

			if requestID := pr.In.Header.Get("X-Request-ID"); requestID != "" {
				pr.Out.Header.Set("X-Request-ID", requestID)
			}

			if host := pr.In.Host; host != "" {
				pr.Out.Header.Set("X-Forwarded-Host", host)
			}
		},
		ErrorHandler: func(rw http.ResponseWriter, req *http.Request, err error) {
			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(http.StatusBadGateway)
			_, _ = rw.Write([]byte(`{"error":"upstream unavailable"}`))
		},
	}

	return rp, nil
}

func joinURLPath(basePath, requestPath string) string {
	switch {
	case basePath == "" && requestPath == "":
		return "/"
	case basePath == "":
		if strings.HasPrefix(requestPath, "/") {
			return requestPath
		}
		return "/" + requestPath
	case requestPath == "":
		return basePath
	default:
		return strings.TrimRight(basePath, "/") + "/" + strings.TrimLeft(requestPath, "/")
	}
}
