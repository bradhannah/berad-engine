package mapview

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	floor "github.com/bradhannah/berad-engine/engine/tilefloor"
)

// Other layers: Full, Subdued or Hidden (increment 80). A switch at the
// head of the Map's list of layers says how the layers not in hand are
// drawn: at full strength, pale, or not at all. An eye on each row hides
// that one layer whatever the switch says. Both are the Map's alone: a
// Preview and a game always show every layer. A layer that is not drawn is
// not there to act on: nothing on it is selected, taken, removed or added
// until it is shown again.

// showing is how the layers not in hand are drawn on the Map.
type showing int

// The three settings of the switch, in the order H steps through them.
const (
	showFull showing = iota
	showSubdued
	showHidden
	showings
)

const (
	// subduedAlpha is the strength of a layer drawn pale: more than the
	// floor below, which is fainter still.
	subduedAlpha = 0x59
	// othersHeading heads the switch.
	othersHeading = "OTHER LAYERS"
	// othersKey steps the switch.
	othersKey = ui.Key("H")
	// othersState, drawnState and eyePart name the switch's setting, how a
	// layer is drawn and a row's eye for input scripts.
	othersState = "others"
	drawnState  = "drawn"
	eyePart     = "eye"
	// othersHead and othersGap are the height of the switch's heading and
	// the room under its buttons.
	othersHead = 18
	othersGap  = 6
	// eyeWidth is how much of a layer's row, at its left, is its eye.
	eyeWidth = 26
	// eyeSlash is how far the stroke through a shut eye reaches past it.
	eyeSlash = 1
)

// showingNames names the settings, as their buttons and scripts do.
func showingNames() [showings]string { return [showings]string{"Full", "Subdued", "Hidden"} }

// newOtherButtons makes the switch's three buttons, which stand together
// as one control.
func newOtherButtons() [showings]*ui.Button {
	var buttons [showings]*ui.Button
	for place, name := range showingNames() {
		buttons[place] = ui.NewQuietButton("others-"+strings.ToLower(name), name)
	}

	return buttons
}

// everything reports whether the Map shows every layer whatever its switch
// and its eyes say: in a Preview, while it follows a game, and while a
// place is picked on it for a workflow.
func (s *State) everything() bool { return s.preview != nil || s.remote != nil || s.pick != nil }

// layerAlpha says how strongly a layer is drawn on the Map, and whether it
// is drawn at all: the layer in hand at full strength, the others as the
// switch says, and none whose eye is shut.
func (s *State) layerAlpha(layer string) (uint8, bool) {
	switch {
	case s.everything():
		return fullAlpha, true
	case s.unseen[layer]:
		return 0, false
	case layer == s.layer || s.others == showFull:
		return fullAlpha, true
	case s.others == showSubdued:
		return subduedAlpha, true
	}

	return 0, false
}

// drawn reports whether a layer is drawn on the Map, at any strength.
func (s *State) drawn(layer string) bool {
	_, drawn := s.layerAlpha(layer)

	return drawn
}

// belowAlphaOf says how a layer of the floor below is drawn: faintly, as
// the floor below always is, and not at all where the layer is hidden.
func (s *State) belowAlphaOf(layer string) (uint8, bool) { return belowAlpha, s.drawn(layer) }

// drawnAs names how a layer is drawn, for the status bar's tests and input
// scripts.
func (s *State) drawnAs(layer string) string {
	switch alpha, drawn := s.layerAlpha(layer); {
	case !drawn:
		return "hidden"
	case alpha == fullAlpha:
		return "full"
	}

	return "subdued"
}

// everythingUntil says what the Map is doing that has it show every layer,
// as the end of a sentence, or nothing when it follows its switch. While a
// place is picked on it the switch is not pressed, so nothing is said of
// that.
func (s *State) everythingUntil() string {
	switch {
	case s.preview != nil:
		return "the Preview ends"
	case s.remote != nil:
		return "the preview in another view ends"
	}

	return ""
}

