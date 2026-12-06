package layerrule

type Layer string

const (
	LayerRoot       Layer = "root"
	LayerDomain     Layer = "domain"
	LayerCore       Layer = "core"
	LayerEngine     Layer = "engine"
	LayerAdapter    Layer = "adapter"
	LayerApp        Layer = "app"
	LayerRepository Layer = "repository"
	LayerFlow       Layer = "flow"
	LayerUsecase    Layer = "usecase"
	LayerAccess     Layer = "access"
	LayerModel      Layer = "model"
	LayerAPI        Layer = "api"
	LayerCommand    Layer = "command"
	LayerOutside    Layer = "outside"
	LayerOther      Layer = "other"
)
