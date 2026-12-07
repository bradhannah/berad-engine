package browser

import (
	"encoding/json"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// Layers (increment 81): a place of the project itself, beside Settings.
// The main pane lists the project's layers, top first, each with what it
// holds and how many cells of how many floors are on it. The inspector
// names the layer selected, which waits for Save; Move up and Move down
// put a ground layer among the grounds at once; + Ground layer adds one
// above the layer selected; and Delete takes a ground layer out once no
// floor holds anything on it, and says why when it does not. Every change
// is the whole list set as one step of undo.
const (
	sectionLayers = sectionPrefix + "layers"
	layersLabel   = "Layers"
	// layerRowPrefix starts a layer's row, and the item another window
	// names a layer by.
	layerRowPrefix = tilefloor.LayerItemPrefix
	// layersAsked is how many frames pass between asking the project where
	// its layers are used, while the place shows.
	layersAsked = 60
	// layerFacts is how many lines say what a layer holds and where, under
	// its name.
	layerFacts = 2
	// layersStatePrefix and layerUsedPrefix start the place's states for
	// input scripts: "layers=<names, top first>" and
	// "layer-used:<name>=<what its row says>".
	layersStatePrefix = "layers="
	layerUsedPrefix   = "layer-used:"
	// layersChanged is said of a change made from a list that is no
	// longer the project's: another window changed the layers meanwhile,
	// or this one did, by a press before it.
	layersChanged = "The layers changed meanwhile, so nothing was done. Try again"
	// layersUnread is said while the project's list of layers cannot be
	// read, as for a moment after this window fell behind the project.
	layersUnread = "The project's layers cannot be read just now"
)

// layerUse is how many cells of how many floors are on a layer.
type layerUse struct {
	cells, floors int
}

// layersPanel is the inspector's part for the Layers place and for a
// selected layer.
type layersPanel struct {
	up, down, add *ui.Button
	// used says how much each layer holds, by its ID, as last answered;
	// nil until the first answer. since counts the frames since it was
	// asked.
	used  map[string]layerUse
	since int
	// deleting is the layer whose delete has asked the project what it
	// holds and is waiting for the answer; a second press then does
	// nothing, since the first is still being carried out.
	deleting string
	// factsTop is where the lines about the layer start, under its name.
	factsTop int
}

func newLayersPanel() *layersPanel {
	return &layersPanel{
		up: ui.NewQuietButton("layer-up", "Move up"), down: ui.NewQuietButton("layer-down", "Move down"),
		add: ui.NewQuietButton("layer-add", "+ Ground layer"), used: nil, since: layersAsked, deleting: "",
		factsTop: 0,
	}
}

// projectLayers reads the project's list of layers.
func (s *State) projectLayers(docs frame.Docs) (floor.Layers, bool) {
	var layers floor.Layers
	loaded := false
	docs.View(floor.LayersID(), func(document client.Document) {
		if held, ok := document.Model.(*tilefloor.LayersDocument); ok {
			layers, loaded = held.Layers, true
		}
	})

	return layers, loaded
}

// selectedLayer returns the layer whose row is selected.
func (s *State) selectedLayer(docs frame.Docs) (floor.Layer, bool) {
	return s.layerOfRow(docs, s.list.Selected)
}

// layerOfRow returns the layer a row is of.
func (s *State) layerOfRow(docs frame.Docs, row string) (floor.Layer, bool) {
	none := floor.Layer{ID: "", Name: "", Holds: ""}
	layerID, isLayer := strings.CutPrefix(row, layerRowPrefix)
	if !isLayer {
		return none, false
	}
	layers, _ := s.projectLayers(docs)
	layer, _, found := layers.Find(layerID)

	return layer, found
}

// layerIcon is the mark of a layer by what it holds: an anchor's ring for
// Things, bricks for Walls and doors and a tile for a ground layer.
func layerIcon(layer floor.Layer) ui.Icon {
	switch layer.Holds {
	case floor.HoldsThings:
		return ui.IconPlace
	case floor.HoldsWalls:
		return ui.IconWalls
	case floor.HoldsGrounds:
	}

	return ui.IconGround
}

// layerHolds says what a layer holds.
func layerHolds(layer floor.Layer) string {
	switch layer.Holds {
	case floor.HoldsThings:
		return "Holds pickups, NPCs and anchors"
	case floor.HoldsWalls:
		return "Holds walls, doors and stairs"
	case floor.HoldsGrounds:
	}

	return "Holds grounds"
}

// usedWords says how much a layer holds across the project, as "12 cells
// on 1 floor"; of Things, its pickups, since NPCs and anchors are listed
// on their floors. It says nothing until the project has answered.
func (p *layersPanel) usedWords(layer floor.Layer) string {
	if p.used == nil {
		return ""
	}
	use := p.used[layer.ID]
	one, many := "1 cell", strconv.Itoa(use.cells)+" cells"
	if layer.Holds == floor.HoldsThings {
		one, many = "1 pickup", strconv.Itoa(use.cells)+" pickups"
	}
	switch {
	case use.cells == 0 && layer.Holds == floor.HoldsThings:
		return "No pickups yet"
	case use.cells == 0:
		return "Nothing on it yet"
	case use.floors == 1:
		return plural(use.cells, one, many) + " on 1 floor"
	}

	return many + " on " + strconv.Itoa(use.floors) + " floors"
}

// layerRows lists the project's layers, top first, each with what it holds
// and how much.
func (s *State) layerRows(docs frame.Docs) []ui.Row {
	layers, _ := s.projectLayers(docs)
	rows := make([]ui.Row, 0, len(layers.Listed))
	for _, layer := range layers.Listed {
		row := ui.NewRow(layerRowPrefix+layer.ID, layer.Name)
		row.Icon, row.Detail = layerIcon(layer), s.layerDetail(layer)
		rows = append(rows, row)
	}

	return rows
}

// layerDetail is what a layer's row says after its name.
func (s *State) layerDetail(layer floor.Layer) string {
	detail := layerHolds(layer)
	if used := s.layers.usedWords(layer); used != "" {
		detail += " · " + strings.ToLower(used[:1]) + used[1:]
	}

	return detail
}

// countLayerUses adds up the floors that hold cells on each layer, from
// the floors that refer to the project's layers.
func countLayerUses(uses []protocol.Use) map[string]layerUse {
	used := map[string]layerUse{}
	for _, use := range uses {
		counted, isCells := strings.CutPrefix(use.Label, tilefloor.CellsLabel)
		if count, err := strconv.Atoi(counted); isCells && err == nil && count > 0 {
			each := used[use.Item]
			used[use.Item] = layerUse{cells: each.cells + count, floors: each.floors + 1}
		}
	}

	return used
}

// syncLayers asks, while the Layers place shows, where the layers are
// used: when it is first shown, after each change to the list, and about
// once a second, since a floor painted in another window says nothing
// here.
func (s *State) syncLayers(ctx *frame.Context) {
	panel := s.layers
	if s.place != sectionLayers {
		panel.since = layersAsked

		return
	}
	if panel.since++; panel.since < layersAsked {
		return
	}
	panel.since = 0
	ctx.Requests.WhereUsed(floor.LayersID(), "", func(uses []protocol.Use, err error) {
		if err == nil {
			panel.used = countLayerUses(uses)
		}
	})
}

// showLayer shows the Layers place with a layer selected, as the Map's
// Edit layers… asks. It reports whether the item named a layer.
func (s *State) showLayer(docs frame.Docs, item string) bool {
	layerID, isLayer := strings.CutPrefix(item, layerRowPrefix)
	if !isLayer {
		return false
	}
	s.focus.Set(nil)
	s.pick(sectionLayers)
	if layers, _ := s.projectLayers(docs); layerID != "" {
		if _, _, found := layers.Find(layerID); found {
			s.list.Selected = layerRowPrefix + layerID
		}
	}

	return true
}

// layoutLayers places the inspector of the Layers place, or of the layer
// selected, and reports whether either is what is selected.
func (s *State) layoutLayers(docs frame.Docs, left, width int) bool {
	panel := s.layers
	panel.up.Rect, panel.down.Rect, panel.add.Rect = ui.Zero(), ui.Zero(), ui.Zero()
	layer, isLayer := s.selectedLayer(docs)
	switch {
	case isLayer:
	case s.list.Selected == sectionLayers:
		top := headerRule + ui.Inset + len(layersAbout())*ui.LineHeight + ui.Gap
		panel.add.Rect = image.Rect(left, top, left+width, top+ui.ButtonH)

		return true
	default:
		return false
	}
	s.name.Rect = image.Rect(left, nameFieldTop, left+width, nameFieldTop+ui.ButtonH)
	panel.factsTop = s.name.Rect.Max.Y + ui.Gap
	top := panel.factsTop + layerFacts*ui.LineHeight + ui.Inset
	half := (width - buttonGap) / ui.Half
	if layer.Holds == floor.HoldsGrounds {
		panel.up.Rect = image.Rect(left, top, left+half, top+ui.ButtonH)
		panel.down.Rect = image.Rect(left+half+buttonGap, top, left+width, top+ui.ButtonH)
		layers, _ := s.projectLayers(docs)
		_, above := layers.Moved(layer.ID, -1)
		_, below := layers.Moved(layer.ID, 1)
		panel.up.Disabled, panel.down.Disabled = above != nil, below != nil
	}
	top += ui.ButtonH + buttonGap
	panel.add.Rect = image.Rect(left, top, left+width, top+ui.ButtonH)
	bottom := frame.Inspector(s.size).Max.Y - ui.Inset
	s.remove.Rect = image.Rect(left, bottom-ui.ButtonH, left+width, bottom)
	saveTop := s.remove.Rect.Min.Y - footerGap - ui.SaveBarHeight(width)
	s.save.Rect = image.Rect(left, saveTop, left+width, saveTop+ui.SaveBarHeight(width))
	s.save.Unsaved = s.Unsaved(docs)
	s.remove.Label = "Delete layer"
	s.remove.Rect = ui.FitButton(s.theme, s.remove)

	return true
}

// layersAbout is what the Layers place says of itself.
func layersAbout() []string {
	return []string{
		"The same layers are on every floor,", "listed top first. A map paints on",
		"one at a time. Select a layer to name", "it, or to move it among the grounds.",
	}
}

// updateLayers handles the layers' buttons: each acts at once.
func (s *State) updateLayers(input *ui.Input, ctx *frame.Context) {
	panel := s.layers
	layers, loaded := s.projectLayers(ctx.Docs)
	if !loaded {
		return
	}
	layer, isLayer := s.selectedLayer(ctx.Docs)
	switch {
	case panel.add.Update(input):
		s.addLayer(ctx, layers, layer)
	case isLayer && panel.up.Update(input):
		s.moveLayer(ctx, layers, layer, -1)
	case isLayer && panel.down.Update(input):
		s.moveLayer(ctx, layers, layer, 1)
	}
}

// setLayers sends the whole list as one step, said in its own words; done
// runs once it is set and failed when it is refused. The step names the
// list it was made from, the one this window holds: where the layers have
// changed meanwhile, in another window or by a press here just before, it
// is refused, and says so, so one change is never written over by another.
func (s *State) setLayers(ctx *frame.Context, was, next floor.Layers, says string, done, failed func()) {
	data, err := json.Marshal(tilefloor.LayersArgs{Listed: next.Listed, Was: was.Listed})
	if err != nil {
		ctx.Frame.Status(err.Error())

		return
	}
	command := protocol.Command{
		Document: floor.LayersID(), Edit: tilefloor.LayersEdit, Gesture: "", Args: data, Says: says,
	}
	ctx.Requests.Command(command, func(result protocol.Result, err error) {
		switch {
		case err == nil:
			s.layers.since = layersAsked
			done()

			return
		case strings.Contains(result.Reason, tilefloor.ErrLayersChanged.Error()):
			ctx.Frame.Refuse(layersChanged)
		default:
			ctx.Frame.Report("")(result, err)
		}
		if failed != nil {
			failed()
		}
	})
}

// addLayer adds a ground layer above the layer selected, or as the highest
// ground layer where none is or it is not a ground layer, and selects it
// so it can be named.
func (s *State) addLayer(ctx *frame.Context, layers floor.Layers, selected floor.Layer) {
	next, made, err := layers.Added(selected.ID)
	if err != nil {
		ctx.Frame.Refuse("A project has at most " + strconv.Itoa(floor.MaxLayers) + " layers")

		return
	}
	_, place, _ := next.Find(made.ID)
	under := next.Listed[place+1].Name
	s.setLayers(ctx, layers, next, "Added the layer "+made.Name, func() {
		s.list.Selected = layerRowPrefix + made.ID
		ctx.Frame.Status("Added " + made.Name + " above " + under + ", on every floor")
	}, nil)
}

// moveLayer moves a ground layer one place up or down among the grounds.
func (s *State) moveLayer(ctx *frame.Context, layers floor.Layers, layer floor.Layer, places int) {
	next, err := layers.Moved(layer.ID, places)
	if err != nil {
		return
	}
	_, place, _ := next.Find(layer.ID)
	says, now := "Moved the layer "+layer.Name+" up", layer.Name+" is now above "
	beside := place + 1
	if places > 0 {
		says, now, beside = "Moved the layer "+layer.Name+" down", layer.Name+" is now below ", place-1
	}
	s.setLayers(ctx, layers, next, says, func() {
		ctx.Frame.Status(now + next.Listed[beside].Name + ", on every floor")
	}, nil)
}

// whyNotNamed says why a layer may not have a name: it is empty, another
// layer has it, whatever the case of its letters, or it is too long. For
// anything else the refusal speaks for itself.
func whyNotNamed(layers floor.Layers, layer floor.Layer, name string, refusal error) string {
	taken := slices.ContainsFunc(layers.Listed, func(other floor.Layer) bool {
		return other.ID != layer.ID && strings.EqualFold(other.Name, name)
	})
	switch {
	case name == "":
		return "A layer needs a name"
	case taken:
		return "Another layer is already called “" + name + "”"
	case len(name) > floor.MaxNameLength:
		return "That name is too long for a layer. Shorten it and save again"
	}

	return "That name cannot be used: " + refusal.Error()
}

// commitLayerName saves the name typed for a layer, and reports whether
// the row named is a layer's. A layer deleted in another window while its
// name was typed has nothing to give the name to, so the name is dropped
// and that is said. While the project's list cannot be read nothing says
// the layer is gone: the name is kept, to save once it can be.
func (s *State) commitLayerName(ctx *frame.Context, name string) bool {
	layerID, isLayer := strings.CutPrefix(s.named, layerRowPrefix)
	if !isLayer {
		return false
	}
	layers, held := s.projectLayers(ctx.Docs)
	switch layer, _, found := layers.Find(layerID); {
	case found:
		s.renameLayer(ctx, layer, name)
	case held:
		s.name.Field.Revert()
		ctx.Frame.Refuse("That layer was deleted, so its name was not saved")
	default:
		s.name.Field.Failed()
		ctx.Frame.Refuse(layersUnread + ", so the name was not saved. Try again")
	}

	return true
}

// renameLayer saves a layer's typed name.
func (s *State) renameLayer(ctx *frame.Context, layer floor.Layer, name string) {
	layers, _ := s.projectLayers(ctx.Docs)
	next, err := layers.Renamed(layer.ID, name)
	if err != nil {
		s.name.Field.Failed()
		ctx.Frame.Refuse(whyNotNamed(layers, layer, name, err))

		return
	}
	s.setLayers(ctx, layers, next, "Renamed the layer "+layer.Name+" to "+name, func() {
		s.focus.Set(nil)
		ctx.Frame.Status("Renamed to “" + name + "”, on every floor")
	}, func() { s.name.Field.Failed() })
}

// deleteLayer takes a ground layer out of the project, or says why it
// stays: every project has Things and Walls and doors and keeps its first
// ground layer, and a layer a floor holds something on is emptied first.
// The project is asked what the layer holds at the press, so what it says
// is true now. A second press before that answer does nothing: the first
// is still being carried out.
func (s *State) deleteLayer(ctx *frame.Context, layer floor.Layer) {
	switch {
	case s.layers.deleting == layer.ID:
		return
	case layer.Holds != floor.HoldsGrounds:
		ctx.Frame.Refuse("Every project has " + layer.Name + ", so it cannot be deleted")

		return
	case layer.ID == floor.LayerGround:
		ctx.Frame.Refuse(layer.Name + " is the first ground layer, which every project keeps. It can be renamed and moved")

		return
	}
	s.layers.deleting = layer.ID
	ctx.Requests.WhereUsed(floor.LayersID(), layer.ID, func(uses []protocol.Use, err error) {
		s.layers.deleting = ""
		layers, held := s.projectLayers(ctx.Docs)
		if _, _, there := layers.Find(layer.ID); held && !there {
			// Gone before the answer came: a press before this one, or
			// another window's delete. There is nothing left to do or
			// to say.
			return
		}
		next, gone := layers.Without(layer.ID)
		use := countLayerUses(uses)[layer.ID]
		switch {
		case !held:
			ctx.Frame.Refuse(layersUnread + ", so " + layer.Name + " was not deleted. Try again")
		case err != nil || gone != nil:
			ctx.Frame.Refuse(layer.Name + " could not be deleted")
		case use.cells > 0:
			counted := layersPanel{
				up: nil, down: nil, add: nil, used: map[string]layerUse{layer.ID: use}, since: 0, deleting: "", factsTop: 0,
			}
			// A map's cards do both since increment 82: Clear, and Move
			// to… for the cells that are to be kept.
			ctx.Frame.Refuse(layer.Name + " has " + strings.ToLower(counted.usedWords(layer)) +
				". In a map, clear them or move them to another layer before deleting it")
		default:
			s.setLayers(ctx, layers, next, "Deleted the layer "+layer.Name, func() {
				// The answer comes later than the press: the selection
				// moves only if it is still on the layer deleted, and a
				// name typed for that layer goes with it.
				if row := layerRowPrefix + layer.ID; s.list.Selected == row {
					s.name.Field.Revert()
					s.list.Selected = sectionLayers
				}
				ctx.Frame.Status("Deleted the layer " + layer.Name + ". Undo brings it back")
			}, nil)
		}
	})
}

// drawLayers draws the inspector of the Layers place or of the layer
// selected, and reports whether either is what is selected.
func (s *State) drawLayers(screen *ebiten.Image, docs frame.Docs, left int) bool {
	panel := s.layers
	layer, isLayer := s.selectedLayer(docs)
	switch {
	case isLayer:
	case s.list.Selected == sectionLayers:
		s.drawHeader(screen, ui.IconGround, "Project", layersLabel, left)
		top := headerRule + ui.Inset
		for _, line := range layersAbout() {
			s.theme.DrawText(screen, line, left, top, ui.ColorSubdued())
			top += ui.LineHeight
		}
		panel.add.Draw(screen, s.theme)

		return true
	default:
		return false
	}
	s.drawHeader(screen, layerIcon(layer), "Layer", layer.Name, left)
	s.theme.Heading(screen, "NAME", left, nameFieldTop-ui.LineHeight)
	s.name.Draw(screen)
	s.theme.DrawText(screen, layerHolds(layer), left, panel.factsTop, ui.ColorSubdued())
	s.theme.DrawText(screen, panel.usedWords(layer), left, panel.factsTop+ui.LineHeight, ui.ColorSubdued())
	if layer.Holds == floor.HoldsGrounds {
		panel.up.Draw(screen, s.theme)
		panel.down.Draw(screen, s.theme)
	} else {
		s.theme.DrawText(screen, "It keeps its place above the grounds.", left,
			panel.factsTop+layerFacts*ui.LineHeight+ui.Inset+(ui.ButtonH-ui.TextSize)/ui.Half-1, ui.ColorMuted())
	}
	panel.add.Draw(screen, s.theme)
	s.save.Draw(screen, s.theme)
	s.remove.Draw(screen, s.theme)

	return true
}

// hasLayersState answers the Layers place's states for input scripts.
func (s *State) hasLayersState(docs frame.Docs, state string) (bool, bool) {
	if names, isList := strings.CutPrefix(state, layersStatePrefix); isList {
		layers, _ := s.projectLayers(docs)
		listed := make([]string, 0, len(layers.Listed))
		for _, layer := range layers.Listed {
			listed = append(listed, layer.Name)
		}

		return strings.Join(listed, ", ") == names, true
	}
	if rest, isUsed := strings.CutPrefix(state, layerUsedPrefix); isUsed {
		name, says, _ := strings.Cut(rest, "=")
		layers, _ := s.projectLayers(docs)
		for _, layer := range layers.Listed {
			if layer.Name == name {
				return s.layerDetail(layer) == says, true
			}
		}

		return false, true
	}

	return false, false
}