// setOthers sets the switch and says so. While the Map shows every layer
// whatever the switch says, it says the setting waits for that to end and
// what is drawn then. There it speaks of the layer in hand without naming
// it, since another may be in hand by then.
func (s *State) setOthers(setting showing, ctx *frame.Context) {
	s.others = setting
	says := [showings]string{
		"Other layers: Full. Every layer is drawn as a game shows it",
		"Other layers: Subdued. All but " + s.layerName(s.layer) + " are drawn pale",
		"Other layers: Hidden. " + s.layerName(s.layer) + " is drawn alone",
	}
	if until := s.everythingUntil(); until != "" && setting != showFull {
		waits := [showings]string{
			"",
			"Other layers: Subdued. Every layer is drawn in full until " + until +
				"; then all but the layer in hand are drawn pale",
			"Other layers: Hidden. Every layer is drawn in full until " + until +
				"; then the layer in hand is drawn alone",
		}
		says = waits
	}
	ctx.Frame.Status(says[setting])
}

// toggleEye shuts or opens a layer's eye and says so.
func (s *State) toggleEye(layer string, ctx *frame.Context) {
	if s.unseen[layer] {
		delete(s.unseen, layer)
		ctx.Frame.Status(s.layerName(layer) + " is shown")

		return
	}
	s.unseen[layer] = true
	ctx.Frame.Status(s.layerName(layer) + " is hidden on the Map. A Preview and a game still show it")
}

// refusesHidden refuses to paint on or rub out the layer in hand while its
// eye is shut, since nothing of it would be seen, and reports whether it
// did.
func (s *State) refusesHidden(ctx *frame.Context) bool {
	if s.drawn(s.layer) {
		return false
	}
	ctx.Frame.Refuse(s.layerName(s.layer) + " is hidden. Open its eye in the list of layers to change it")

	return true
}

// pressesHidden refuses a press on the floor that would change the layer in
// hand while it is not drawn, and reports whether it did.
func (s *State) pressesHidden(input *ui.Input, ctx *frame.Context, onFloor bool) bool {
	return input.Pressed && onFloor && s.refusesHidden(ctx)
}

// pressesUnpainted refuses a press that would paint with a layer that has
// no paint: its definitions have not come yet, or the project has none for
// it. Painting with nothing would rub the cell out, which is Erase's work.
// No ground at all is a paint a ground layer may have, and is not refused.
func (s *State) pressesUnpainted(input *ui.Input, ctx *frame.Context, onFloor bool) bool {
	if _, chosen := s.paints[s.layer]; chosen || !input.Pressed || !onFloor {
		return false
	}
	ctx.Frame.Refuse(s.layerName(s.layer) +
		" has nothing to paint with yet. Choose a paint on the left, or make one with + New…")

	return true
}

// othersParts is what the status bar adds while the Map does not show every
// layer in full: the switch's setting, and the layers whose eye is shut.
func (s *State) othersParts() []string {
	var parts []string
	if s.everything() {
		return parts
	}
	switch s.others {
	case showSubdued:
		parts = append(parts, "other layers subdued")
	case showHidden:
		parts = append(parts, "other layers hidden")
	case showFull, showings:
	}
	var shut []string
	for _, each := range s.layers.Listed {
		if s.unseen[each.ID] {
			shut = append(shut, each.Name)
		}
	}
	if len(shut) > 0 {
		parts = append(parts, strings.Join(shut, ", ")+" hidden")
	}

	return parts
}

// layoutOthers places the switch from top, across the panel, and returns
// where the rows under it start. Each button is as wide as its word and an
// equal share of the room left over, so the longest word is not the
// tightest.
func (s *State) layoutOthers(top int) int {
	s.othersTop = top
	left, right := ui.Inset/ui.Half+ui.Half, s.panelFull()-ui.Inset/ui.Half-ui.Half
	row := top + othersHead
	words := 0
	for _, name := range showingNames() {
		words += s.theme.LabelWidth(name)
	}
	spare := max(right-left-words, 0) / int(showings)
	for place, button := range s.otherBns {
		until := left + s.theme.LabelWidth(button.Label) + spare
		if place == int(showings)-1 {
			until = right
		}
		button.Rect = image.Rect(left, row, until, row+ui.ButtonH)
		button.On = showing(place) == s.others
		left = until
	}

	return row + ui.ButtonH + othersGap
}

