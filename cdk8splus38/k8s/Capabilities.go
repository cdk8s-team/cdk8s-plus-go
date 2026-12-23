package k8s


// Adds and removes POSIX capabilities from running containers.
type Capabilities struct {
	// add lists the capabilities to add to the container.
	Add *[]*string `field:"optional" json:"add" yaml:"add"`
	// drop lists the capabilities to remove from the container.
	Drop *[]*string `field:"optional" json:"drop" yaml:"drop"`
}

