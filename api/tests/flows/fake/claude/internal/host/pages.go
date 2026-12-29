package host

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	pageAddress       = "127.0.0.1:0"
	pageContentType   = "text/html; charset=utf-8"
	pageHeaderTimeout = 10 * time.Second
)

type servedPage struct {
	server *http.Server
	ended  chan error
}

type Pages struct {
	served []servedPage
}

func (p *Pages) Serve(
	ctx context.Context,
	html string,
) (
	url string,
	err error,
) {
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", pageAddress)
	if err != nil {
		return "", fmt.Errorf("serve page: %w", err)
	}
	server := &http.Server{Handler: showing(html), ReadHeaderTimeout: pageHeaderTimeout}
	page := servedPage{server: server, ended: make(chan error, 1)}
	p.served = append(p.served, page)
	go func() { page.ended <- server.Serve(listener) }()
	return "http://" + listener.Addr().String() + "/", nil
}

func (p *Pages) Close() error {
	failed := make([]error, 0, len(p.served))
	for _, page := range p.served {
		failed = append(failed, page.close())
	}
	p.served = nil
	return errors.Join(failed...)
}

func (p servedPage) close() error {
	failed := p.server.Close()
	if ended := <-p.ended; !errors.Is(ended, http.ErrServerClosed) {
		return errors.Join(failed, ended)
	}
	return failed
}

func showing(
	html string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", pageContentType)
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(html))
	}
}
