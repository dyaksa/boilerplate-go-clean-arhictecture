package main

import (
	"testing"

	"go.uber.org/fx"
)

func TestAppDependencyGraph(t *testing.T) {
	if err := fx.ValidateApp(appOptions()...); err != nil {
		t.Fatalf("invalid dependency graph: %v", err)
	}
}
