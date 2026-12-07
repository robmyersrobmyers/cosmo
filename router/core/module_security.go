package core

import "github.com/wundergraph/cosmo/router/pkg/config"

// ModuleSecurityConfiguration is an immutable view of the router security
// configuration exposed to custom modules. The underlying configuration is
// copied when ModuleContext is created and cannot be mutated through this API.
type ModuleSecurityConfiguration struct {
	security config.SecurityConfiguration
}

// ModuleBlockOperationConfiguration is a read-only view of a block-operation policy.
type ModuleBlockOperationConfiguration struct {
	configuration config.BlockOperationConfiguration
}

// Enabled reports whether the block-operation policy is enabled.
func (c ModuleBlockOperationConfiguration) Enabled() bool { return c.configuration.Enabled }

// Condition returns the optional operation condition.
func (c ModuleBlockOperationConfiguration) Condition() string { return c.configuration.Condition }

// ModuleComplexityCalculationCache is a read-only view of the complexity calculation cache.
type ModuleComplexityCalculationCache struct {
	configuration *config.ComplexityCalculationCache
}

// Enabled reports whether the complexity calculation cache is enabled.
func (c ModuleComplexityCalculationCache) Enabled() bool {
	return c.configuration != nil && c.configuration.Enabled
}

// CacheSize returns the configured complexity calculation cache size.
func (c ModuleComplexityCalculationCache) CacheSize() int64 {
	if c.configuration == nil {
		return 0
	}
	return c.configuration.CacheSize
}

// ModuleComplexityLimitsMode describes how complexity limits behave.
type ModuleComplexityLimitsMode string

const (
	ModuleComplexityLimitsModeUnset   ModuleComplexityLimitsMode = ""
	ModuleComplexityLimitsModeMeasure ModuleComplexityLimitsMode = "measure"
	ModuleComplexityLimitsModeEnforce ModuleComplexityLimitsMode = "enforce"
)

// ModuleComplexityLimits is a read-only view of complexity limits.
type ModuleComplexityLimits struct {
	configuration *config.ComplexityLimits
}

// Mode returns the complexity-limit mode.
func (c ModuleComplexityLimits) Mode() ModuleComplexityLimitsMode {
	if c.configuration == nil {
		return ModuleComplexityLimitsModeUnset
	}
	return ModuleComplexityLimitsMode(c.configuration.Mode)
}

// Depth returns the depth limit and whether it is configured.
func (c ModuleComplexityLimits) Depth() (ModuleComplexityLimit, bool) {
	if c.configuration == nil || c.configuration.Depth == nil {
		return ModuleComplexityLimit{}, false
	}
	return ModuleComplexityLimit{configuration: c.configuration.Depth}, true
}

// TotalFields returns the total-fields limit and whether it is configured.
func (c ModuleComplexityLimits) TotalFields() (ModuleComplexityLimit, bool) {
	if c.configuration == nil || c.configuration.TotalFields == nil {
		return ModuleComplexityLimit{}, false
	}
	return ModuleComplexityLimit{configuration: c.configuration.TotalFields}, true
}

// RootFields returns the root-fields limit and whether it is configured.
func (c ModuleComplexityLimits) RootFields() (ModuleComplexityLimit, bool) {
	if c.configuration == nil || c.configuration.RootFields == nil {
		return ModuleComplexityLimit{}, false
	}
	return ModuleComplexityLimit{configuration: c.configuration.RootFields}, true
}

// RootFieldAliases returns the root-field-aliases limit and whether it is configured.
func (c ModuleComplexityLimits) RootFieldAliases() (ModuleComplexityLimit, bool) {
	if c.configuration == nil || c.configuration.RootFieldAliases == nil {
		return ModuleComplexityLimit{}, false
	}
	return ModuleComplexityLimit{configuration: c.configuration.RootFieldAliases}, true
}

// IgnoreIntrospection reports whether introspection queries are exempted.
func (c ModuleComplexityLimits) IgnoreIntrospection() bool {
	return c.configuration != nil && c.configuration.IgnoreIntrospection
}

// ModuleComplexityLimit is a read-only view of one complexity limit.
type ModuleComplexityLimit struct {
	configuration *config.ComplexityLimit
}

// Enabled reports whether this complexity limit is enabled.
func (c ModuleComplexityLimit) Enabled() bool {
	return c.configuration != nil && c.configuration.Enabled
}

