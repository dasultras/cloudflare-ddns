package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter(t *testing.T) {
	for _, service := range []string{"WANIPConnection:1", "WANIPConnection:2", "WANPPPConnection:1"} {
		t.Run(service, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/device.xml" {
					fmt.Fprintf(w, "<root><device><deviceList><device><serviceList><service><serviceType>urn:schemas-upnp-org:service:%s</serviceType><controlURL>/control</controlURL></service></serviceList></device></deviceList></device></root>", service)
					return
				}
				if r.Method != "POST" || r.URL.Path != "/control" || r.Header.Get("SOAPAction") != `"urn:schemas-upnp-org:service:`+service+`#GetExternalIPAddress"` {
					t.Error("wrong SOAP request")
				}
				fmt.Fprint(w, "<Envelope><Body><GetExternalIPAddressResponse><NewExternalIPAddress>1.1.1.1</NewExternalIPAddress></GetExternalIPAddressResponse></Body></Envelope>")
			}))
			defer s.Close()
			if ip, err := routerIP(s.URL + "/device.xml"); err != nil || ip != "1.1.1.1" {
				t.Fatal(ip, err)
			}
		})
	}
}
func TestInvalidIP(t *testing.T) {
	for _, v := range []string{"", "127.0.0.1", "10.0.0.1", "100.65.0.1", "192.0.2.1", "2001:db8::1", "0.0.0.0", "255.255.255.255", "169.254.1.1", "bad"} {
		if valid(v) {
			t.Error(v)
		}
	}
}
func TestSync(t *testing.T) {
	for _, tc := range []struct {
		records string
		patches int
		fail    bool
	}{
		{`[{"id":"abc","content":"1.1.1.1","proxied":false}]`, 0, false},
		{`[{"id":"abc","content":"8.8.8.8","proxied":false}]`, 1, false},
		{`[{"id":"abc","content":"8.8.8.8","proxied":true}]`, 0, true},
		{`[]`, 0, true},
	} {
		patches := 0
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer test" {
				t.Error("token")
			}
			if r.Method == "GET" {
				if r.URL.Query().Get("name") != "vpn.example.com" || r.URL.Query().Get("type") != "A" {
					t.Error("query")
				}
				fmt.Fprintf(w, `{"success":true,"result":%s}`, tc.records)
				return
			}
			body, _ := io.ReadAll(r.Body)
			if r.Method != "PATCH" || r.URL.Path != "/abc" || string(body) != `{"content":"1.1.1.1"}` {
				t.Error("unexpected write")
			}
			patches++
			fmt.Fprint(w, `{"success":true}`)
		}))
		err := syncRecord(s.URL, "test", "vpn.example.com", "1.1.1.1")
		s.Close()
		if (err != nil) != tc.fail || patches != tc.patches {
			t.Fatal(tc, err, patches)
		}
	}
}

func TestFallback(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/router":
			fmt.Fprint(w, "<root/>")
		case "/bad":
			calls++
			fmt.Fprint(w, "192.168.1.1")
		case "/good":
			calls++
			fmt.Fprintln(w, "8.8.8.8")
		}
	}))
	defer server.Close()
	if _, err := detect(server.URL+"/router", nil); err == nil || calls != 0 {
		t.Fatal("router failure should stop")
	}
	ip, err := detect(server.URL+"/router", []string{server.URL + "/bad", server.URL + "/good"})
	if err != nil || ip != "8.8.8.8" || calls != 2 {
		t.Fatal(ip, err, calls)
	}
}

func TestSources(t *testing.T) {
	const router = "http://router/igd.xml"
	for _, tc := range []struct {
		mode, url, wantRouter string
		external, invalid     bool
	}{
		{"", router, router, false, false},
		{"", "", "", true, false},
		{"upnp-fallback", router, router, true, false},
		{"upnp", router, router, false, false},
		{"external", router, "", true, false},
		{"upnp", "", "", false, true},
		{"upnp-fallback", "", "", false, true},
		{"unknown", router, "", false, true},
	} {
		got, providers, err := sources(tc.mode, tc.url)
		if (err != nil) != tc.invalid || got != tc.wantRouter || (len(providers) > 0) != tc.external {
			t.Errorf("sources(%q, %q) = %q, %v, %v", tc.mode, tc.url, got, providers, err)
		}
	}
}
