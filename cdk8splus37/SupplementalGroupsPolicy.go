package cdk8splus37


// Defines how supplemental groups of the first container processes are calculated.
type SupplementalGroupsPolicy string

const (
	// The group memberships defined in `/etc/group` of the container image for the container's primary user are merged with `fsGroup` and `supplementalGroups`.
	SupplementalGroupsPolicy_MERGE SupplementalGroupsPolicy = "MERGE"
	// Only the group IDs specified in `fsGroup`, `supplementalGroups` and `group` are attached as supplementary groups, ignoring any group memberships defined in the container image.
	SupplementalGroupsPolicy_STRICT SupplementalGroupsPolicy = "STRICT"
)

