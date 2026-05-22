package httpx

import (
	"net"
	"net/http"
	"strings"
)

type ClientIPResolver struct {
	trusted []*net.IPNet
}

func NewClientIPResolver(cidrs []string) (*ClientIPResolver, error) {
	resolver := &ClientIPResolver{}
	for _, cidr := range cidrs {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			return nil, err
		}
		resolver.trusted = append(resolver.trusted, ipNet)
	}
	return resolver, nil
}

func (r *ClientIPResolver) Resolve(req *http.Request) (string, string) {
	remoteIP, remotePort := splitRemoteAddr(req.RemoteAddr)
	if !r.isTrusted(remoteIP) {
		return remoteIP, remotePort
	}

	if xff := firstHeaderIP(req.Header.Get("X-Forwarded-For")); xff != "" {
		return xff, remotePort
	}
	if realIP := strings.TrimSpace(req.Header.Get("X-Real-IP")); net.ParseIP(realIP) != nil {
		return realIP, remotePort
	}
	return remoteIP, remotePort
}

func (r *ClientIPResolver) isTrusted(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	for _, network := range r.trusted {
		if network.Contains(parsed) {
			return true
		}
	}
	return false
}

func splitRemoteAddr(remoteAddr string) (string, string) {
	host, port, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr, ""
	}
	return host, port
}

func firstHeaderIP(value string) string {
	for _, part := range strings.Split(value, ",") {
		ip := strings.TrimSpace(part)
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	return ""
}
