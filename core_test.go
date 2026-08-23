package bea

import (
	"context"
	"errors"
	"testing"
)

func TestChildInheritancePrecedenceAndIsolation(t *testing.T) {
	var entries []Data
	logger := New(FormatSimple, []Transport{
		func(_ context.Context, data Data, _ string) error {
			entries = append(entries, data)
			return nil
		},
	})
	parent := logger.Child(String("service", "api"), String("env", "dev"))
	child := parent.Child(String("request_id", "req-42"), String("env", "staging"))

	if err := parent.Info("parent"); err != nil {
		t.Fatal(err)
	}
	if err := child.Info("child", String("env", "production")); err != nil {
		t.Fatal(err)
	}

	if got := entries[0].Context["env"]; got != "dev" {
		t.Fatalf("parent env = %v, want dev", got)
	}
	if got := entries[1].Context["service"]; got != "api" {
		t.Fatalf("child service = %v, want api", got)
	}
	if got := entries[1].Context["request_id"]; got != "req-42" {
		t.Fatalf("child request_id = %v, want req-42", got)
	}
	if got := entries[1].Context["env"]; got != "production" {
		t.Fatalf("call env = %v, want production", got)
	}
}

func TestRedactionRunsBeforeFormattingAndTransport(t *testing.T) {
	var formattedData, transportedData Data
	formatter := func(data Data) (string, error) {
		formattedData = data
		return "formatted", nil
	}
	transport := func(_ context.Context, data Data, _ string) error {
		transportedData = data
		return nil
	}
	logger := New(formatter, []Transport{transport}, Redact("token", "[redacted]"))

	if err := logger.Info("authenticated", String("token", "secret")); err != nil {
		t.Fatal(err)
	}
	if formattedData.Context["token"] != "[redacted]" || transportedData.Context["token"] != "[redacted]" {
		t.Fatal("sensitive value reached formatter or transport")
	}
}

func TestFormatterErrorPreventsTransport(t *testing.T) {
	want := errors.New("format failed")
	called := false
	logger := New(
		func(Data) (string, error) { return "", want },
		[]Transport{func(context.Context, Data, string) error {
			called = true
			return nil
		}},
	)

	if err := logger.Info("message"); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if called {
		t.Fatal("transport ran after formatter error")
	}
}

func TestContextIsForwardedAndNilContextIsNormalized(t *testing.T) {
	type key string
	const requestID key = "request-id"
	var values []any
	logger := New(FormatSimple, []Transport{
		func(ctx context.Context, _ Data, _ string) error {
			values = append(values, ctx.Value(requestID))
			return nil
		},
	})

	ctx := context.WithValue(context.Background(), requestID, "req-42")
	if err := logger.InfoContext(ctx, "contextual"); err != nil {
		t.Fatal(err)
	}
	if err := logger.InfoContext(context.TODO(), "normalized"); err != nil {
		t.Fatal(err)
	}
	if values[0] != "req-42" || values[1] != nil {
		t.Fatalf("received context values %v", values)
	}
}
