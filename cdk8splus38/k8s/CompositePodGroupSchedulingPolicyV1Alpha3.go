package k8s


// CompositePodGroupSchedulingPolicy defines the scheduling configuration for a CompositePodGroup.
//
// Exactly one policy must be set. The policy is chosen at creation time by setting either the Basic or Gang field. The CompositePodGroup may not change policy after creation. Fields within chosen policy may be updated after creation when their individual fields allow it.
type CompositePodGroupSchedulingPolicyV1Alpha3 struct {
	// basic specifies that the groups of this composite group should be scheduled independently.
	//
	// Setting this field at group creation time opts this group to basic scheduling; this field cannot be changed afterward.
	Basic interface{} `field:"optional" json:"basic" yaml:"basic"`
	// gang specifies that the groups of this composite group should be scheduled using all-or-nothing semantics.
	//
	// Setting this field at group creation time opts this group to gang scheduling; this field cannot be set or unset afterward. The minGroupCount field within Gang scheduling policy remains mutable after group creation.
	Gang *CompositeGangSchedulingPolicyV1Alpha3 `field:"optional" json:"gang" yaml:"gang"`
}

