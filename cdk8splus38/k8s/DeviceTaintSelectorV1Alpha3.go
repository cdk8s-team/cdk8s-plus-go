package k8s


// DeviceTaintSelector defines which device(s) a DeviceTaintRule applies to.
//
// The empty selector matches all devices. Without a selector, no devices are matched.
type DeviceTaintSelectorV1Alpha3 struct {
	// all explicitly selects every device from every driver in the cluster when set to true.
	//
	// It must not be combined with driver, pool, or device: those must all be unset when all is true.
	//
	// Leaving driver, pool, and device all unset also selects every device, for historical reasons, but doing so without setting all is deprecated and may be rejected in a future release. Set all explicitly instead.
	All *bool `field:"optional" json:"all" yaml:"all"`
	// device is the name of the device.
	//
	// If device is set, only devices with that name are selected. This field corresponds to slice.spec.devices[].name.
	//
	// Setting also driver and pool may be required to avoid ambiguity, but is not required.
	Device *string `field:"optional" json:"device" yaml:"device"`
	// driver is the driver name.
	//
	// If driver is set, only devices from that driver are selected. This fields corresponds to slice.spec.driver.
	Driver *string `field:"optional" json:"driver" yaml:"driver"`
	// pool is the pool name. If pool is set, only devices in that pool are selected.
	//
	// Also setting the driver name may be useful to avoid ambiguity when different drivers use the same pool name, but this is not required because selecting pools from different drivers may also be useful, for example when drivers with node-local devices use the node name as their pool name.
	Pool *string `field:"optional" json:"pool" yaml:"pool"`
}

