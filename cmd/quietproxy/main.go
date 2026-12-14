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
	if _, err := frameOrigin(); err != nil {
		return err
	}
	auth, err := readAuth()
	if err != nil {
		return err
	}
	cert, key := os.Getenv("ADMIN_TLS_CERT"), os.Getenv("ADMIN_TLS_KEY")
	if (cert == "") != (key == "") {
		return errors.New("configure ADMIN_TLS_CERT and ADMIN_TLS_KEY together")
	}
	adminAddr := address("ADMIN_ADDR", "9090")
	s := &service{auth: auth, dir: os.Getenv("DATA_DIR"), profiles: map[string]*profile{}, admin: adminAddr, chat: address("CHAT_ADDR", "5222"), media: address("MEDIA_ADDR", "7777"), extra: os.Getenv("EXTRA_PROFILES"), failures: make(chan error, 65)}
	if s.dir == "" {
		s.dir = "data"
	}
	pairs, err := s.startupPairs()
	if err != nil {
		return err
	}
	for _, b := range pairs {
		s.ids = append(s.ids, b.id)
	}
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	if len(os.Args) > 1 {
		switch {
		case os.Args[1] == "account":
			return manage(s.dir, auth, s.ids, os.Args[2:], os.Stdin)
		case os.Args[1] == "export" && (len(os.Args) == 2 || len(os.Args) == 3 && os.Args[2] == "--include-accounts"):
			return export(s.dir, len(os.Args) == 3, os.Stdout)
		case os.Args[1] == "restore" && len(os.Args) == 2:
			return restore(s.dir, os.Stdin)
		default:
			return errors.New("expected account, export [--include-accounts] or restore")
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	admin, err := net.Listen("tcp", adminAddr)
	if err != nil {
		return err
	}
	defer admin.Close()
	listeners, err := s.bind(pairs)
	if err != nil {
		return err
	}
	defer s.stop()
	server := &http.Server{Handler: s.handler(), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	failures := s.failures
	s.tick()
	for _, b := range listeners {
		defer b.Close()
	}
	s.start(listeners)
	go func() {
		if cert != "" {
			failures <- server.ServeTLS(admin, cert, key)
			return
		}
		failures <- server.Serve(admin)
	}()
	var cause error
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
running:
	for {
		select {
		case <-ctx.Done():
			break running
		case cause = <-failures:
			break running
		case <-ticker.C:
			s.tick()
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return errors.Join(cause, server.Shutdown(shutdown))
}
