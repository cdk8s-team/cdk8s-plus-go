package k8s


// HTTPHeader describes a custom header to be used in HTTP probes.
type HttpHeader struct {
	// name is the header field name.
	//
	// This will be canonicalized upon output, so case-variant names will be understood as the same header.
	Name *string `field:"required" json:"name" yaml:"name"`
	// value is the header field value.
	Value *string `field:"required" json:"value" yaml:"value"`
}

