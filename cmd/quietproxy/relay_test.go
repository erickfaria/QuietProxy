package main

import (
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func listener(t *testing.T) *net.TCPListener {
	t.Helper()
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

func expectClosed(t *testing.T, c net.Conn) {
	t.Helper()
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, err := c.Read(make([]byte, 1))
	if e, ok := err.(net.Error); ok && e.Timeout() {
		t.Fatal("connection still open")
	}
	if n != 0 || err == nil {
		t.Fatalf("unexpected read: %d %v", n, err)
	}
}

func transfer(t *testing.T, from, to net.Conn, prefix string) {
	t.Helper()
	const data = "\x00test\xff"
	from.SetWriteDeadline(time.Now().Add(2 * time.Second))
	to.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(from, data); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, len(prefix+data))
	if _, err := io.ReadFull(to, b); err != nil || string(b) != prefix+data {
		t.Fatalf("received %q: %v", b, err)
	}
}

func TestForwardAndCut(t *testing.T) {
	var g gate
	defer g.set(false)
	chat, media, up := listener(t), listener(t), listener(t)
	for _, l := range []*net.TCPListener{chat, media} {
		go g.serve(l, route{target: up.Addr().String(), proxyHeader: l == chat})
	}
	dial := func(l net.Listener) net.Conn {
		c, err := net.DialTimeout("tcp4", l.Addr().String(), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	expectClosed(t, dial(chat))
	for range 2 {
		g.set(true)
		var ends []net.Conn
		for _, l := range []*net.TCPListener{chat, media} {
			c := dial(l)
			up.SetDeadline(time.Now().Add(2 * time.Second))
			p, err := up.Accept()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { p.Close() })
			header := ""
			if l == chat {
				header = fmt.Sprintf("PROXY TCP4 127.0.0.1 127.0.0.1 %d %d\r\n", c.LocalAddr().(*net.TCPAddr).Port, l.Addr().(*net.TCPAddr).Port)
			}
			transfer(t, c, p, header)
			transfer(t, p, c, "")
			ends = append(ends, c, p)
		}
		g.set(false)
		for _, c := range ends {
			expectClosed(t, c)
		}
		expectClosed(t, dial(media))
	}
}

func TestIPv6Client(t *testing.T) {
	l, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback unavailable: %v", err)
	}
	defer l.Close()
	up := listener(t)
	var g gate
	g.set(true)
	defer g.set(false)
	go g.serve(l, route{target: up.Addr().String(), proxyHeader: true})
	c, err := net.DialTimeout("tcp6", l.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	up.SetDeadline(time.Now().Add(2 * time.Second))
	p, err := up.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	prefix := fmt.Sprintf("PROXY TCP6 ::1 ::1 %d %d\r\n", c.LocalAddr().(*net.TCPAddr).Port, l.Addr().(*net.TCPAddr).Port)
	transfer(t, c, p, prefix)
	g.set(false)
	expectClosed(t, c)
}
