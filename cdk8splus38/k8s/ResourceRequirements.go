package k8s


// ResourceRequirements describes the compute resource requirements.
type ResourceRequirements struct {
	// claims lists the names of resources, defined in spec.resourceClaims, that are used by this container.
	//
	// This field is immutable. It can only be set for containers.
	Claims *[]*ResourceClaim `field:"optional" json:"claims" yaml:"claims"`
	// limits describes the maximum amount of compute resources allowed.
	//
	// For kubelet cgroup enforcement: - cpu and memory: a limit of 0 is treated the same as an unspecified limit. If
	// neither the container nor the pod specifies a limit, the resource is not limited.
	// - hugepages: an unspecified limit is treated the same as a limit of 0. More details: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
	Limits *map[string]Quantity `field:"optional" json:"limits" yaml:"limits"`
	// requests describes the minimum amount of compute resources required.
	//
	// If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. Requests cannot exceed Limits. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
	Requests *map[string]Quantity `field:"optional" json:"requests" yaml:"requests"`
}

