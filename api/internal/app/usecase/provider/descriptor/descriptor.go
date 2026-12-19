package descriptor

func New(
	descriptors Descriptors,
) Descriptors {
	return &descriptorService{descriptors: descriptors}
}
