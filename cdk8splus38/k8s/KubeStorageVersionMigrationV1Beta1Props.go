package k8s


// StorageVersionMigration represents a migration of stored data to the latest storage version.
type KubeStorageVersionMigrationV1Beta1Props struct {
	// spec is the specification of the migration.
	Spec *StorageVersionMigrationSpecV1Beta1 `field:"required" json:"spec" yaml:"spec"`
	// metadata is the standard object metadata.
	//
	// More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#metadata
	Metadata *ObjectMeta `field:"optional" json:"metadata" yaml:"metadata"`
}

