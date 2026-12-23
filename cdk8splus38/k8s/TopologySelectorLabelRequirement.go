package k8s


// A topology selector requirement is a selector that matches given label.
//
// This is an alpha feature and may change in the future.
type TopologySelectorLabelRequirement struct {
	// key is the label key that the selector applies to.
	Key *string `field:"required" json:"key" yaml:"key"`
	// values is an array of string values.
	//
	// One value must match the label to be selected. Each entry in values is ORed.
	Values *[]*string `field:"required" json:"values" yaml:"values"`
}

