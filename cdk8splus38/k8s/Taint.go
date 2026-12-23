package k8s

import (
	"time"
)

// The node this Taint is attached to has the "effect" on any pod that does not tolerate the Taint.
type Taint struct {
	// effect is the effect of the taint on pods that do not tolerate the taint.
	//
	// Required. Valid effects are NoSchedule, PreferNoSchedule and NoExecute.
	Effect *string `field:"required" json:"effect" yaml:"effect"`
	// key is the taint key to be applied to a node.
	//
	// Required. The taint key to be applied to a node.
	Key *string `field:"required" json:"key" yaml:"key"`
	// timeAdded represents the time at which the taint was added.
	TimeAdded *time.Time `field:"optional" json:"timeAdded" yaml:"timeAdded"`
	// value is the taint value corresponding to the taint key.
	Value *string `field:"optional" json:"value" yaml:"value"`
}

