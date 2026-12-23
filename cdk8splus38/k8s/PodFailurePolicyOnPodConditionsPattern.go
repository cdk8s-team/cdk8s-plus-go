package k8s


// PodFailurePolicyOnPodConditionsPattern describes a pattern for matching an actual pod condition type.
type PodFailurePolicyOnPodConditionsPattern struct {
	// type specifies the required Pod condition type.
	//
	// To match a pod condition it is required that specified type equals the pod condition type.
	Type *string `field:"required" json:"type" yaml:"type"`
	// status specifies the required Pod condition status.
	//
	// To match a pod condition it is required that the specified status equals the pod condition status. Defaults to True.
	// Default: True.
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