// Limit returns the configured complexity limit.
func (c ModuleComplexityLimit) Limit() int {
	if c.configuration == nil {
		return 0
	}
	return c.configuration.Limit
}

// IgnorePersistedOperations reports whether persisted operations are exempted.
func (c ModuleComplexityLimit) IgnorePersistedOperations() bool {
	return c.configuration != nil && c.configuration.IgnorePersistedOperations
}

// ModuleCostControlMode describes how cost control behaves.
type ModuleCostControlMode string

const (
	ModuleCostControlModeMeasure ModuleCostControlMode = "measure"
	ModuleCostControlModeEnforce ModuleCostControlMode = "enforce"
)

// ModuleCostControl is a read-only view of cost-control settings.
type ModuleCostControl struct {
	configuration *config.CostControl
}

// Enabled reports whether cost control is enabled.
func (c ModuleCostControl) Enabled() bool { return c.configuration != nil && c.configuration.Enabled }

// Mode returns the cost-control mode.
func (c ModuleCostControl) Mode() ModuleCostControlMode {
	if c.configuration == nil {
		return ""
	}
	return ModuleCostControlMode(c.configuration.Mode)
}

// MaxEstimatedLimit returns the maximum estimated cost.
func (c ModuleCostControl) MaxEstimatedLimit() int {
	if c.configuration == nil {
		return 0
	}
	return c.configuration.MaxEstimatedLimit
}

// EstimatedListSize returns the default estimated list size.
func (c ModuleCostControl) EstimatedListSize() int {
	if c.configuration == nil {
		return 0
	}
	return c.configuration.EstimatedListSize
}

// ExposeHeaders reports whether cost headers are exposed.
func (c ModuleCostControl) ExposeHeaders() bool {
	return c.configuration != nil && c.configuration.ExposeHeaders
}

// IgnoreImplementingTypeWeights reports whether implementing-type weights are ignored.
func (c ModuleCostControl) IgnoreImplementingTypeWeights() bool {
	return c.configuration != nil && c.configuration.IgnoreImplementingTypeWeights
}

// ModuleQueryDepthConfiguration is a read-only view of legacy query-depth settings.
type ModuleQueryDepthConfiguration struct {
	configuration *config.QueryDepthConfiguration
}

// Enabled reports whether the legacy query-depth limit is enabled.
func (c ModuleQueryDepthConfiguration) Enabled() bool {
	return c.configuration != nil && c.configuration.Enabled
}

// Limit returns the legacy query-depth limit.
func (c ModuleQueryDepthConfiguration) Limit() int {
	if c.configuration == nil {
		return 0
	}
	return c.configuration.Limit
}

// CacheSize returns the legacy query-depth cache size.
func (c ModuleQueryDepthConfiguration) CacheSize() int64 {
	if c.configuration == nil {
		return 0
	}
	return c.configuration.CacheSize
}

// IgnorePersistedOperations reports whether persisted operations are exempted.
func (c ModuleQueryDepthConfiguration) IgnorePersistedOperations() bool {
	return c.configuration != nil && c.configuration.IgnorePersistedOperations
}

// ModuleParserLimitsConfiguration is a read-only view of parser limits.
type ModuleParserLimitsConfiguration struct {
	configuration config.ParserLimitsConfiguration
}

// ApproximateDepthLimit returns the parser's approximate depth limit.
func (c ModuleParserLimitsConfiguration) ApproximateDepthLimit() int {
	return c.configuration.ApproximateDepthLimit
}

// TotalFieldsLimit returns the parser's total-fields limit.
func (c ModuleParserLimitsConfiguration) TotalFieldsLimit() int {
	return c.configuration.TotalFieldsLimit
}

// ModuleNormalizationLimits is a read-only view of normalization limits.
type ModuleNormalizationLimits struct {
	configuration config.NormalizationLimits
}

// MaxSelections returns the normalization selection limit.
func (c ModuleNormalizationLimits) MaxSelections() int { return c.configuration.MaxSelections }

// BlockMutations returns the mutation-blocking policy.
func (c ModuleSecurityConfiguration) BlockMutations() ModuleBlockOperationConfiguration {
	return ModuleBlockOperationConfiguration{configuration: c.security.BlockMutations}
}

// BlockSubscriptions returns the subscription-blocking policy.
func (c ModuleSecurityConfiguration) BlockSubscriptions() ModuleBlockOperationConfiguration {
	return ModuleBlockOperationConfiguration{configuration: c.security.BlockSubscriptions}
}

