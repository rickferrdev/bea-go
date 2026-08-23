package bea

import (
	"encoding/json"
	"strings"
	"time"
)

var (
	FormatSimple           = Simple()
	FormatJson             = Json()
	FormatPretty           = Pretty(Classic)
	FormatPrettyClassic    = FormatPretty
	FormatPrettyVibrant    = Pretty(Vibrant)
	FormatPrettySoft       = Pretty(Soft)
	FormatPrettyMonochrome = Pretty(Monochrome)
	FormatVerbose          = Verbose()
)

func Simple() Formatter {
	return func(data Data) (string, error) {
		var builder strings.Builder

		builder.WriteString(string(data.Level))
		builder.WriteString(": ")
		builder.WriteString(data.Message)

		if len(data.Context) > 0 {
			builder.WriteString(" ")
			builder.WriteString(ContextToString(data.Context))
		}
		return builder.String(), nil
	}
}

func Json() Formatter {
	return func(data Data) (string, error) {
		bytes, err := json.Marshal(data)
		if err != nil {
			return "", err
		}

		return string(bytes), nil
	}
}

func Pretty(variant PaletteName) Formatter {
	return Custom(CustomFormatterOptions{Palette: variant})
}

func Custom(options CustomFormatterOptions) Formatter {
	palette := options.Palette
	if palette == "" {
		palette = Classic
	}
	return func(data Data) (string, error) {
		return formatPretty(data, palette, options.Pretty)
	}
}

func Verbose() Formatter {
	return func(data Data) (string, error) {
		var builder strings.Builder

		builder.WriteString(data.Timestamp.Format(time.RFC3339Nano))
		builder.WriteString(" [")
		builder.WriteString(string(data.Level))
		builder.WriteString("]")
		builder.WriteString(": ")
		builder.WriteString(data.Message)

		if len(data.Context) > 0 {
			builder.WriteString(" ")
			builder.WriteString(ContextToString(data.Context))
		}
		return builder.String(), nil
	}
}
