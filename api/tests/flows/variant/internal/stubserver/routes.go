package stubserver

const (
	RouteEnable  = "enable:"
	RouteDisable = "disable:"
	RouteApprove = "approve:"
)

func ExtensionRoutePrefixes() []string {
	return []string{RouteEnable, RouteDisable, RouteApprove}
}
