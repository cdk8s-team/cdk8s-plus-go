package cdk8splus38

import (
	"github.com/cdk8s-team/cdk8s-core-go/cdk8s/v2"
)

// Properties for `RoleBinding`.
type RoleBindingProps struct {
	// Metadata that all persisted resources must have, which includes all objects users must create.
	Metadata *cdk8s.ApiObjectMetadata `field:"optional" json:"metadata" yaml:"metadata"`
	// The role to bind to. A RoleBinding can reference a Role or a ClusterRole.
	//
	// Since a RoleBinding can only reference a Role in its own namespace, the
	// namespace of a referenced `Role` is used for the RoleBinding unless
	// `metadata.namespace` is explicitly specified.
	Role IRole `field:"required" json:"role" yaml:"role"`
}

