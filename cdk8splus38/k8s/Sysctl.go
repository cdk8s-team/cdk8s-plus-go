package k8s


// Sysctl defines a kernel parameter to be set.
type Sysctl struct {
	// name of a property to set.
	Name *string `field:"required" json:"name" yaml:"name"`
	// value of a property to set.
	Value *string `field:"required" json:"value" yaml:"value"`
}

