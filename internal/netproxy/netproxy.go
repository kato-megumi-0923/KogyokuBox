package netproxy

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

// HTTPClient returns an HTTP client that prefers the environment proxy and
// falls back to the Windows system proxy (Clash / v2rayN and friends only set
// that one).
func HTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: windowsProxyForRequest,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ResponseHeaderTimeout: 15 * time.Second,
		},
		Timeout: timeout,
	}
}

func windowsProxyForRequest(req *http.Request) (*url.URL, error) {
	if u, err := http.ProxyFromEnvironment(req); err != nil || u != nil {
		return u, err
	}
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return nil, nil
	}
	defer key.Close()

	enabled, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return nil, nil
	}
	server, _, err := key.GetStringValue("ProxyServer")
	if err != nil {
		return nil, nil
	}
	server = strings.TrimSpace(server)
	if server == "" {
		return nil, nil
	}
	if override, _, err := key.GetStringValue("ProxyOverride"); err == nil && shouldBypassProxy(req.URL.Hostname(), override) {
		return nil, nil
	}

	rawURL := pickProxyServer(server, req.URL.Scheme)
	if rawURL == "" {
		return nil, nil
	}
	return url.Parse(rawURL)
}

func shouldBypassProxy(host, override string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" || strings.TrimSpace(override) == "" {
		return false
	}
	for _, entry := range strings.Split(override, ";") {
		p := strings.ToLower(strings.TrimSpace(entry))
		if p == "" {
			continue
		}
		if p == "<local>" && !strings.Contains(host, ".") {
			return true
		}
		if p == host {
			return true
		}
		if strings.HasPrefix(p, "*.") && strings.HasSuffix(host, p[1:]) {
			return true
		}
	}
	return false
}

func pickProxyServer(server, reqScheme string) string {
	ensureScheme := func(addr, defaultScheme string) string {
		addr = strings.TrimSpace(addr)
		if addr == "" {
			return ""
		}
		if strings.Contains(addr, "://") {
			return addr
		}
		return defaultScheme + "://" + addr
	}
	if !strings.Contains(server, "=") {
		return ensureScheme(server, "http")
	}
	byProto := make(map[string]string)
	for _, part := range strings.Split(server, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 {
			byProto[strings.ToLower(strings.TrimSpace(kv[0]))] = strings.TrimSpace(kv[1])
		}
	}
	if strings.EqualFold(reqScheme, "https") {
		if v := byProto["https"]; v != "" {
			return ensureScheme(v, "http")
		}
	}
	if v := byProto["http"]; v != "" {
		return ensureScheme(v, "http")
	}
	if v := byProto["socks"]; v != "" {
		return ensureScheme(v, "socks5")
	}
	return ""
}
