package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/rickferrdev/bea-go"
)

func main() {
	if err := basicExample(); err != nil {
		log.Fatal(err)
	}
	if err := formatterExample(); err != nil {
		log.Fatal(err)
	}
	if err := transportExample(); err != nil {
		log.Fatal(err)
	}
	if err := recoveryTransportExample(); err != nil {
		log.Fatal(err)
	}
	if err := childLoggerExample(); err != nil {
		log.Fatal(err)
	}
	if err := contextExample(); err != nil {
		log.Fatal(err)
	}
}

// basicExample demonstrates the default pretty formatter, every log level,
// structured fields, arbitrary values and sensitive-field redaction.
func basicExample() error {
	logger := bea.NewDefault(
		bea.Redact("token", "[redacted]"),
	)

	if err := logger.Info(
		"Server started",
		bea.String("address", "0.0.0.0"),
		bea.Int("port", 8080),
		bea.Boolean("tls", true),
	); err != nil {
		return err
	}

	if err := logger.Warn("Response is slow", bea.Int("duration_ms", 750)); err != nil {
		return err
	}
	if err := logger.Error("Request failed", bea.String("token", "secret")); err != nil {
		return err
	}
	if err := logger.Debug("Cache miss", bea.Any("cache_key", []string{"user", "42"})); err != nil {
		return err
	}

	// Fatal records a fatal-level entry; it does not terminate the process.
	return logger.Fatal("Application cannot continue", bea.String("component", "database"))
}

// formatterExample demonstrates the built-in simple, verbose and JSON
// formatters. A custom formatter has the same function signature.
func formatterExample() error {
	verbose := bea.New(bea.FormatVerbose, bea.ConsoleTransport)
	if err := verbose.Info("Verbose output", bea.String("request_id", "req-42")); err != nil {
		return err
	}

	custom := bea.Formatter(func(data bea.Data) (string, error) {
		return fmt.Sprintf("service=api level=%s message=%q", data.Level, data.Message), nil
	})
	customLogger := bea.New(custom, bea.ConsoleTransport)
	if err := customLogger.Info("Custom formatter"); err != nil {
		return err
	}

	customColors := bea.Custom(bea.CustomFormatterOptions{
		Palette: bea.Vibrant,
		Pretty: bea.LogColorOverrides{
			bea.Debug: {
				Context: bea.ContextColorOverrides{
					Key:   []bea.Color{bea.Bold},
					Value: []bea.Color{bea.Cyan},
				},
			},
		},
	})
	paletteLogger := bea.New(customColors, bea.ConsoleTransport)
	return paletteLogger.Debug("Custom palette", bea.String("user", "42"))
}

// transportExample writes JSON to a file while retaining pretty console
// output, then demonstrates a fallback transport after a simulated failure.
func transportExample() error {
	logsDirectory := filepath.Join(".", "logs")
	if err := os.MkdirAll(logsDirectory, 0o755); err != nil {
		return err
	}

	fileTransport := bea.File(bea.FileTransportOptions{
		Filename:  filepath.Join(logsDirectory, "app.jsonl"),
		Formatter: bea.FormatJson,
		EOL:       "\n",
		Mode:      0o644,
	})

	multiple := bea.New(
		bea.FormatPrettySoft,
		[]bea.Transport{bea.Console(), fileTransport},
	)
	if err := multiple.Info("Written to console and file", bea.Int("attempt", 1)); err != nil {
		return err
	}

	remoteUnavailable := func(context.Context, bea.Data, string) error {
		return errors.New("remote transport unavailable")
	}
	fallback := bea.Fallback(
		remoteUnavailable,
		bea.Console(),
		func(err error) { fmt.Printf("primary transport failed: %v\n", err) },
	)

	logger := bea.New(bea.FormatSimple, []bea.Transport{fallback})
	return logger.Warn("Delivered by fallback", bea.Boolean("recovered", true))
}

// recoveryTransportExample converts a panic from the primary transport into
// an error, allowing Fallback to deliver the log through another transport.
func recoveryTransportExample() error {
	panickingTransport := func(context.Context, bea.Data, string) error {
		panic("connection pool is unavailable")
	}

	fallback := bea.Fallback(
		bea.RecoverTransport(panickingTransport),
		bea.Console(),
		func(err error) {
			var panicErr *bea.TransportPanicError
			if errors.As(err, &panicErr) {
				fmt.Printf("primary transport recovered from panic: %v\n", panicErr.Value)
			}
		},
	)

	logger := bea.New(bea.FormatSimple, []bea.Transport{fallback})
	return logger.Error("Delivered after transport panic", bea.Boolean("recovered", true))
}

// childLoggerExample creates specialized loggers whose fields are included in
// every entry. Child fields override parent fields, and fields passed to a log
// call override both.
func childLoggerExample() error {
	logger := bea.New(bea.FormatSimple, bea.ConsoleTransport)
	serviceLogger := logger.Child(
		bea.String("service", "api"),
		bea.String("environment", "development"),
	)
	requestLogger := serviceLogger.Child(
		bea.String("request_id", "req-42"),
		bea.String("environment", "staging"),
	)

	return requestLogger.Info(
		"Request completed",
		bea.String("user_id", "123"),
		bea.String("environment", "production"),
	)
}

// contextExample passes a request-scoped context to a transport. Real network
// transports can use it to cancel requests or honor their deadlines.
func contextExample() error {
	contextTransport := func(ctx context.Context, data bea.Data, formatted string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if deadline, ok := ctx.Deadline(); ok {
			fmt.Printf("transport deadline: %s\n", deadline.Format(time.RFC3339Nano))
		}
		return bea.Console()(ctx, data, formatted)
	}

	logger := bea.New(bea.FormatSimple, []bea.Transport{contextTransport})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return logger.InfoContext(
		ctx,
		"Request logged with context",
		bea.String("request_id", "req-42"),
	)
}
