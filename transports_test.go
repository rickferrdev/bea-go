package bea

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileTransportWritesFormattedEntry(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "app.log")
	transport := File(FileTransportOptions{Filename: filename, EOL: "\r\n"})

	if err := transport(context.Background(), Data{}, "first"); err != nil {
		t.Fatal(err)
	}
	if err := transport(context.Background(), Data{}, "second"); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "first\r\nsecond\r\n" {
		t.Fatalf("file contents = %q", contents)
	}
}

func TestBuiltInTransportsHonorCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	for name, transport := range map[string]Transport{
		"console": Console(),
		"file":    File(FileTransportOptions{Filename: filepath.Join(t.TempDir(), "app.log")}),
	} {
		t.Run(name, func(t *testing.T) {
			if err := transport(ctx, Data{}, "entry"); !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
		})
	}
}

func TestFallbackReportsPrimaryErrorAndDelivers(t *testing.T) {
	want := errors.New("primary failed")
	var reported error
	fallbackCalled := false
	transport := Fallback(
		func(context.Context, Data, string) error { return want },
		func(context.Context, Data, string) error {
			fallbackCalled = true
			return nil
		},
		func(err error) { reported = err },
	)

	if err := transport(context.Background(), Data{}, "entry"); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(reported, want) || !fallbackCalled {
		t.Fatalf("reported = %v, fallback called = %v", reported, fallbackCalled)
	}
}

func TestRecoverTransportCapturesPanicAndStack(t *testing.T) {
	transport := RecoverTransport(func(context.Context, Data, string) error {
		panic("boom")
	})
	err := transport(context.Background(), Data{}, "entry")

	var panicErr *TransportPanicError
	if !errors.As(err, &panicErr) {
		t.Fatalf("error = %T (%v), want *TransportPanicError", err, err)
	}
	if panicErr.Value != "boom" || !strings.Contains(string(panicErr.Stack), "TestRecoverTransportCapturesPanicAndStack") {
		t.Fatalf("panic error = %+v", panicErr)
	}
}

func TestNilTransportErrorsAndLoggerSkipsNil(t *testing.T) {
	if err := RecoverTransport(nil)(context.Background(), Data{}, ""); err == nil {
		t.Fatal("RecoverTransport(nil) returned nil error")
	}
	if err := Fallback(nil, Console(), nil)(context.Background(), Data{}, ""); err == nil {
		t.Fatal("Fallback with nil primary returned nil error")
	}
	if err := Fallback(Console(), nil, nil)(context.Background(), Data{}, ""); err == nil {
		t.Fatal("Fallback with nil fallback returned nil error")
	}
	if err := New(FormatSimple, []Transport{nil}).Info("skipped"); err != nil {
		t.Fatalf("logger did not skip nil transport: %v", err)
	}
}
