package layerrule

import (
	"path"
	"slices"
	"strings"
)

const (
	internalDir     = "internal"
	internalPrefix  = internalDir + "/"
	stageMarker     = "/" + internalDir + "/"
	portDir         = "port"
	appDir          = "app"
	commandDir      = "cmd"
	separator       = "/"
	modelStage      = stageMarker + "model"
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
	inner, inside := strings.CutPrefix(relative, internalPrefix)
	if inside {
		return Place{Layer: internalLayer(inner), Path: inner}
	}
	head, _, _ := strings.Cut(relative, separator)
	if head == commandDir {
		return Place{Layer: LayerCommand, Path: relative}
	}
	return Place{Layer: LayerOutside, Path: relative}
}

func internalLayer(inner string) Layer {
	segments := strings.Split(inner, separator)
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

func (place Place) segments() []string {
	return strings.Split(place.Path, separator)
}

func (place Place) isRoot() bool {
	return !slices.Contains(place.segments(), internalDir) && !slices.Contains(place.segments(), portDir)
}

func (place Place) isEngineRoot() bool {
	return place.Layer == LayerEngine && place.isRoot() && len(place.segments()) >= minEngineDepth
}

func (place Place) engineName() string {
	segments := place.segments()
	if place.Layer != LayerEngine || len(segments) < minEngineDepth {
		return ""
	}
	hasSubEngine := len(segments) > minEngineDepth && !isStageDir(segments[2])
	if segments[1] == workbenchEngine && hasSubEngine {
		return segments[1] + separator + segments[2]
	}
	return segments[1]
}

func isStageDir(name string) bool {
	return name == internalDir || name == portDir
}

func (place Place) isLeaf() bool {
	isPort := path.Base(place.Path) == portDir
	isModel := strings.HasSuffix(place.Path, modelStage)
	return place.Layer == LayerEngine && (isPort || isModel)
}

func (place Place) unit() string {
	unit, _, _ := strings.Cut(place.Path, stageMarker)
	return unit
}

func (place Place) owner() string {
	owner, _, found := strings.Cut(place.Path, stageMarker)
	if !found {
		return ""
	}
	return owner
}

func (place Place) contains(other Place) bool {
	return place.Layer == other.Layer && strings.HasPrefix(other.Path, place.Path+separator)
}

func (place Place) parents(other Place) bool {
	return strings.HasPrefix(other.engineName(), place.engineName()+separator)
}

func (place Place) readsOwnModel(other Place) bool {
	isPort := place.Layer == LayerEngine && path.Base(place.Path) == portDir
	return isPort && other.Path == path.Dir(place.Path)+modelStage
}
