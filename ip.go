package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var client = http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func request(method, endpoint, token, action, body string) ([]byte, error) {
	req, err := http.NewRequest(method, endpoint, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
	}
	if action != "" {
		req.Header.Set("SOAPAction", fmt.Sprintf("%q", action))
		req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("%s %s: %s", method, req.URL.Host, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 1<<20))
}

func valid(value string) bool {
	ip, err := netip.ParseAddr(value)
	if err != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	for _, prefix := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4"} {
		if netip.MustParsePrefix(prefix).Contains(ip) {
			return false
		}
	}
	return true
}

func routerIP(description string) (string, error) {
	base, err := url.Parse(description)
	if err != nil || base.Host == "" || base.User != nil || (base.Scheme != "http" && base.Scheme != "https") {
		return "", errors.New("invalid IGD_URL")
	}
	data, err := request("GET", description, "", "", "")
	if err != nil {
		return "", err
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "service" {
			continue
		}
		var service struct {
			Type    string `xml:"serviceType"`
			Control string `xml:"controlURL"`
		}
		if err := decoder.DecodeElement(&service, &start); err != nil {
			return "", err
		}
		switch service.Type {
		case "urn:schemas-upnp-org:service:WANIPConnection:1", "urn:schemas-upnp-org:service:WANIPConnection:2", "urn:schemas-upnp-org:service:WANPPPConnection:1":
		default:
			continue
		}
		target, err := base.Parse(service.Control)
		if err != nil || target.Hostname() != base.Hostname() || target.Scheme != base.Scheme || target.User != nil || service.Control == "" {
			continue
		}
		body := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:GetExternalIPAddress xmlns:u="` + service.Type + `"/></s:Body></s:Envelope>`
		reply, err := request("POST", target.String(), "", service.Type+"#GetExternalIPAddress", body)
		if err != nil {
			continue
		}
		var result struct {
			IP string `xml:"Body>GetExternalIPAddressResponse>NewExternalIPAddress"`
		}
		if xml.Unmarshal(reply, &result) == nil && valid(result.IP) {
			return result.IP, nil
		}
	}
	return "", errors.New("no public IPv4 from UPnP IGD")
}
