package bea

import (
	"context"
	"time"
)

type Level string

const (
	Info  Level = "info"
	Warn  Level = "warn"
	Error Level = "error"
	Fatal Level = "fatal"
	Debug Level = "debug"
)

type Data struct {
	Level     Level          `json:"level"`
	Message   string         `json:"message"`
	Timestamp time.Time      `json:"timestamp"`
	Context   map[string]any `json:"context,omitempty"`
}

type M map[string]any

type Logger struct {
	format    Formatter
	transport []Transport
	option    Options
	context   map[string]any
}

type Formatter func(data Data) (string, error)

type Transport func(ctx context.Context, data Data, formatted string) error

func New(format Formatter, transport []Transport, options ...Option) *Logger {
	opt := defaultOptions()

	for _, option := range options {
		if option != nil {
			option(&opt)
		}
	}

	if len(transport) == 0 {
		transport = append(transport, Console())
	}
	if format == nil {
		format = FormatPretty
	}
	transport = append([]Transport(nil), transport...)

	return &Logger{
		format:    format,
		transport: transport,
		option:    opt,
	}
}

func NewDefault(options ...Option) *Logger {
	opt := defaultOptions()

	for _, option := range options {
		if option != nil {
			option(&opt)
		}
	}

	return &Logger{
		format:    FormatPretty,
		transport: append([]Transport(nil), ConsoleTransport...),
		option:    opt,
	}
}

func (logger *Logger) Info(message string, fields ...Field) error {
	return logger.logContext(context.Background(), Info, message, fields...)
}

func (logger *Logger) InfoContext(ctx context.Context, message string, fields ...Field) error {
	return logger.logContext(ctx, Info, message, fields...)
}

func (logger *Logger) Warn(message string, fields ...Field) error {
	return logger.logContext(context.Background(), Warn, message, fields...)
}

func (logger *Logger) WarnContext(ctx context.Context, message string, fields ...Field) error {
	return logger.logContext(ctx, Warn, message, fields...)
}

func (logger *Logger) Error(message string, fields ...Field) error {
	return logger.logContext(context.Background(), Error, message, fields...)
}

func (logger *Logger) ErrorContext(ctx context.Context, message string, fields ...Field) error {
	return logger.logContext(ctx, Error, message, fields...)
}

func (logger *Logger) Fatal(message string, fields ...Field) error {
	return logger.logContext(context.Background(), Fatal, message, fields...)
}

func (logger *Logger) FatalContext(ctx context.Context, message string, fields ...Field) error {
	return logger.logContext(ctx, Fatal, message, fields...)
}

func (logger *Logger) Debug(message string, fields ...Field) error {
	return logger.logContext(context.Background(), Debug, message, fields...)
}

func (logger *Logger) DebugContext(ctx context.Context, message string, fields ...Field) error {
	return logger.logContext(ctx, Debug, message, fields...)
}

func (logger *Logger) logContext(ctx context.Context, level Level, message string, fields ...Field) error {
	return logger.HandlerContext(ctx, Data{
		Level:     level,
		Message:   message,
		Timestamp: time.Now().UTC(),
		Context:   FieldToContext(fields),
	})
}

func (logger *Logger) Handler(data Data) error {
	return logger.HandlerContext(context.Background(), data)
}

func (logger *Logger) HandlerContext(ctx context.Context, data Data) error {
	if ctx == nil {
		ctx = context.Background()
	}

	context := make(map[string]any, len(logger.context)+len(data.Context))
	for key, value := range logger.context {
		context[key] = value
	}

	for key, value := range data.Context {
		context[key] = value
	}

	data.Context = context

	if len(logger.option.redactions) > 0 {
		data = logger.redact(data)
	}
	formatted, err := logger.format(data)
	if err != nil {
		return err
	}

	for _, transport := range logger.transport {
		if transport == nil {
			continue
		}

		if err := RecoverTransport(transport)(ctx, data, formatted); err != nil {
			return err
		}
	}

	return nil
}

func (logger *Logger) Child(fields ...Field) *Logger {
	context := make(map[string]any, len(logger.context)+len(fields))

	for key, value := range logger.context {
		context[key] = value
	}

	for _, field := range fields {
		if field.Key == "" {
			continue
		}

		context[field.Key] = field.Value
	}

	return &Logger{
		format:    logger.format,
		transport: append([]Transport(nil), logger.transport...),
		option:    logger.option,
		context:   context,
	}
}

func (logger *Logger) redact(data Data) Data {
	context := make(map[string]any, len(data.Context))

	for key, value := range data.Context {
		if censor, sensitive := logger.option.redactions[key]; sensitive {
			context[key] = censor
			continue
		}

		context[key] = value
	}

	data.Context = context
	return data
}
