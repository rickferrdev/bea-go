# bea

English | [Português (Brasil)](README.pt-BR.md)

Package `bea` implements structured logging for Go with composable formatters and transports, `context.Context` propagation, child loggers, field redaction, fallback delivery, and panic isolation at transport boundaries.

This repository, `bea-go`, is the Go port of the npm package [`@rickferrdevelop/bea-logger`](https://www.npmjs.com/package/@rickferrdevelop/bea-logger). The repository name identifies the Go implementation; the package name intentionally remains `bea` to keep call sites short and idiomatic:

```go
import "github.com/rickferrdev/bea-go"

logger := bea.NewDefault()
```

## Package model

An entry passes through a synchronous pipeline:

```text
level method -> child fields -> redaction -> formatter -> transport(s)
```

- A `Logger` owns one formatter, an ordered transport list, options, and inherited fields.
- A `Formatter` converts `Data` into a string.
- A `Transport` receives the operation context, structured `Data`, and formatted string.
- Every public logging operation returns an error to the caller.
- The package does not own process lifecycle: `Fatal` logs but never exits.

## Contents

- [Package model](#package-model)
- [Installation](#installation)
- [Quick start](#quick-start)
- [Structured fields and redaction](#structured-fields-and-redaction)
- [Formatters](#formatters)
- [Transports](#transports)
- [Fallback and panic recovery](#fallback-and-panic-recovery)
- [Context and cancellation](#context-and-cancellation)
- [Child loggers](#child-loggers)
- [Error handling](#error-handling)
- [Direct handling](#direct-handling)
- [Behavior and guarantees](#behavior-and-guarantees)

## Installation

```bash
go get github.com/rickferrdev/bea-go
```

## Quick start

```go
package main

import (
	"log"

	"github.com/rickferrdev/bea-go"
)

func main() {
	logger := bea.NewDefault()

	if err := logger.Info(
		"Server started",
		bea.String("address", "0.0.0.0"),
		bea.Int("port", 8080),
	); err != nil {
		log.Fatal(err)
	}
}
```

The available methods are `Info`, `Warn`, `Error`, `Fatal`, and `Debug`. `Fatal` only records a fatal-level entry; it does not terminate the process.

## Structured fields and redaction

Use `String`, `Int`, `Boolean`, or `Any` to attach structured context. Sensitive fields can be replaced before formatting and delivery:

```go
logger := bea.NewDefault(
	bea.Redact("token", "[redacted]"),
)

err := logger.Info(
	"User authenticated",
	bea.String("user_id", "42"),
	bea.String("token", "secret"),
)
```

## Formatters

Create a logger with `bea.New(formatter, transports, options...)`. Passing `nil` as the formatter selects `FormatPretty`.

Built-in formatters:

- `FormatSimple`
- `FormatJson`
- `FormatVerbose`
- `FormatPretty`, `FormatPrettyClassic`
- `FormatPrettyVibrant`, `FormatPrettySoft`, `FormatPrettyMonochrome`

You can also provide a custom formatter:

```go
formatter := bea.Formatter(func(data bea.Data) (string, error) {
	return fmt.Sprintf("level=%s message=%q", data.Level, data.Message), nil
})

logger := bea.New(formatter, bea.ConsoleTransport)
```

For colored output, `bea.Custom` supports a base palette and per-level overrides. Available palettes are `Classic`, `Vibrant`, `Soft`, and `Monochrome`.

## Transports

### Console

```go
logger := bea.New(bea.FormatSimple, []bea.Transport{bea.Console()})
```

`bea.ConsoleTransport` is the ready-to-use `[]bea.Transport` equivalent.

### File

```go
fileTransport := bea.File(bea.FileTransportOptions{
	Filename:  "logs/app.jsonl",
	Formatter: bea.FormatJson,
	EOL:       "\n",
	Mode:      0o644,
})

logger := bea.New(bea.FormatPretty, []bea.Transport{
	bea.Console(),
	fileTransport,
})
```

When a file formatter is set, it overrides the logger's formatted output for that transport.

### Custom transport

```go
remote := bea.Transport(func(ctx context.Context, data bea.Data, formatted string) error {
	// Send formatted to the destination.
	return nil
})
```

Transports run in order. Processing stops and the logging call returns when one returns an error.

## Fallback and panic recovery

`Fallback` invokes a secondary transport when the primary one returns an error:

```go
transport := bea.Fallback(
	primary,
	bea.Console(),
	func(err error) {
		fmt.Printf("primary transport failed: %v\n", err)
	},
)
```

`RecoverTransport` converts a transport panic into `*bea.TransportPanicError`, preserving the recovered value and stack trace. This lets `Fallback` handle panics like ordinary transport errors:

```go
panicking := bea.Transport(func(context.Context, bea.Data, string) error {
	panic("connection lost")
})

transport := bea.Fallback(
	bea.RecoverTransport(panicking),
	bea.Console(),
	func(err error) {
		var panicErr *bea.TransportPanicError
		if errors.As(err, &panicErr) {
			fmt.Printf("recovered: %v\n%s", panicErr.Value, panicErr.Stack)
		}
	},
)
```

The logger also protects each registered transport at its execution boundary, so an unwrapped transport panic is returned as an error instead of crashing the caller. Wrap the primary transport explicitly inside `Fallback`, as above, so the fallback can observe and handle that error.

Recovery only applies to panics raised in the same goroutine as the transport call. A transport that starts goroutines must recover inside those goroutines itself.

## Context and cancellation

Every log level has a context-aware variant: `InfoContext`, `WarnContext`, `ErrorContext`, `FatalContext`, and `DebugContext`. The context is forwarded to transports so network and storage operations can honor cancellation and deadlines.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

err := logger.InfoContext(
	ctx,
	"Sending notification",
	bea.String("request_id", "req-42"),
)
```

Methods without the `Context` suffix use `context.Background()`. Contexts belong to individual operations and are not retained by child loggers.

## Child loggers

Child loggers retain structured fields across entries:

```go
serviceLogger := logger.Child(bea.String("service", "api"))
requestLogger := serviceLogger.Child(bea.String("request_id", "req-42"))

err := requestLogger.Info("Request completed", bea.String("user_id", "123"))
```

For duplicate keys, precedence is parent fields, then child fields, then fields supplied to the individual logging call.

Creating a child does not mutate its parent. Context maps are copied when an entry is handled, so adding call-specific fields does not alter the child logger. Values stored through `Any` are copied shallowly; mutable maps, slices, or pointers remain the caller's responsibility.

## Error handling

All logging methods return an `error`. Applications should decide whether logging failure is ignorable, reportable through another channel, or fatal to the operation:

```go
if err := logger.InfoContext(ctx, "Job started", bea.String("job_id", "123")); err != nil {
	return fmt.Errorf("write log entry: %w", err)
}
```

Formatters run before transports. A formatter error prevents all transports from running. Transports run synchronously in registration order, and the first transport error stops the chain. Use `Fallback` when failure of one destination should trigger another destination.

The package does not start goroutines and does not buffer entries. A transport may implement its own buffering, batching, or asynchronous delivery, but it is then responsible for synchronization, shutdown, and panic recovery in any goroutines it creates.

## Direct handling

Use `Handler` when you already have a complete `bea.Data` value:

```go
err := logger.Handler(bea.Data{
	Level:     bea.Info,
	Message:   "Job completed",
	Timestamp: time.Now().UTC(),
	Context:   map[string]any{"job_id": "123"},
})
```

Use `HandlerContext(ctx, data)` when the operation already has a context.

## Behavior and guarantees

- Timestamps created by level methods use `time.Now().UTC()`.
- Empty field keys are ignored.
- Duplicate fields use the last value.
- Context keys are formatted in sorted order by the built-in text formatters.
- `FormatJson` uses the field names `level`, `message`, `timestamp`, and optional `context`.
- Passing `nil` as a formatter selects `FormatPretty`.
- Passing no transports selects the console transport.
- Nil transports in a transport slice are skipped.
- `Fatal` does not call `os.Exit`.
- Built-in console and file transports return context cancellation errors before writing.
- Panic recovery only covers the goroutine executing the transport.

## API stability

Starting with v1, backward-incompatible API changes require a new major module version. New formatters, transports, options, and methods may be added in compatible minor releases. Bug fixes that preserve the documented contract may be released as patch versions.

See the runnable program in [`../examples/examples.go`](../examples/examples.go) for complete examples.
