package bea

import (
	"fmt"
	"sort"
	"strings"
)

func ContextToString(context map[string]any) string {
	var builder strings.Builder

	keys := make([]string, 0, len(context))
	for key := range context {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for index, key := range keys {
		if index > 0 {
			builder.WriteByte(' ')
		}

		builder.WriteString(key)
		builder.WriteByte('=')
		builder.WriteString(fmt.Sprint(context[key]))
	}

	return builder.String()
}

func FieldToContext(fields []Field) map[string]any {
	context := make(map[string]any, len(fields))

	for _, field := range fields {
		if field.Key == "" {
			continue
		}

		context[field.Key] = field.Value
	}

	return context
}
