package k8s


// Counter describes a quantity that is available in a counter set.
type CounterV1Beta2 struct {
	// value defines how much of a certain device counter is available.
	Value Quantity `field:"required" json:"value" yaml:"value"`
	// consumptionPolicy defines how devices consume this counter.
	//
	// The consumed amount is rounded up according to the policy and must satisfy its limits.
	//
	// If unset, devices can consume any amount up to the available counter value. If and only if the required amount is unspecified, then the policy default is used (if set) or the full counter value (if not set).
	//
	// Fixed consumption of already allocated devices is resolved using the current policy and counted even if it violates the policy's limits.
	ConsumptionPolicy *CapacityRequestPolicyV1Beta2 `field:"optional" json:"consumptionPolicy" yaml:"consumptionPolicy"`
}

