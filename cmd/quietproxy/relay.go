package main

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

type route struct {
	address, target string
	proxyHeader     bool
}

type gate struct {
	connected atomic.Int64
	mu        sync.Mutex
	ctx       context.Context
	cancel    context.CancelFunc
	sessions  sync.WaitGroup
	slots     chan struct{}
}

func (g *gate) enabled() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.ctx != nil
}

func (g *gate) set(on bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if on == (g.ctx != nil) {
		return
	}
	if on {
		g.slots = make(chan struct{}, 64)
		g.ctx, g.cancel = context.WithCancel(context.Background())
		return
	}
	// Block admission until every session of this generation has exited.
	g.cancel()
	g.sessions.Wait()
	g.ctx, g.cancel = nil, nil
}

func (g *gate) serve(l net.Listener, r route) error {
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		g.admit(c, r)
	}
}

func (g *gate) admit(c net.Conn, r route) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.ctx == nil || len(g.slots) == cap(g.slots) {
		c.Close()
		return
	}
	ctx := g.ctx
	g.slots <- struct{}{}
	g.sessions.Add(1)
	go func() {
		g.relay(ctx, c, r)
		<-g.slots
		g.sessions.Done()
	}()
}

func (g *gate) relay(ctx context.Context, c net.Conn, r route) {
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	d := net.Dialer{Timeout: 5 * time.Second}
	peer, err := d.DialContext(ctx, "tcp4", r.target)
	if err != nil {
		return
	}
	defer peer.Close()
	stopPeer := context.AfterFunc(ctx, func() { peer.Close() })
	defer stopPeer()
	if r.proxyHeader {
		src := c.RemoteAddr().(*net.TCPAddr)
		dst := c.LocalAddr().(*net.TCPAddr)
		if peer.SetWriteDeadline(time.Now().Add(5*time.Second)) != nil {
			return
		}
		family := "TCP4"
		if src.IP.To4() == nil {
			family = "TCP6"
		}
		if _, err = fmt.Fprintf(peer, "PROXY %s %s %s %d %d\r\n", family, src.IP, dst.IP, src.Port, dst.Port); err != nil {
			return
		}
		if peer.SetWriteDeadline(time.Time{}) != nil {
			return
		}
	}
	g.connected.Add(1)
	defer g.connected.Add(-1)
	done := make(chan struct{})
	go func() {
		copyStream(peer, c)
		c.Close()
		peer.Close()
		close(done)
	}()
	copyStream(c, peer)
	c.Close()
	peer.Close()
	<-done
}

// Activity in either direction refreshes both deadlines.
func copyStream(dst, src net.Conn) {
	buf := make([]byte, 8192)
	for {
		until := time.Now().Add(200 * time.Second)
		if src.SetDeadline(until) != nil || dst.SetDeadline(until) != nil {
			return
		}
		n, err := src.Read(buf)
		if n > 0 {
			if _, e := dst.Write(buf[:n]); e != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}
