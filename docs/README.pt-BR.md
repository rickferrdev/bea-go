# bea

[English](README.md) | Português (Brasil)

O package `bea` implementa logs estruturados para Go com formatters e transports configuráveis, propagação de `context.Context`, loggers child, redação de campos, fallback e isolamento de panics na fronteira dos transports.

Este repositório, `bea-go`, é o port para Go do pacote npm [`@rickferrdevelop/bea-logger`](https://www.npmjs.com/package/@rickferrdevelop/bea-logger). O nome do package permanece intencionalmente como `bea`, mantendo os usos curtos e idiomáticos:

```go
import "github.com/rickferrdev/bea-go"

logger := bea.NewDefault()
```

## Instalação

```bash
go get github.com/rickferrdev/bea-go
```

## Início rápido

```go
package main

import (
	"log"

	"github.com/rickferrdev/bea-go"
)

func main() {
	logger := bea.NewDefault()

	if err := logger.Info(
		"Servidor iniciado",
		bea.String("address", "0.0.0.0"),
		bea.Int("port", 8080),
	); err != nil {
		log.Fatal(err)
	}
}
```

Os métodos disponíveis são `Info`, `Warn`, `Error`, `Fatal` e `Debug`. `Fatal` apenas registra uma entrada de nível fatal; ele não encerra o processo.

## Campos estruturados e redação

Use `String`, `Int`, `Boolean` ou `Any` para adicionar contexto estruturado. Campos sensíveis podem ser substituídos antes da formatação e entrega:

```go
logger := bea.NewDefault(
	bea.Redact("token", "[redacted]"),
)

err := logger.Info(
	"Usuário autenticado",
	bea.String("user_id", "42"),
	bea.String("token", "secret"),
)
```

## Formatters

Crie um logger com `bea.New(formatter, transports, options...)`. Passar `nil` como formatter seleciona `FormatPretty`.

Formatters incluídos:

- `FormatSimple`
- `FormatJson`
- `FormatVerbose`
- `FormatPretty`, `FormatPrettyClassic`
- `FormatPrettyVibrant`, `FormatPrettySoft`, `FormatPrettyMonochrome`

Também é possível fornecer um formatter personalizado:

```go
formatter := bea.Formatter(func(data bea.Data) (string, error) {
	return fmt.Sprintf("level=%s message=%q", data.Level, data.Message), nil
})

logger := bea.New(formatter, bea.ConsoleTransport)
```

Para saída colorida, `bea.Custom` aceita uma paleta base e substituições por nível. As paletas disponíveis são `Classic`, `Vibrant`, `Soft` e `Monochrome`.

## Transports

### Console

```go
logger := bea.New(bea.FormatSimple, []bea.Transport{bea.Console()})
```

`bea.ConsoleTransport` é o equivalente pronto para uso do tipo `[]bea.Transport`.

### Arquivo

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

Quando um formatter de arquivo é definido, ele substitui a saída formatada pelo logger apenas nesse transport.

### Transport personalizado

```go
remote := bea.Transport(func(ctx context.Context, data bea.Data, formatted string) error {
	// Envie formatted para o destino.
	return nil
})
```

Os transports são executados em ordem. O processamento para e a chamada de log retorna quando um deles retorna um erro.

## Fallback e recuperação de panic

`Fallback` chama um transport secundário quando o primário retorna um erro:

```go
transport := bea.Fallback(
	primary,
	bea.Console(),
	func(err error) {
		fmt.Printf("transport primário falhou: %v\n", err)
	},
)
```

`RecoverTransport` converte o panic de um transport em `*bea.TransportPanicError`, preservando o valor recuperado e o stack trace. Isso permite que `Fallback` trate panics como erros comuns de transport:

```go
panicking := bea.Transport(func(context.Context, bea.Data, string) error {
	panic("conexão perdida")
})

transport := bea.Fallback(
	bea.RecoverTransport(panicking),
	bea.Console(),
	func(err error) {
		var panicErr *bea.TransportPanicError
		if errors.As(err, &panicErr) {
			fmt.Printf("panic recuperado: %v\n%s", panicErr.Value, panicErr.Stack)
		}
	},
)
```

O logger também protege cada transport registrado no momento da execução. Assim, o panic de um transport sem wrapper é retornado como erro em vez de derrubar o chamador. Envolva explicitamente o transport primário dentro de `Fallback`, como acima, para que o fallback possa observar e tratar esse erro.

A recuperação vale apenas para panics disparados na mesma goroutine da chamada do transport. Um transport que inicia outras goroutines precisa aplicar recovery dentro delas.

## Contexto e cancelamento

Cada nível de log possui uma variante que aceita contexto: `InfoContext`, `WarnContext`, `ErrorContext`, `FatalContext` e `DebugContext`. O contexto é encaminhado aos transports para que operações de rede e armazenamento respeitem cancelamentos e deadlines.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

err := logger.InfoContext(
	ctx,
	"Enviando notificação",
	bea.String("request_id", "req-42"),
)
```

Os métodos sem o sufixo `Context` usam `context.Background()`. Contextos pertencem a operações individuais e não são armazenados por loggers child.

## Loggers child

Loggers child preservam campos estruturados entre registros:

```go
serviceLogger := logger.Child(bea.String("service", "api"))
requestLogger := serviceLogger.Child(bea.String("request_id", "req-42"))

err := requestLogger.Info("Requisição concluída", bea.String("user_id", "123"))
```

Para chaves duplicadas, a precedência é: campos do pai, campos do child e campos enviados na chamada individual de log.

## Manipulação direta

Use `Handler` quando você já possui um valor `bea.Data` completo:

```go
err := logger.Handler(bea.Data{
	Level:     bea.Info,
	Message:   "Tarefa concluída",
	Timestamp: time.Now().UTC(),
	Context:   map[string]any{"job_id": "123"},
})
```

Use `HandlerContext(ctx, data)` quando a operação já possuir um contexto.

Consulte o programa executável em [`../examples/examples.go`](../examples/examples.go) para ver exemplos completos.
