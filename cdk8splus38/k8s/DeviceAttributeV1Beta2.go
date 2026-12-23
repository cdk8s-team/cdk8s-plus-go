package k8s


// DeviceAttribute must have exactly one field set.
type DeviceAttributeV1Beta2 struct {
	// bool is a true/false value.
	Bool *bool `field:"optional" json:"bool" yaml:"bool"`
	// bools is a non-empty list of true/false values.
	//
	// This is a beta field and requires enabling the DRAListTypeAttributes feature gate (enabled by default).
	Bools *[]*bool `field:"optional" json:"bools" yaml:"bools"`
	// int is a number.
	Int *float64 `field:"optional" json:"int" yaml:"int"`
	// ints is a non-empty list of numbers.
	//
	// This is a beta field and requires enabling the DRAListTypeAttributes feature gate (enabled by default).
	Ints *[]*float64 `field:"optional" json:"ints" yaml:"ints"`
	// string is a string.
	//
	// Must not be longer than 64 characters.
	String *string `field:"optional" json:"string" yaml:"string"`
	// strings is a non-empty list of strings. Each string must not be longer than 64 characters.
	//
	// This is a beta field and requires enabling the DRAListTypeAttributes feature gate (enabled by default).
	Strings *[]*string `field:"optional" json:"strings" yaml:"strings"`
	// version is a semantic version according to semver.org spec 2.0.0. Must not be longer than 64 characters.
	Version *string `field:"optional" json:"version" yaml:"version"`
	// versions is a non-empty list of semantic versions according to semver.org spec 2.0.0. Each version string must not be longer than 64 characters.
	//
	// This is a beta field and requires enabling the DRAListTypeAttributes feature gate (enabled by default).
	Versions *[]*string `field:"optional" json:"versions" yaml:"versions"`
}

