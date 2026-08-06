# Uber Fx event logs with Zap

## Conclusion

Yes. Fx ships `fxevent.ZapLogger`; configure it through `fx.WithLogger`, whose argument must be an Fx constructor returning `fxevent.Logger` (optionally with an `error`). The constructor may depend on the application's `*zap.Logger`, so Fx and application logs can share one Zap instance. If the custom logger cannot be built, Fx falls back to its console logger on stderr and records the failure on the app. [Fx `WithLogger` API](https://pkg.go.dev/go.uber.org/fx@v1.24.0#WithLogger), [Fx event package example](https://pkg.go.dev/go.uber.org/fx@v1.24.0/fxevent)

## Recommended configuration

```go
package main

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

func newZapLogger(lc fx.Lifecycle) (*zap.Logger, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(context.Context) error {
			return logger.Sync()
		},
	})
	return logger, nil
}

func newFxEventLogger(logger *zap.Logger) fxevent.Logger {
	return &fxevent.ZapLogger{Logger: logger}
}

func main() {
	fx.New(
		fx.Provide(newZapLogger),
		fx.WithLogger(newFxEventLogger),
	).Run()
}
```

`zap.NewProduction` returns `(*zap.Logger, error)`, emits JSON at Info and above to stderr, includes stack traces at Error and above, and enables sampling; it is therefore directly usable as the basis of an Fx constructor. Zap recommends calling `Sync` before process exit, hence the lifecycle hook above. [Zap production logger](https://pkg.go.dev/go.uber.org/zap@v1.26.0#NewProduction), [production defaults](https://github.com/uber-go/zap/blob/v1.26.0/config.go#L141-L169), [Zap `Sync` guidance](https://github.com/uber-go/zap/blob/v1.26.0/doc.go#L54-L56)

## Levels and filtering

`fxevent.ZapLogger` emits non-error Fx events at Info by default and errors at Error. `UseLogLevel` changes the level assigned to **all non-error Fx events**; it does not change Zap's filtering threshold. For example, setting Fx events to Debug while retaining `zap.NewProduction` suppresses those events because the production core accepts Info and above. Use `UseErrorLevel` separately only if Fx errors must use a different level. [Fx Zap logger source](https://github.com/uber-go/fx/blob/v1.24.0/fxevent/zap.go#L30-L59), [Zap production threshold](https://github.com/uber-go/zap/blob/v1.26.0/config.go#L141-L169)

```go
func newFxEventLogger(logger *zap.Logger) fxevent.Logger {
	fxLogger := &fxevent.ZapLogger{Logger: logger}
	fxLogger.UseLogLevel(zap.DebugLevel) // hides routine Fx events with NewProduction
	return fxLogger
}
```

## Construction and lifecycle caveats

- `fx.New` initializes the application and immediately runs registered `fx.Invoke` functions. When `fx.WithLogger` is present, Fx forces construction of the event logger during `fx.New`, before normal invokes, even though ordinary Fx constructors are lazy. [Fx `New` source](https://github.com/uber-go/fx/blob/v1.24.0/app.go#L419-L422), [logger installation source](https://github.com/uber-go/fx/blob/v1.24.0/module.go#L290-L310)
- Events generated while options/providers/decorators are being installed are buffered, then replayed through the custom logger once it is constructed; the custom logger therefore receives early construction events too. If construction fails, the buffer is flushed through the fallback logger. [Fx buffer source](https://github.com/uber-go/fx/blob/v1.24.0/log.go#L27-L49), [installation/fallback source](https://github.com/uber-go/fx/blob/v1.24.0/module.go#L268-L310)
- `zap.NewNop()` never writes logs or internal errors. Wrapping it in `fxevent.ZapLogger` silences Fx, but `fx.NopLogger` is the smaller direct option when only Fx's own events should be disabled. Fx warns that disabling its logs makes failures harder to debug. Do not provide the same no-op Zap logger to application components unless application logs should also disappear. [Zap `NewNop`](https://pkg.go.dev/go.uber.org/zap@v1.26.0#NewNop), [Fx `NopLogger`](https://pkg.go.dev/go.uber.org/fx@v1.24.0#NopLogger)

## This repository

The repository pins Fx `v1.24.0` and Zap `v1.26.0`. `bootstrap.NewLogger` now provides one `*zap.Logger` together with a Zap-backed implementation of the application's `log.Logger` abstraction, and `fx.WithLogger` routes Fx events through that same instance. Logrus remains only as a transitive dependency of Testcontainers; application code no longer imports or uses it.
