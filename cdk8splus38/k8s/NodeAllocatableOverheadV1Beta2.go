package k8s


// NodeAllocatableOverhead defines auxiliary resource overheads incurred when allocating a device.
//
// Overheads can be specified as a fixed cost per pod referencing the claim, a variable cost per container reference, or both. The scheduler records the overhead in the pod's `status.extraNodeAllocatableResources`, as described for perContainer.
type NodeAllocatableOverheadV1Beta2 struct {
	// perContainer is applied per container reference to the claim.
	//
	// This models overhead scaling linearly with the number of containers actively using the device. When both PerPod and PerContainer are specified, the total overhead allocated for each pod referencing the claim is computed as: Quantity = PerPod + (PerContainer * NumReferences) The scheduler records this overhead in the pod's `status.extraNodeAllocatableResources`: - The pod level entry (requests and limits) gets PerPod + (PerContainer * NumReferences).
	// PerContainer of a non-restartable init container counts towards the pod's peak resource
	// calculation (see Pod `spec.initContainers`), not for the pod's entire duration.
	// - The container entry of each referencing container gets PerContainer in its requests,
	// and PerPod + PerContainer in its limits.
	// This allows any single container to use the pod level overhead, while the pod level entry caps the total usage to account for PerPod exactly once.
	PerContainer Quantity `field:"optional" json:"perContainer" yaml:"perContainer"`
	// perPod is overhead applied once per pod referencing the claim on this node.
	//
	// This is a flat overhead incurred for every pod referencing the claim.
	PerPod Quantity `field:"optional" json:"perPod" yaml:"perPod"`
}

