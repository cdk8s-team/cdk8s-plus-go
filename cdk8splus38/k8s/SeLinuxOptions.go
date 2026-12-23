package k8s


// SELinuxOptions are the labels to be applied to the container.
type SeLinuxOptions struct {
	// level is SELinux level label that applies to the container.
	Level *string `field:"optional" json:"level" yaml:"level"`
	// role is a SELinux role label that applies to the container.
	Role *string `field:"optional" json:"role" yaml:"role"`
	// type is a SELinux type label that applies to the container.
	Type *string `field:"optional" json:"type" yaml:"type"`
	// user is a SELinux user label that applies to the container.
	User *string `field:"optional" json:"user" yaml:"user"`
}

