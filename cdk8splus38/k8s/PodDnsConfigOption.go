package k8s


// PodDNSConfigOption defines DNS resolver options of a pod.
type PodDnsConfigOption struct {
	// name is this DNS resolver option's name.
	//
	// Required.
	Name *string `field:"optional" json:"name" yaml:"name"`
	// value is this DNS resolver option's value.
	Value *string `field:"optional" json:"value" yaml:"value"`
}

