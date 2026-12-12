package waf

import (
	"encoding/base64"
	"fmt"
	"net/netip"
	"regexp"
	"strings"

	"coraza-lab/internal/model"
)

var (
	httpToken = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")
	protocol  = regexp.MustCompile(`^HTTP/[0-9]+(\.[0-9]+)?$`)
)

type PreparedRequest struct {
	request model.Request
	body    []byte
}

func PrepareRequest(r model.Request) (PreparedRequest, error) {
	var input PreparedRequest
	if !httpToken.MatchString(r.Method) {
		return input, fmt.Errorf("request.method must be a valid HTTP token")
	}
	if strings.TrimSpace(r.URI) == "" || strings.ContainsAny(r.URI, "\r\n") {
		return input, fmt.Errorf("request.uri must be a non-empty request target on one line")
	}
	if !protocol.MatchString(r.Protocol) {
		return input, fmt.Errorf("request.protocol must be an HTTP version such as HTTP/1.1")
	}
	if _, err := netip.ParseAddr(r.ClientIP); err != nil {
		return input, fmt.Errorf("request.clientIp must be an IPv4 or IPv6 address")
	}
	if _, err := netip.ParseAddr(r.ServerIP); err != nil {
		return input, fmt.Errorf("request.serverIp must be an IPv4 or IPv6 address")
	}
	if r.ClientPort < 0 || r.ClientPort > 65535 || r.ServerPort < 0 || r.ServerPort > 65535 {
		return input, fmt.Errorf("request ports must be between 0 and 65535")
	}
	for i, h := range r.Headers {
		if !httpToken.MatchString(h.Name) {
			return input, fmt.Errorf("request.headers[%d].name must be a valid HTTP token", i)
		}
		if strings.ContainsAny(h.Value, "\r\n") {
			return input, fmt.Errorf("request.headers[%d].value must be on one line", i)
		}
	}

	input.request = r
	switch r.Body.Encoding {
	case "", "none":
	case "text", "json", "urlencoded":
		input.body = []byte(r.Body.Content)
	case "base64":
		var err error
		input.body, err = base64.StdEncoding.DecodeString(r.Body.Content)
		if err != nil {
			return PreparedRequest{}, fmt.Errorf("request.body.content: %w", err)
		}
	default:
		return PreparedRequest{}, fmt.Errorf("request.body.encoding must be none, text, json, urlencoded or base64")
	}
	return input, nil
}
