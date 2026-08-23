// Package bea provides structured logging with customizable formatters and
// transports, context propagation, child loggers, sensitive-field redaction,
// fallback delivery, and panic recovery at transport boundaries. It is the Go
// port of the npm package @rickferrdevelop/bea-logger.
//
// Create a logger with NewDefault for colored console output, or use New to
// select a formatter and one or more transports. Logging methods return errors
// to the caller; Fatal records a fatal-level entry but does not exit the
// process. Context-aware variants forward cancellation and deadlines to every
// transport.
package bea
