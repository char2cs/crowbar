module "example.com/block"

require example.com/x v1.0.0

replace (
	example.com/x v1.0.0 => ../x
	example.com/y => example.com/z v1.2.0
)

replace example.com/w => ./vendored/w
