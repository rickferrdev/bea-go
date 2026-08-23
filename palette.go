package bea

import (
	"fmt"
	"sort"
	"strings"
)

type ContextColors struct {
	Key       []Color
	Value     []Color
	Separator []Color
}

type LevelColors struct {
	Level     []Color
	Brackets  []Color
	Message   []Color
	Separator []Color
	Context   ContextColors
}

type PaletteColors map[Level]LevelColors

type ContextColorOverrides struct {
	Key       []Color
	Value     []Color
	Separator []Color
}

type LevelColorOverrides struct {
	Level     []Color
	Brackets  []Color
	Message   []Color
	Separator []Color
	Context   ContextColorOverrides
}

type LogColorOverrides map[Level]LevelColorOverrides

type PaletteName string

const (
	Classic    PaletteName = "classic"
	Vibrant    PaletteName = "vibrant"
	Soft       PaletteName = "soft"
	Monochrome PaletteName = "monochrome"
)

type CustomFormatterOptions struct {
	Palette PaletteName
	Pretty  LogColorOverrides
}

var (
	ClassicColors = PaletteColors{
		Info:  classicLevel(Blue),
		Warn:  classicLevel(Yellow),
		Error: classicLevel(Red),
		Fatal: classicLevel(Magenta),
		Debug: {
			Level:     []Color{Dim, Bold},
			Brackets:  []Color{Dim},
			Message:   []Color{Gray},
			Separator: []Color{Dim},
			Context:   dimContext(),
		},
	}
	VibrantColors = createPalette(
		map[Level]Color{Info: Cyan, Warn: Yellow, Error: Red, Fatal: Magenta, Debug: Green},
		[]Color{Bold},
		[]Color{White},
	)
	SoftColors = createPalette(
		map[Level]Color{Info: Blue, Warn: Yellow, Error: Red, Fatal: Magenta, Debug: Cyan},
		[]Color{Dim},
		[]Color{Gray},
	)
	MonochromeColors = createPalette(
		map[Level]Color{Info: White, Warn: White, Error: White, Fatal: White, Debug: Gray},
		[]Color{Bold},
		[]Color{Dim},
	)

	Palettes = map[PaletteName]PaletteColors{
		Classic:    ClassicColors,
		Vibrant:    VibrantColors,
		Soft:       SoftColors,
		Monochrome: MonochromeColors,
	}
)

func classicLevel(color Color) LevelColors {
	return LevelColors{
		Level:     []Color{color, Bold},
		Brackets:  []Color{Dim},
		Message:   []Color{color},
		Separator: []Color{Dim},
		Context:   dimContext(),
	}
}

func dimContext() ContextColors {
	return ContextColors{
		Key:       []Color{Dim},
		Value:     []Color{Dim},
		Separator: []Color{Dim},
	}
}

func createPalette(levels map[Level]Color, levelAccent, contextColors []Color) PaletteColors {
	palette := make(PaletteColors, len(levels))
	for level, color := range levels {
		palette[level] = LevelColors{
			Level:     append([]Color{color}, levelAccent...),
			Brackets:  []Color{Dim},
			Message:   []Color{color},
			Separator: []Color{Dim},
			Context: ContextColors{
				Key:       append([]Color(nil), contextColors...),
				Value:     append([]Color(nil), contextColors...),
				Separator: []Color{Dim},
			},
		}
	}
	return palette
}

func resolveLevelColors(name PaletteName, level Level, overrides LogColorOverrides) (LevelColors, error) {
	palette, exists := Palettes[name]
	if !exists {
		return LevelColors{}, fmt.Errorf("unknown palette %q", name)
	}
	colors, exists := palette[level]
	if !exists {
		return LevelColors{}, fmt.Errorf("unsupported log level %q", level)
	}

	selected, exists := overrides[level]
	if !exists {
		return colors, nil
	}
	apply := func(current, override []Color) []Color {
		if override == nil {
			return current
		}
		return override
	}
	colors.Level = apply(colors.Level, selected.Level)
	colors.Brackets = apply(colors.Brackets, selected.Brackets)
	colors.Message = apply(colors.Message, selected.Message)
	colors.Separator = apply(colors.Separator, selected.Separator)
	colors.Context.Key = apply(colors.Context.Key, selected.Context.Key)
	colors.Context.Value = apply(colors.Context.Value, selected.Context.Value)
	colors.Context.Separator = apply(colors.Context.Separator, selected.Context.Separator)
	return colors, nil
}

func formatPretty(data Data, name PaletteName, overrides LogColorOverrides) (string, error) {
	colors, err := resolveLevelColors(name, data.Level, overrides)
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	builder.WriteString(Style("[", colors.Brackets...))
	builder.WriteString(Style(strings.ToUpper(string(data.Level)), colors.Level...))
	builder.WriteString(Style("]", colors.Brackets...))
	builder.WriteString(Style(": ", colors.Separator...))
	builder.WriteString(Style(data.Message, colors.Message...))

	keys := make([]string, 0, len(data.Context))
	for key := range data.Context {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		builder.WriteByte(' ')
		builder.WriteString(Style(key, colors.Context.Key...))
		builder.WriteString(Style("=", colors.Context.Separator...))
		builder.WriteString(Style(fmt.Sprint(data.Context[key]), colors.Context.Value...))
	}

	return builder.String(), nil
}
