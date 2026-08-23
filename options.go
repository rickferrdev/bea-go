package bea

type Option func(*Options)

type Options struct {
	redactions map[string]any
}

func defaultOptions() Options {
	return Options{
		redactions: make(map[string]any),
	}
}

func Redact(key string, censor any) Option {
	return func(config *Options) {
		if key == "" {
			return
		}

		config.redactions[key] = censor
	}
}
