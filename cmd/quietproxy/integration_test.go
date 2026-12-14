package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Exercise the actual HTTP form, redirect and TCP listeners together.
// All peers are loopback sockets. No client accounts or external hosts.
func TestPanelPauseAndReconnect(t *testing.T) {
	t.Run("authenticated", func(t *testing.T) { exercisePanel(t, credentials("operator", "test")) })
	t.Run("open", func(t *testing.T) { exercisePanel(t, adminAuth{disabled: true}) })
}

func exercisePanel(t *testing.T, auth adminAuth) {
	var g gate
	defer g.set(false)
	server := httptest.NewServer(panel(&g, auth))
	defer server.Close()
	client := server.Client()
	client.Timeout = 4 * time.Second
	endpoint := server.URL + "/?lang=pt&theme=dark"
	request := func(method string, form url.Values) string {
		t.Helper()
		req, err := http.NewRequest(method, endpoint, strings.NewReader(form.Encode()))
		if err != nil {
			t.Fatal(err)
		}
		if !auth.disabled {
			req.SetBasicAuth("operator", "test")
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", server.URL)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != 200 || res.Request.URL.String() != endpoint {
			t.Fatalf("unexpected panel response %v %v", res.Status, err)
		}
		return string(body)
	}
	page := request("GET", nil)
	re := regexp.MustCompile(`name="csrf" value="([^"]+)"`)
	submit := func(state, label string) {
		t.Helper()
		match := re.FindStringSubmatch(page)
		if match == nil {
			t.Fatal("missing form token")
		}
		page = request("POST", url.Values{"state": {state}, "csrf": {match[1]}})
		if !strings.Contains(page, "<output>"+label+"</output>") {
			t.Fatal("unexpected panel state")
		}
	}
	upstream := listener(t)
	proxy := listener(t)
	go g.serve(proxy, route{target: upstream.Addr().String()})
	dial := func() net.Conn {
		t.Helper()
		c, err := net.DialTimeout("tcp4", proxy.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	expectClosed(t, dial())
	for range 3 {
		submit("on", "Conexões permitidas")
		var ends []net.Conn
		for range 4 {
			c := dial()
			upstream.SetDeadline(time.Now().Add(2 * time.Second))
			peer, err := upstream.Accept()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { peer.Close() })
			transfer(t, c, peer, "")
			transfer(t, peer, c, "")
			ends = append(ends, c, peer)
		}
		submit("off", "Conexões pausadas")
		for _, c := range ends {
			expectClosed(t, c)
		}
		expectClosed(t, dial())
	}
}
