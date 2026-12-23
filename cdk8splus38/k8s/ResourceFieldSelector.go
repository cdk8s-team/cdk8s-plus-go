package k8s


// ResourceFieldSelector represents container resources (cpu, memory) and their output format.
type ResourceFieldSelector struct {
	// resource is the resource to select.
	Resource *string `field:"required" json:"resource" yaml:"resource"`
	// containerName is the name of the container: required for volumes, optional for env vars.
	ContainerName *string `field:"optional" json:"containerName" yaml:"containerName"`
	// divisor optionally indicates how the resource from the container should be scaled.
	//
	// If unset or 0, the resource is not scaled (divisor is treated as 1).
	Divisor Quantity `field:"optional" json:"divisor" yaml:"divisor"`
}

