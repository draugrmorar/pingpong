package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"pingpong/internal/app"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func init() {
	// Счетчик запросов
	requestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"method"},
	)

	// Гистограмма времени ответа
	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "Duration of gRPC requests",
			Buckets: []float64{0.001, 0.01, 0.05, 0.1, 0.5, 1},
		},
		[]string{"method"},
	)
	prometheus.MustRegister(requestsTotal, requestDuration)
	requestsTotal.With(prometheus.Labels{"method": "ping"}).Inc()
	requestDuration.With(prometheus.Labels{"method": "ping"}).Observe(0.0)
	log := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
	)
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		err := http.ListenAndServe(":9091", nil)
		if err != nil {
			log.Info("Ошибка сервера метрик: %v", err)
		}
	}()

	log.Info("✅ Метрики инициализированы на порту 9091")
}

func main() {
	port := flag.Int("port", 8080, "Порт для сервера")
	flag.Parse()
	log := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
	)
	application := app.New(log, *port)
	log.Info("Starting application on port:", port)
	go application.MustRun()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	sign := <-stop
	log.Info("Application will stopped. Got signal:", sign)
	application.Stop()
}
