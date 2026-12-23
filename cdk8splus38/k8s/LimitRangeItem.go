package k8s


// LimitRangeItem defines a min/max usage limit for any resource that matches on kind.
type LimitRangeItem struct {
	// type of resource that this limit applies to.
	Type *string `field:"required" json:"type" yaml:"type"`
	// default specifies resource limit values by resource name.
	//
	// These are applied to containers which do not specify their own limits for those resources.
	Default *map[string]Quantity `field:"optional" json:"default" yaml:"default"`
	// defaultRequest specifies resource request values by resource name.
	//
	// These are applied to containers which do not specify their own requests for those resources.
	DefaultRequest *map[string]Quantity `field:"optional" json:"defaultRequest" yaml:"defaultRequest"`
	// max usage constraints on this kind by resource name.
	Max *map[string]Quantity `field:"optional" json:"max" yaml:"max"`
	// maxLimitRequestRatio if specified, the named resource must have a request and limit that are both non-zero where limit divided by request is less than or equal to the enumerated value;
	//
	// this represents the max burst for the named resource.
	MaxLimitRequestRatio *map[string]Quantity `field:"optional" json:"maxLimitRequestRatio" yaml:"maxLimitRequestRatio"`
	// min usage constraints on this kind by resource name.
	Min *map[string]Quantity `field:"optional" json:"min" yaml:"min"`
}

