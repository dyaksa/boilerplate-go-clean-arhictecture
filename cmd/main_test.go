package main

import (
	"testing"

	"go.uber.org/fx"
	"go.uber.org/zap"
)

func TestAppDependencyGraph(t *testing.T) {
	if err := fx.ValidateApp(appOptions()...); err != nil {
		t.Fatalf("invalid dependency graph: %v", err)
	}
}

func TestAppProvidesZapLogger(t *testing.T) {
	options := append(appOptions(), fx.Invoke(func(*zap.Logger) {}))
	if err := fx.ValidateApp(options...); err != nil {
		t.Fatalf("zap logger is not available to the application: %v", err)
	}
}