// BlockNonPersistedOperations returns the non-persisted-operation policy.
func (c ModuleSecurityConfiguration) BlockNonPersistedOperations() ModuleBlockOperationConfiguration {
	return ModuleBlockOperationConfiguration{configuration: c.security.BlockNonPersistedOperations}
}

// BlockPersistedOperations returns the persisted-operation policy.
func (c ModuleSecurityConfiguration) BlockPersistedOperations() ModuleBlockOperationConfiguration {
	return ModuleBlockOperationConfiguration{configuration: c.security.BlockPersistedOperations}
}

// ComplexityCalculationCache returns the complexity calculation cache and whether it is configured.
func (c ModuleSecurityConfiguration) ComplexityCalculationCache() (ModuleComplexityCalculationCache, bool) {
	if c.security.ComplexityCalculationCache == nil {
		return ModuleComplexityCalculationCache{}, false
	}
	return ModuleComplexityCalculationCache{configuration: c.security.ComplexityCalculationCache}, true
}

// ComplexityLimits returns the complexity limits and whether they are configured.
func (c ModuleSecurityConfiguration) ComplexityLimits() (ModuleComplexityLimits, bool) {
	if c.security.ComplexityLimits == nil {
		return ModuleComplexityLimits{}, false
	}
	return ModuleComplexityLimits{configuration: c.security.ComplexityLimits}, true
}

// CostControl returns cost-control settings and whether they are configured.
func (c ModuleSecurityConfiguration) CostControl() (ModuleCostControl, bool) {
	if c.security.CostControl == nil {
		return ModuleCostControl{}, false
	}
	return ModuleCostControl{configuration: c.security.CostControl}, true
}

// DepthLimit returns legacy query-depth settings and whether they are configured.
func (c ModuleSecurityConfiguration) DepthLimit() (ModuleQueryDepthConfiguration, bool) {
	if c.security.DepthLimit == nil {
		return ModuleQueryDepthConfiguration{}, false
	}
	return ModuleQueryDepthConfiguration{configuration: c.security.DepthLimit}, true
}

// ParserLimits returns parser limits.
func (c ModuleSecurityConfiguration) ParserLimits() ModuleParserLimitsConfiguration {
	return ModuleParserLimitsConfiguration{configuration: c.security.ParserLimits}
}

// NormalizationLimits returns normalization limits.
func (c ModuleSecurityConfiguration) NormalizationLimits() ModuleNormalizationLimits {
	return ModuleNormalizationLimits{configuration: c.security.NormalizationLimits}
}

// OperationNameLengthLimit returns the maximum operation-name length, or zero when disabled.
func (c ModuleSecurityConfiguration) OperationNameLengthLimit() int {
	return c.security.OperationNameLengthLimit
}

func newModuleSecurityConfiguration(source config.SecurityConfiguration) ModuleSecurityConfiguration {
	return ModuleSecurityConfiguration{security: cloneSecurityConfiguration(source)}
}

func cloneSecurityConfiguration(source config.SecurityConfiguration) config.SecurityConfiguration {
	clone := source
	clone.ComplexityCalculationCache = cloneComplexityCalculationCache(source.ComplexityCalculationCache)
	clone.ComplexityLimits = cloneComplexityLimits(source.ComplexityLimits)
	clone.CostControl = cloneCostControl(source.CostControl)
	clone.DepthLimit = cloneQueryDepthConfiguration(source.DepthLimit)
	return clone
}

func cloneComplexityCalculationCache(source *config.ComplexityCalculationCache) *config.ComplexityCalculationCache {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}

func cloneComplexityLimits(source *config.ComplexityLimits) *config.ComplexityLimits {
	if source == nil {
		return nil
	}
	clone := *source
	clone.Depth = cloneComplexityLimit(source.Depth)
	clone.TotalFields = cloneComplexityLimit(source.TotalFields)
	clone.RootFields = cloneComplexityLimit(source.RootFields)
	clone.RootFieldAliases = cloneComplexityLimit(source.RootFieldAliases)
	return &clone
}

func cloneComplexityLimit(source *config.ComplexityLimit) *config.ComplexityLimit {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}

func cloneCostControl(source *config.CostControl) *config.CostControl {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}

func cloneQueryDepthConfiguration(source *config.QueryDepthConfiguration) *config.QueryDepthConfiguration {
	if source == nil {
		return nil
	}
	clone := *source
	return &clone
}
