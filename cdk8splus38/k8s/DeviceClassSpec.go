package k8s


// DeviceClassSpec is used in a [DeviceClass] to define what can be allocated and how to configure it.
type DeviceClassSpec struct {
	// config defines configuration parameters that apply to each device that is claimed via this class.
	//
	// Some classses may potentially be satisfied by multiple drivers, so each instance of a vendor configuration applies to exactly one driver.
	//
	// They are passed to the driver, but are not considered while allocating the claim.
	Config *[]*DeviceClassConfiguration `field:"optional" json:"config" yaml:"config"`
	// extendedResourceName is the extended resource name for the devices of this class.
	//
	// The devices of this class can be used to satisfy a pod's extended resource requests. It has the same format as the name of a pod's extended resource. It should be unique among all the device classes in a cluster. If two device classes have the same name, then the class created later is picked to satisfy a pod's extended resource requests. If two classes are created at the same time, then the name of the class lexicographically sorted first is picked.
	ExtendedResourceName *string `field:"optional" json:"extendedResourceName" yaml:"extendedResourceName"`
	// extendedResourceRequest defines how the scheduler populates the device request of each ResourceClaim it synthesizes to satisfy the extended resource of this class.
	//
	// This is an alpha field and requires enabling the DRAExtendedResourceCapacity feature gate, which depends on DRAConsumableCapacity.
	ExtendedResourceRequest *ExtendedResourceRequest `field:"optional" json:"extendedResourceRequest" yaml:"extendedResourceRequest"`
	// selectors is the list of device selectors.
	//
	// Each selector must be satisfied by a device which is claimed via this class.
	Selectors *[]*DeviceSelector `field:"optional" json:"selectors" yaml:"selectors"`
}

