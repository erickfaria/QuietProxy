package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func address(key, port string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return "127.0.0.1:" + port
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	auth, err := readAuth()
	if err != nil {
		return err
	}
	cert, key := os.Getenv("ADMIN_TLS_CERT"), os.Getenv("ADMIN_TLS_KEY")
	if (cert == "") != (key == "") {
		return errors.New("configure ADMIN_TLS_CERT and ADMIN_TLS_KEY together")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var g gate
	admin, err := net.Listen("tcp", address("ADMIN_ADDR", "9090"))
	if err != nil {
		return err
	}
	defer admin.Close()
	server := &http.Server{Handler: panel(&g, auth), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	routes := []route{
		{address("CHAT_ADDR", "5222"), "g.whatsapp.net:5222", true},
		{address("MEDIA_ADDR", "7777"), "whatsapp.net:443", false},
	}
	failures := make(chan error, 3)
	defer g.set(false)
	for _, r := range routes {
		l, err := net.Listen("tcp", r.address)
		if err != nil {
			return err
		}
		defer l.Close()
		go func() { failures <- g.serve(l, r) }()
	}
	go func() {
		if cert != "" {
			failures <- server.ServeTLS(admin, cert, key)
			return
		}
		failures <- server.Serve(admin)
	}()
	var cause error
	select {
	case <-ctx.Done():
	case cause = <-failures:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return errors.Join(cause, server.Shutdown(shutdown))
}
