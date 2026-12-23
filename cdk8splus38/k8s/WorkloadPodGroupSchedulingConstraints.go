package k8s


// WorkloadPodGroupSchedulingConstraints defines leaf-level scheduling constraints, such as topology.
type WorkloadPodGroupSchedulingConstraints struct {
	// topology specifies desired topological placements for all pods within the pod group.
	//
	// If unset, no topology placement is requested.
	Topology *[]*WorkloadTopologyConstraint `field:"optional" json:"topology" yaml:"topology"`
}

