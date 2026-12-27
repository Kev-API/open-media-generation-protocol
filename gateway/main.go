// Command gateway runs one standalone HTTP or worker role.
package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"github.com/Kev-API/open-media-generation-protocol/core"
	"github.com/Kev-API/open-media-generation-protocol/providers/alibaba"
	"github.com/Kev-API/open-media-generation-protocol/providers/minimax"
	"github.com/Kev-API/open-media-generation-protocol/providers/openai"
	"github.com/Kev-API/open-media-generation-protocol/providers/transport"
	"github.com/Kev-API/open-media-generation-protocol/runtime"
	"image"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

type fixture struct{}

func (fixture) Describe() core.Profile {
	return core.Profile{ID: "demo-image", Upstream: "fixture", Family: "fixture", Revision: "1", Operation: "image.generate", MaxCount: 1, MIME: "image/png"}
}
func (fixture) Submit(context.Context, core.Job) (core.Result, error) {
	return core.Result{Files: []core.Handle{{Index: 0}}}, nil
}
func (fixture) Poll(context.Context, string) (core.Result, error) {
	return core.Result{}, core.ErrRejected
}
func (fixture) Fetch(context.Context, core.Handle) (io.ReadCloser, error) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 256, 256))); err != nil {
		return nil, err
	}
	return io.NopCloser(&b), nil
}

type route struct {
	Profile      core.Profile
	Base, KeyEnv string
	FileHosts    []string
}

func routes() (core.Registry, error) {
	r := core.Registry{}
	name := os.Getenv("OMGP_ROUTES")
	if name == "" {
		return r, r.Register(fixture{})
	}
	if os.Getenv("OMGP_LIVE") != "true" {
		return nil, errors.New("paid dispatch is disabled")
	}
	f, e := os.Open(name)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	var paths []route
	d := json.NewDecoder(io.LimitReader(f, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&paths) != nil || len(paths) == 0 || d.Decode(new(any)) != io.EOF {
		return nil, core.ErrRejected
	}
	for _, path := range paths {
		if !strings.HasPrefix(path.KeyEnv, "OMGP_PROVIDER_") {
			return nil, core.ErrRejected
		}
		c := transport.Client{Base: path.Base, Token: os.Getenv(path.KeyEnv), FileHosts: path.FileHosts}
		var p core.Provider
		switch path.Profile.Family {
		case "openai":
			p, e = openai.New(path.Profile, c)
		case "minimax":
			p, e = minimax.New(path.Profile, c)
		case "wan":
			p, e = alibaba.New(path.Profile, c)
		default:
			return nil, core.ErrRejected
		}
		if e != nil || r.Register(p) != nil {
			return nil, core.ErrRejected
		}
	}
	return r, nil
}
func serve(ctx context.Context) error {
	r, e := routes()
	if e != nil {
		return e
	}
	s, e := runtime.Open(ctx, os.Getenv("OMGP_DATABASE_URL"), os.Getenv("OMGP_STORAGE"), r)
	if e != nil {
		return errors.New("database or storage not ready")
	}
	defer s.DB.Close()
	switch os.Getenv("OMGP_ROLE") {
	case "worker":
		return s.Run(ctx)
	case "api":
	default:
		return errors.New("set OMGP_ROLE to api or worker")
	}
	token, project := os.Getenv("OMGP_TOKEN"), os.Getenv("OMGP_PROJECT")
	if len(token) < 16 || project == "" {
		return errors.New("set project and a strong project token")
	}
	s.Authorize = func(value string) string {
		if subtle.ConstantTimeCompare([]byte(value), []byte(token)) == 1 {
			return project
		}
		return ""
	}
	addr := os.Getenv("OMGP_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8090"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if s.DB.PingContext(ctx) != nil {
			w.WriteHeader(503)
		}
	})
	mux.Handle("/", s)
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, WriteTimeout: 130 * time.Second}
	stopped := make(chan struct{})
	go func() {
		<-ctx.Done()
		stop, cancel := context.WithTimeout(context.Background(), 125*time.Second)
		defer cancel()
		server.Shutdown(stop)
		close(stopped)
	}()
	log.Print("OMGP API starting")
	if e = server.ListenAndServe(); e != http.ErrServerClosed {
		return e
	}
	<-stopped
	return nil
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if e := serve(ctx); e != nil {
		log.Fatal(e)
	}
}
