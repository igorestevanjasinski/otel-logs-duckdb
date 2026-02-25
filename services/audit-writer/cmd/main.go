package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"audit-writer/internal/audit"
	"audit-writer/internal/buffer"
	"audit-writer/internal/config"
	"audit-writer/internal/consumer"
	"audit-writer/internal/flusher"
	"audit-writer/internal/metrics"
	"audit-writer/internal/storage"
)

func main() {
	// Zap: JSON no stdout, nível Info; em dev pode usar zap.NewDevelopment()
	enc := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	core := zapcore.NewCore(enc, zapcore.AddSync(os.Stdout), zapcore.InfoLevel)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	defer logger.Sync()

	cfg := config.Load()
	logger.Info("starting audit-writer",
		zap.Strings("kafka_brokers", cfg.KafkaBrokers),
		zap.String("kafka_topic", cfg.KafkaTopic),
		zap.String("storage", cfg.StorageKind),
		zap.String("s3_bucket", cfg.S3Bucket),
		zap.Int("flush_size_bytes", cfg.FlushSizeBytes),
		zap.Duration("flush_interval", cfg.FlushInterval),
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var store storage.Storage
	var err error
	if cfg.StorageKind == "local" {
		store, err = storage.NewLocal(cfg.LocalBasePath)
		if err != nil {
			logger.Fatal("storage init (local)", zap.Error(err))
		}
		logger.Info("storage ready", zap.String("path", cfg.LocalBasePath))
	} else {
		store, err = storage.NewS3(ctx, storage.S3Config{
			Endpoint:  cfg.S3Endpoint,
			Region:    cfg.S3Region,
			Bucket:    cfg.S3Bucket,
			AccessKey: cfg.S3AccessKey,
			SecretKey: cfg.S3SecretKey,
			PathStyle: cfg.S3PathStyle,
		})
		if err != nil {
			logger.Fatal("storage init (s3)", zap.Error(err), zap.String("endpoint", cfg.S3Endpoint))
		}
		logger.Info("storage ready", zap.String("bucket", cfg.S3Bucket), zap.String("endpoint", cfg.S3Endpoint))
	}

	met := metrics.New()
	fl := flusher.New(store)
	buf := buffer.New(cfg.FlushSizeBytes, cfg.FlushInterval, func(ctx context.Context, events []*audit.Event) error {
		met.FlushCount.Add(1)
		if err := fl.Flush(ctx, events); err != nil {
			met.ErrorCount.Add(1)
			logger.Error("flush failed", zap.Error(err), zap.Int("events", len(events)))
			return err
		}
		met.EventsWritten.Add(int64(len(events)))
		logger.Info("flush ok", zap.Int("events", len(events)))
		return nil
	})
	buf.Start()
	defer func() { _ = buf.Stop(ctx) }()

	handler := func(ctx context.Context, events []*audit.Event) error {
		met.EventsConsumed.Add(int64(len(events)))
		return buf.Add(ctx, events...)
	}
	c, err := consumer.New(cfg.KafkaBrokers, cfg.KafkaGroupID, []string{cfg.KafkaTopic}, handler, logger)
	if err != nil {
		logger.Fatal("consumer init", zap.Error(err))
	}
	defer c.Close()
	c.Run()
	logger.Info("kafka consumer started", zap.String("group", cfg.KafkaGroupID), zap.String("topic", cfg.KafkaTopic))

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/ready", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/metrics", met.Handler())
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server", zap.Error(err))
		}
	}()
	defer func() { _ = srv.Shutdown(context.Background()) }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	logger.Info("shutting down")
}
