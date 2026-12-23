package k8s


// Selects a key from a ConfigMap.
type ConfigMapKeySelector struct {
	// key is the key to select from the ConfigMap's Data field.
	//
	// Keys in the BinaryData field are not currently propagated to container env vars.
	Key *string `field:"required" json:"key" yaml:"key"`
	// name of the referent.
	//
	// This field is effectively required, but due to backwards compatibility is allowed to be empty. Instances of this type with an empty value here are almost certainly wrong. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
	Name *string `field:"optional" json:"name" yaml:"name"`
	// optional specifies whether the ConfigMap or its key must be defined.
	Optional *bool `field:"optional" json:"optional" yaml:"optional"`
}

