package k8s


// CSINodeSpec holds information about the specification of all CSI drivers installed on a node.
type CsiNodeSpec struct {
	// driverRegistrations lists CSI drivers on this node whose topology and volume attachment limit are reported by the CSI controller instead of the node.
	//
	// kubelet adds an entry with the node ID returned by the driver's NodeGetInfo call, and external-attacher then adds the driver to drivers using ControllerGetNodeInfo. An entry's nodeID must match the nodeID of the drivers entry with the same name, if one exists. This is an alpha field and requires enabling the CSIControllerGetNodeInfo feature gate.
	DriverRegistrations *[]*CsiNodeDriverRegistration `field:"optional" json:"driverRegistrations" yaml:"driverRegistrations"`
	// drivers is a list of information of all CSI Drivers existing on a node.
	//
	// If all drivers in the list are uninstalled, this can become empty. A driver in driverRegistrations may be missing from this list until external-attacher adds it.
	Drivers *[]*CsiNodeDriver `field:"optional" json:"drivers" yaml:"drivers"`
}

