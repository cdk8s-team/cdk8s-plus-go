package k8s


// ObjectFieldSelector selects an APIVersioned field of an object.
type ObjectFieldSelector struct {
	// fieldPath is the path of the field to select in the specified API version.
	FieldPath *string `field:"required" json:"fieldPath" yaml:"fieldPath"`
	// apiVersion is the version of the schema the FieldPath is written in terms of, defaults to "v1".
	ApiVersion *string `field:"optional" json:"apiVersion" yaml:"apiVersion"`
}

