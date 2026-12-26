package place

import (
	"path"
	"slices"
	"strings"
)

const (
	internalDir     = "internal"
	InternalPrefix  = internalDir + "/"
	StageMarker     = "/" + internalDir + "/"
	PortDir         = "port"
	appDir          = "app"
	commandDir      = "cmd"
	Separator       = "/"
	modelStage      = StageMarker + "model"
	minEngineDepth  = 2
	workbenchEngine = "workbench"
)

type Place struct {
	Layer Layer
	Path  string
}

func Classify(relative string) Place {
	if relative == internalDir {
		return Place{Layer: LayerRoot}
	}
	inner, inside := strings.CutPrefix(relative, InternalPrefix)
	if inside {
		return Place{Layer: internalLayer(inner), Path: inner}
	}
	head, _, _ := strings.Cut(relative, Separator)
	if head == commandDir {
		return Place{Layer: LayerCommand, Path: relative}
	}
	return Place{Layer: LayerOutside, Path: relative}
}

func internalLayer(inner string) Layer {
	segments := strings.Split(inner, Separator)
	if segments[0] == appDir && len(segments) > 1 {
		return appLayer(segments[1])
	}
	layer, known := topLayers()[segments[0]]
	if !known {
		return LayerOther
	}
	return layer
}

func appLayer(name string) Layer {
	layer, known := map[string]Layer{
		"repository": LayerRepository,
		"flow":       LayerFlow,
		"usecase":    LayerUsecase,
		"access":     LayerAccess,
		"model":      LayerModel,
	}[name]
	if !known {
		return LayerApp
	}
	return layer
}

func topLayers() map[string]Layer {
	return map[string]Layer{
		"domain":  LayerDomain,
		"core":    LayerCore,
		"engine":  LayerEngine,
		"adapter": LayerAdapter,
		"app":     LayerApp,
		"api":     LayerAPI,
	}
}

func (place Place) Segments() []string {
	return strings.Split(place.Path, Separator)
}

func (place Place) IsRoot() bool {
	return !slices.Contains(place.Segments(), internalDir) && !slices.Contains(place.Segments(), PortDir)
}

func (place Place) IsEngineRoot() bool {
	return place.Layer == LayerEngine && place.IsRoot() && len(place.Segments()) >= minEngineDepth
}

func (place Place) EngineName() string {
	segments := place.Segments()
	if place.Layer != LayerEngine || len(segments) < minEngineDepth {
		return ""
	}
	hasSubEngine := len(segments) > minEngineDepth && !isStageDir(segments[2])
	if segments[1] == workbenchEngine && hasSubEngine {
		return segments[1] + Separator + segments[2]
	}
	return segments[1]
}

func isStageDir(name string) bool {
	return name == internalDir || name == PortDir
}

func (place Place) IsLeaf() bool {
	isPort := path.Base(place.Path) == PortDir
	isModel := strings.HasSuffix(place.Path, modelStage)
	return place.Layer == LayerEngine && (isPort || isModel)
}

func (place Place) Unit() string {
	unit, _, _ := strings.Cut(place.Path, StageMarker)
	return unit
}

func (place Place) Owner() string {
	owner, _, found := strings.Cut(place.Path, StageMarker)
	if !found {
		return ""
	}
	return owner
}

func (place Place) Contains(other Place) bool {
	return place.Layer == other.Layer && strings.HasPrefix(other.Path, place.Path+Separator)
}

func (place Place) Parents(other Place) bool {
	return strings.HasPrefix(other.EngineName(), place.EngineName()+Separator)
}

func (place Place) ReadsOwnModel(other Place) bool {
	isPort := place.Layer == LayerEngine && path.Base(place.Path) == PortDir
	return isPort && other.Path == path.Dir(place.Path)+modelStage
}
