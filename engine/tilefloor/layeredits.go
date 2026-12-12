package tilefloor

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The changes an author makes to a project's layers (increment 81): a new
// ground layer, a name, a place among the grounds, and taking a ground
// layer out. Each returns a new list and leaves the one asked as it was,
// and none returns a list Validate refuses. Only ground layers are added,
// moved and taken out: the layer of things and the layer of walls keep
// their places above the grounds, and the first ground layer, which every
// floor made before layers keeps its ground on, always remains.

// groundsFrom is the place of the highest ground layer in the list, under
// the layer of things and the layer of walls.
const groundsFrom = 2

// NewGround returns a ground layer the list does not hold yet: the first
// free ID of ground-2, ground-3 and so on, and the first free name from
// Ground and one more than the grounds it has.
func (l Layers) NewGround() Layer {
	made := Layer{ID: "", Name: "", Holds: HoldsGrounds}
	for number := groundsFrom; made.ID == ""; number++ {
		if id := "ground-" + strconv.Itoa(number); !l.holds(func(each Layer) bool { return each.ID == id }) {
			made.ID = id
		}
	}
	for number := len(l.Grounds()) + 1; made.Name == ""; number++ {
		name := "Ground " + strconv.Itoa(number)
		if !l.holds(func(each Layer) bool { return strings.EqualFold(each.Name, name) }) {
			made.Name = name
		}
	}

	return made
}

// holds reports whether a layer of the list is one asked for.
func (l Layers) holds(asked func(Layer) bool) bool { return slices.ContainsFunc(l.Listed, asked) }

// Added returns the list with a new ground layer above the layer named, or
// as the highest ground layer where that one is not a ground layer, and
// the layer made. A list that may not take one more is returned as it was,
// with why.
func (l Layers) Added(above string) (Layers, Layer, error) {
	if len(l.Listed) >= MaxLayers {
		return l, Layer{ID: "", Name: "", Holds: ""}, fmt.Errorf("%w: a project has at most %d layers", ErrLayers, MaxLayers)
	}
	made, place := l.NewGround(), groundsFrom
	if layer, at, found := l.Find(above); found && layer.Holds == HoldsGrounds {
		place = at
	}
	next := Layers{Listed: slices.Insert(slices.Clone(l.Listed), place, made)}
	if err := next.Validate(); err != nil {
		return l, Layer{ID: "", Name: "", Holds: ""}, err
	}

	return next, made, nil
}

// Renamed returns the list with a layer called something else.
func (l Layers) Renamed(layerID, name string) (Layers, error) {
	_, place, found := l.Find(layerID)
	if !found {
		return l, fmt.Errorf("%w: no layer %q", ErrLayers, layerID)
	}
	next := Layers{Listed: slices.Clone(l.Listed)}
	next.Listed[place].Name = name
	if err := next.Validate(); err != nil {
		return l, err
	}

	return next, nil
}

// Moved returns the list with a ground layer a number of places down it,
// or up it for a number below zero. A layer is not moved past the ends of
// the grounds.
func (l Layers) Moved(layerID string, places int) (Layers, error) {
	layer, place, found := l.Find(layerID)
	target := place + places
	switch {
	case !found:
		return l, fmt.Errorf("%w: no layer %q", ErrLayers, layerID)
	case layer.Holds != HoldsGrounds:
		return l, fmt.Errorf("%w: %s keeps its place above the grounds", ErrLayers, layer.Name)
	case target < groundsFrom:
		return l, fmt.Errorf("%w: %s is the highest ground layer", ErrLayers, layer.Name)
	case target >= len(l.Listed):
		return l, fmt.Errorf("%w: %s is the lowest ground layer", ErrLayers, layer.Name)
	}
	next := Layers{Listed: slices.Insert(slices.Delete(slices.Clone(l.Listed), place, place+1), target, layer)}

	return next, next.Validate()
}

// Without returns the list with a ground layer taken out. The layer of
// things, the layer of walls and the first ground layer are not taken out.
func (l Layers) Without(layerID string) (Layers, error) {
	layer, place, found := l.Find(layerID)
	switch {
	case !found:
		return l, fmt.Errorf("%w: no layer %q", ErrLayers, layerID)
	case layer.Holds != HoldsGrounds:
		return l, fmt.Errorf("%w: every project has %s", ErrLayers, layer.Name)
	case layerID == LayerGround:
		return l, fmt.Errorf("%w: every project keeps its first ground layer, %s", ErrLayers, layer.Name)
	}
	next := Layers{Listed: slices.Delete(slices.Clone(l.Listed), place, place+1)}

	return next, next.Validate()
}
