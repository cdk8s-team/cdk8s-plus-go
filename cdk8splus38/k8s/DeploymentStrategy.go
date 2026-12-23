package k8s


// DeploymentStrategy describes how to replace existing pods with new ones.
type DeploymentStrategy struct {
	// rollingUpdate config params.
	//
	// Present only if type = RollingUpdate.
	RollingUpdate *RollingUpdateDeployment `field:"optional" json:"rollingUpdate" yaml:"rollingUpdate"`
	// type of deployment.
	//
	// Can be "Recreate" or "RollingUpdate". Default is RollingUpdate.
	// Default: RollingUpdate.
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

