//go:build no_runtime_type_checking

package k8s

// Building without runtime type checking enabled, so all the below just return nil

func validateKubeCompositePodGroupListV1Beta1_IsApiObjectParameters(o interface{}) error {
	return nil
}

func validateKubeCompositePodGroupListV1Beta1_IsConstructParameters(x interface{}) error {
	return nil
}

func validateKubeCompositePodGroupListV1Beta1_ManifestParameters(props *KubeCompositePodGroupListV1Beta1Props) error {
	return nil
}

func validateKubeCompositePodGroupListV1Beta1_OfParameters(c constructs.IConstruct) error {
	return nil
}

func validateNewKubeCompositePodGroupListV1Beta1Parameters(scope constructs.Construct, id *string, props *KubeCompositePodGroupListV1Beta1Props) error {
	return nil
}

