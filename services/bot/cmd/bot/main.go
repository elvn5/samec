package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"samec/bot/internal/apiclient"
	"samec/bot/internal/bot"
	"samec/bot/internal/telegram"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe /healthz and exit")
	flag.Parse()
	addr := getenv("HTTP_ADDR", ":8081")
	if *healthcheck {
		os.Exit(probe(addr))
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serviceToken := os.Getenv("SERVICE_TOKEN")
	api := apiclient.New(getenv("API_URL", "http://localhost:8080"), serviceToken)

	var tg *telegram.Client
	if token := os.Getenv("TELEGRAM_BOT_TOKEN"); token != "" {
		tg = telegram.NewClient(token)
		b := bot.New(tg, api, os.Getenv("PUBLIC_URL"), log)
		go b.Poll(ctx, tg)
	} else {
		log.Warn("TELEGRAM_BOT_TOKEN is empty: polling disabled, /notify will return 503")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"status":"ok"}`)) //nolint:errcheck
	})
	mux.HandleFunc("POST /notify", func(w http.ResponseWriter, r *http.Request) {
		if serviceToken == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Service-Token")), []byte(serviceToken)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if tg == nil {
			http.Error(w, "bot disabled", http.StatusServiceUnavailable)
			return
		}
		var req struct {
			ChatID int64  `json:"chatId"`
			Text   string `json:"text"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil || req.ChatID == 0 || req.Text == "" {
			http.Error(w, "chatId and text are required", http.StatusBadRequest)
			return
		}
		if err := tg.SendMessage(r.Context(), req.ChatID, req.Text); err != nil {
			log.Error("notify", "chat", req.ChatID, "err", err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx) //nolint:errcheck
	}()

	log.Info("bot http listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("http server", "err", err)
		os.Exit(1)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func probe(addr string) int {
	if addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/healthz", nil)
	if err != nil {
		return 1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
