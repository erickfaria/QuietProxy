package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBindings(t *testing.T) {
	for _, extra := range []string{"main:5223:7778", "a:5222:7778", "a:5223:9090", "a:5223:7778,b:7778:7779", "../x:1:2", "x:12:12", "a:0:2", "a:2:3,a:4:5"} {
		if _, err := bindings(":9090", ":5222", ":7777", extra); err == nil {
			t.Fatal(extra)
		}
	}
	pairs, err := bindings(":9090", ":5222", ":7777", "a:5223:7778,b:5224:7779")
	if err != nil || len(pairs) != 3 || pairs[2].media != ":7779" {
		t.Fatal(pairs, err)
	}
}
func TestIndependentPairs(t *testing.T) {
	s := service{profiles: map[string]*profile{}}
	pairs := []pair{{"main", "127.0.0.1:0", "127.0.0.1:0"}, {"work", "127.0.0.1:0", "127.0.0.1:0"}}
	listeners, err := s.bind(pairs)
	if err != nil {
		t.Fatal(err)
	}
	defer s.stop()
	upstream := listener(t)
	var clients, peers []net.Conn
	for _, b := range listeners {
		defer b.Close()
		b.route.target = upstream.Addr().String()
		b.route.proxyHeader = false
		b.gate.set(true)
		go b.gate.serve(b.Listener, b.route)
		c, err := net.DialTimeout("tcp", b.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		upstream.SetDeadline(time.Now().Add(2 * time.Second))
		p, err := upstream.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		transfer(t, c, p, "")
		clients = append(clients, c)
		peers = append(peers, p)
	}
	for _, p := range s.profiles {
		_, st := p.snapshot()
		if st.Connections != 2 {
			t.Fatal(st)
		}
	}
	s.profiles["main"].tick()
	_, st := s.profiles["main"].snapshot()
	if st.Connections != 0 {
		t.Fatal(st)
	}
	for i := range 2 {
		expectClosed(t, clients[i])
		expectClosed(t, peers[i])
		transfer(t, clients[i+2], peers[i+2], "")
	}
}

func TestLocalAccounts(t *testing.T) {
	s := service{dir: t.TempDir(), ids: []string{"main", "work"}, auth: credentials("admin", "test")}
	pass := "this-is-a-test-password"
	if err := manage(s.dir, s.auth, s.ids, []string{"set", "alex", "work"}, strings.NewReader(pass)); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/", nil)
	req.SetBasicAuth("alex", pass)
	ids, code := s.access(req)
	if code != 0 || len(ids) != 1 || ids[0] != "work" {
		t.Fatal(ids, code)
	}
	if err := manage(s.dir, s.auth, s.ids, []string{"delete", "alex"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, code := s.access(req); code != 401 {
		t.Fatal("revoked login")
	}
}
