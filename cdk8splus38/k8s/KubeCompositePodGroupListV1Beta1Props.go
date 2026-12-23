package k8s


// CompositePodGroupList contains a list of CompositePodGroup resources.
type KubeCompositePodGroupListV1Beta1Props struct {
	// Items is the list of CompositePodGroups.
	Items *[]*KubeCompositePodGroupV1Beta1Props `field:"required" json:"items" yaml:"items"`
	// Standard list metadata.
	Metadata *ListMeta `field:"optional" json:"metadata" yaml:"metadata"`
}

