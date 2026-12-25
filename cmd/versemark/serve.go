package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/betulaydurmuss/versemark/internal/demo"
	"github.com/betulaydurmuss/versemark/internal/logging"
	"github.com/betulaydurmuss/versemark/internal/project"
	"github.com/betulaydurmuss/versemark/internal/server"
)

func init() {
	register(command{"serve", "read the history in the browser", serveCmd})
}

func serveCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("serve", stderr)
	addr := fs.String("addr", "127.0.0.1:8774", "panel listen address")
	listenAny := fs.Bool("listen-any", false, "permit a panel address other than loopback")
	token := fs.String("token", os.Getenv("VERSEMARK_TOKEN"), "API token (default $VERSEMARK_TOKEN)")
	demoMode := fs.Bool("demo", false, "open a made-up repository, which is removed at the end")
	watch := fs.Duration("watch", time.Second, "how often to look for new commits and tags (0 turns it off)")
	logFormat := fs.String("log-format", "text", "log format: text or json")
	logLevel := fs.String("log-level", "info", "log level")
	if err := fs.read(args); err != nil {
		return err
	}
	if err := checkListen(*addr, *listenAny); err != nil {
		return err
	}
	if *listenAny && *token == "" {
		return errors.New("-listen-any needs -token (or $VERSEMARK_TOKEN): a history shows who works on what")
	}
	if *watch != 0 && *watch < 100*time.Millisecond {
		return errors.New("-watch: use at least 100ms, or 0 for never")
	}
	log, err := logging.New(stderr, *logFormat, *logLevel)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dir, mode := fs.dir(), "repository"
	if *demoMode {
		mode = "demo"
		if dir, err = os.MkdirTemp("", "versemark-demo-"); err != nil {
			return err
		}
		defer func(temp string) { _ = os.RemoveAll(temp) }(dir)
		dir = filepath.Join(dir, "kettle")
		if err := demo.Write(dir); err != nil {
			return err
		}
	}
	live, err := project.Watch(dir, *fs.limit)
	if err != nil {
		return err
	}
	if *watch > 0 {
		go refresh(ctx, live, *watch)
	}

	srv := &http.Server{
		Handler: server.New(server.Options{
			Live: live, Log: log, Token: *token,
			Meta: server.Meta{Version: version, Started: time.Now().UTC(), Mode: mode},
		}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	link := panelURL(ln.Addr().String(), *token)
	log.Info("panel", "url", link, "mode", mode)
	fmt.Fprintf(stdout, "panel: %s\n", link)
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err = <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

func refresh(ctx context.Context, live *project.Live, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			live.Refresh()
		}
	}
}

// checkListen refuses an address outside loopback unless allowed.
func checkListen(addr string, anyAddr bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen address %q: %w", addr, err)
	}
	if anyAddr || strings.EqualFold(host, "localhost") {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("refusing to listen on %q: use a loopback address or pass -listen-any", addr)
}

func panelURL(addr, token string) string {
	u := url.URL{Scheme: "http", Host: addr, Path: "/"}
	if token != "" {
		u.RawQuery = url.Values{"token": {token}}.Encode()
	}
	return u.String()
}