// updateOthers takes a press on the switch.
func (s *State) updateOthers(input *ui.Input, ctx *frame.Context) {
	for place, button := range s.otherBns {
		if button.Update(input) {
			input.ClearPointer()
			s.setOthers(showing(place), ctx)
		}
	}
}

// drawOthers draws the switch under its heading, with its key.
func (s *State) drawOthers(screen *ebiten.Image) {
	s.theme.Heading(screen, othersHeading, ui.Inset, s.othersTop)
	ui.DrawCap(screen, s.theme, string(othersKey), s.panelFull()-ui.Gap*ui.Half-ui.Gap, s.othersTop+ui.TextSize/ui.Half,
		false)
	ui.DrawJoined(screen, s.theme, s.otherBns[:])
}

// drawEye draws a row's eye: open in the row's ink, or shut, paler and
// struck through.
func (s *State) drawEye(screen *ebiten.Image, row layerRow, ink color.RGBA) {
	corner := image.Pt(row.eye.Min.X+(row.eye.Dx()-ui.IconSize)/ui.Half, row.eye.Min.Y+(row.eye.Dy()-ui.IconSize)/ui.Half)
	if !s.unseen[row.id] {
		ui.DrawIconInk(screen, ui.IconWatch, corner, ink)

		return
	}
	if ink == ui.ColorInk() {
		ink = ui.ColorSubdued()
	}
	ui.DrawIconInk(screen, ui.IconWatch, corner, ink)
	ui.Line(screen, image.Pt(corner.X-eyeSlash, corner.Y+ui.IconSize+eyeSlash),
		image.Pt(corner.X+ui.IconSize+eyeSlash, corner.Y-eyeSlash), ui.Outline, ink)
}

// locateEye finds a layer's eye by the layer's ID or its name, for an input
// script.
func (s *State) locateEye(value string) (image.Point, bool) {
	for _, row := range s.layerRows {
		if (row.id == value || row.name == value) && !row.eye.Empty() {
			return ui.Center(row.eye), true
		}
	}

	return image.Pt(0, 0), false
}

// veil is the image the layer of things is drawn on when it is pale. What
// marks a thing has no strength of its own to draw at, so it is drawn whole
// on a clear image over the same part of the window, and that is laid over
// the floor faintly.
type veil struct {
	image *ebiten.Image
}

// over returns the veil's image, cleared, over the part of the window an
// area is: what is drawn on it at a place lands at that place of the area.
func (v *veil) over(area *ebiten.Image) *ebiten.Image {
	size := area.Bounds().Max
	if v.image == nil || v.image.Bounds().Size() != size {
		if v.image != nil {
			v.image.Deallocate()
		}
		v.image = ebiten.NewImage(max(size.X, 1), max(size.Y, 1))
	}
	v.image.Clear()
	part, _ := v.image.SubImage(area.Bounds()).(*ebiten.Image) //nolint:errcheck // An image's part is an image.

	return part
}

// lay draws what was drawn on the veil over the area, at a strength.
func (v *veil) lay(area *ebiten.Image, alpha uint8) {
	var options ebiten.DrawImageOptions
	options.ColorScale.ScaleAlpha(float32(alpha) / fullAlpha)
	area.DrawImage(v.image, &options)
}

// drawThings draws what the layer of things holds besides pickups: the
// anchors, the ambient sounds, the portals, the player's start and the
// NPCs, at the layer's strength, or not at all where it is hidden.
func (s *State) drawThings(area *ebiten.Image, floorData *floor.Floor, grid image.Rectangle) {
	alpha, drawn := s.layerAlpha(floor.LayerThings)
	if !drawn {
		return
	}
	onto := area
	if alpha != fullAlpha {
		onto = s.veiled.over(area)
	}
	s.drawAnchors(onto, floorData, grid)
	s.drawSounds(onto, floorData, grid)
	s.drawPortals(onto, floorData, grid)
	s.drawStart(onto, grid)
	if s.preview != nil || s.remote != nil {
		s.drawLiveNPCs(onto, grid)
	} else {
		s.drawPlacements(onto, floorData, grid)
	}
	if onto != area {
		s.veiled.lay(area, alpha)
	}
}
