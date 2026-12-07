package core

import (
	"testing"

	"github.com/wundergraph/cosmo/router/pkg/config"
)

func TestNewModuleSecurityConfigurationCopiesNestedSettings(t *testing.T) {
	t.Parallel()

	source := config.SecurityConfiguration{
		BlockPersistedOperations: config.BlockOperationConfiguration{Enabled: true, Condition: "x"},
		ComplexityLimits: &config.ComplexityLimits{
			Mode:  config.ComplexityLimitsModeEnforce,
			Depth: &config.ComplexityLimit{Enabled: true, Limit: 10, IgnorePersistedOperations: false},
		},
		CostControl: &config.CostControl{Enabled: true, MaxEstimatedLimit: 100, EstimatedListSize: 10},
		DepthLimit:  &config.QueryDepthConfiguration{Enabled: true, Limit: 10, IgnorePersistedOperations: false},
	}

	got := newModuleSecurityConfiguration(source)
	if !got.BlockPersistedOperations().Enabled() || got.BlockPersistedOperations().Condition() != "x" {
		t.Fatalf("block persisted operations = %+v, want copied settings", got.BlockPersistedOperations())
	}
	limits, ok := got.ComplexityLimits()
	if !ok {
		t.Fatal("ComplexityLimits() ok = false, want true")
	}
	depth, ok := limits.Depth()
	if !ok || depth.Limit() != 10 {
		t.Fatalf("complexity depth = (%+v, %t), want limit 10", depth, ok)
	}
	cost, ok := got.CostControl()
	if !ok || cost.MaxEstimatedLimit() != 100 {
		t.Fatalf("cost control = (%+v, %t), want max estimated limit 100", cost, ok)
	}

	source.BlockPersistedOperations.Enabled = false
	source.ComplexityLimits.Depth.Limit = 1
	source.CostControl.MaxEstimatedLimit = 1
	source.DepthLimit.Limit = 1
	depth, _ = limits.Depth()
	cost, _ = got.CostControl()
	legacyDepth, _ := got.DepthLimit()
	if !got.BlockPersistedOperations().Enabled() || depth.Limit() != 10 || cost.MaxEstimatedLimit() != 100 || legacyDepth.Limit() != 10 {
		t.Fatal("module security snapshot changed when source configuration changed")
	}
}

func TestNewModuleSecurityConfigurationPreservesNilPointers(t *testing.T) {
	t.Parallel()

	got := newModuleSecurityConfiguration(config.SecurityConfiguration{})
	if _, ok := got.ComplexityCalculationCache(); ok {
		t.Fatal("ComplexityCalculationCache() ok = true, want false")
	}
	if _, ok := got.ComplexityLimits(); ok {
		t.Fatal("ComplexityLimits() ok = true, want false")
	}
	if _, ok := got.CostControl(); ok {
		t.Fatal("CostControl() ok = true, want false")
	}
	if _, ok := got.DepthLimit(); ok {
		t.Fatal("DepthLimit() ok = true, want false")
	}
}
