package k8s


// Binding assigns a pod to a node.
type KubeBindingProps struct {
	// target is the node that you want to bind the pod to.
	Target *ObjectReference `field:"required" json:"target" yaml:"target"`
	// metadata is the standard object's metadata.
	//
	// More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#metadata
	Metadata *ObjectMeta `field:"optional" json:"metadata" yaml:"metadata"`
}

