package k8s


// DeviceTaintRule adds one taint to all devices which match the selector.
//
// This has the same effect as if the taint was specified directly in the ResourceSlice by the DRA driver.
type KubeDeviceTaintRuleProps struct {
	// spec specifies the selector and one taint.
	//
	// Changing the spec automatically increments the metadata.generation number.
	Spec *DeviceTaintRuleSpec `field:"required" json:"spec" yaml:"spec"`
	// metadata is the standard object's metadata.
	Metadata *ObjectMeta `field:"optional" json:"metadata" yaml:"metadata"`
}

