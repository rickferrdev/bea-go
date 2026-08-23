package bea

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
)

var (
	ConsoleTransport = []Transport{Console()}
)

func Console() Transport {
	return func(ctx context.Context, data Data, formatted string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		fmt.Println(formatted)
		return nil
	}
}

func Fallback(primary Transport, fallback Transport, onError func(error)) Transport {
	return func(ctx context.Context, data Data, formatted string) error {
		if primary == nil {
			return errors.New("primary transport is nil")
		}
		if fallback == nil {
			return errors.New("fallback transport is nil")
		}

		if err := primary(ctx, data, formatted); err != nil {
			if onError != nil {
				onError(err)
			}

			return fallback(ctx, data, formatted)
		}

		return nil
	}
}

type FileTransportOptions struct {
	Filename  string
	Formatter Formatter
	EOL       string
	Mode      os.FileMode
}

func File(options FileTransportOptions) Transport {
	return func(ctx context.Context, data Data, formatted string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if options.Filename == "" {
			return errors.New("file transport filename is empty")
		}

		output := formatted
		if options.Formatter != nil {
			var err error
			output, err = options.Formatter(data)
			if err != nil {
				return err
			}
		}

		eol := options.EOL
		if eol == "" {
			eol = "\n"
		}
		mode := options.Mode
		if mode == 0 {
			mode = 0o644
		}

		file, err := os.OpenFile(options.Filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, mode)
		if err != nil {
			return err
		}

		if err = ctx.Err(); err != nil {
			_ = file.Close()
			return err
		}

		if _, err = file.WriteString(output + eol); err != nil {
			_ = file.Close()
			return err
		}

		return file.Close()
	}
}

type TransportPanicError struct {
	Value any
	Stack []byte
}

func (e *TransportPanicError) Error() string {
	return fmt.Sprintf("transport panic: %v", e.Value)
}

func RecoverTransport(transport Transport) Transport {
	return func(ctx context.Context, data Data, formatted string) (err error) {
		if transport == nil {
			return errors.New("transport is nil")
		}

		defer func() {
			if recovered := recover(); recovered != nil {
				err = &TransportPanicError{
					Value: recovered,
					Stack: debug.Stack(),
				}
			}
		}()

		return transport(ctx, data, formatted)
	}

}
