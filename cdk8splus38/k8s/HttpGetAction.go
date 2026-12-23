package k8s


// HTTPGetAction describes an action based on HTTP Get requests.
type HttpGetAction struct {
	// port is the name or number of the port to access on the container.
	//
	// Number must be in the range 1 to 65535. Name must be an IANA_SVC_NAME.
	Port IntOrString `field:"required" json:"port" yaml:"port"`
	// host is the host name to connect to, defaults to the pod IP.
	//
	// You probably want to set "Host" in httpHeaders instead.
	Host *string `field:"optional" json:"host" yaml:"host"`
	// httpHeaders are the custom headers to set in the request.
	//
	// HTTP allows repeated headers.
	HttpHeaders *[]*HttpHeader `field:"optional" json:"httpHeaders" yaml:"httpHeaders"`
	// path is the path to access on the HTTP server.
	Path *string `field:"optional" json:"path" yaml:"path"`
	// protocol selects the wire protocol for the probe connection.
	//
	// Nil defaults to HTTP/1.1.
	Protocol *string `field:"optional" json:"protocol" yaml:"protocol"`
	// scheme is the scheme to use for connecting to the host.
	//
	// Defaults to HTTP.
	// Default: HTTP.
	//
	Scheme *string `field:"optional" json:"scheme" yaml:"scheme"`
}

