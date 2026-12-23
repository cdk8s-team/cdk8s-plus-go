package k8s


// CounterRequirement describes how much of a counter a device consumes.
type CounterRequirementV1Beta2 struct {
	// value defines the statically consumed amount.
	//
	// Exactly one of value or valueFrom must be specified.
	Value Quantity `field:"optional" json:"value" yaml:"value"`
	// valueFrom looks up the requested capacity value in a ResourceClaim via the capacity name.
	//
	// That value is then consumed from the counter instead of using a static value defined by the driver.
	//
	// Exactly one of value or valueFrom must be specified.
	ValueFrom *CounterValueFromV1Beta2 `field:"optional" json:"valueFrom" yaml:"valueFrom"`
}

