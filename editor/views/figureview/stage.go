package figureview

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/ui/pen"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/play"
	"github.com/bradhannah/berad-engine/engine/tilefloor"
)

// Stage geometry: its floor is stageRows cells down and an odd number of
// cells across, so the figure starts in the middle, each cell a whole
// number of times the tile's size.
const (
	stageRows     = 3
	stageColsMost = 11
	stageColsMin  = 3
	stageZoomMost = 4
	stagePad      = 12
	// The floor's cells are drawn in two quiet tones, so a step reads.
	cellLight = 0x30
	cellDark  = 0x1c
	// A figure that shows nothing is drawn as a disc this much of a cell.
	discShare = 3
)

// stageGround is the ground of the stage's floor, one a character can
// stand on.
const stageGround = "grass"

// stage is where the arrow keys walk the figure, by a game's own rules of
// walking, on a small floor with nothing in the way. It is never saved.
type stage struct {
	run   *play.Run
	floor *tilefloor.Floor
	cols  int
	// held is the directions held on the tick before, to tell a press
	// from a key kept down.
	held play.Direction
	// area is the floor's place in the window and cell a cell's side,
	// as last laid out.
	area image.Rectangle
	cell int
}

func newStage() *stage {
	return &stage{run: nil, floor: nil, cols: 0, held: 0, area: ui.Zero(), cell: 0}
}

// fit gives the stage a floor so many cells across. When that changes the
// figure starts again in the middle, standing and facing south.
func (g *stage) fit(cols int) {
	if g.floor != nil && g.cols == cols {
		return
	}
	floor, err := tilefloor.New(cols, stageRows, stageGround)
	if err != nil {
		g.run, g.floor, g.cols = nil, nil, 0

		return
	}
	g.floor, g.cols = floor, cols
	g.run = play.Start(ids.ULID{}, image.Pt(cols/ui.Half, stageRows/ui.Half))
}

// step runs the stage for a tick with the directions held now.
func (g *stage) step(held play.Direction) {
	if g.run != nil {
		g.run.Step(play.Levels{{ID: ids.ULID{}, Floor: g.floor}}, play.Input{Held: held, Pressed: held &^ g.held})
	}
	g.held = held
}

// slot is the slot the figure shows on the stage now: walking while a step
// is under way, and the way it faces, as a game chooses it.
func (g *stage) slot() art.Slot {
	if g.run == nil {
		return art.Slot{Action: art.ActionStand, Facing: art.FacingSouth}
	}
	player := g.run.Player()
	action := art.ActionStand
	if player.Moving() {
		action = art.ActionWalk
	}

	return art.Slot{Action: action, Facing: art.FacingOf(player.Faces)}
}

// heldKeys reads the arrow keys, taking their presses so nothing repeats.
func heldKeys(input *ui.Input) play.Direction {
	var held play.Direction
	for _, each := range []struct {
		key       ui.Key
		direction play.Direction
	}{{ui.KeyUp, play.North}, {ui.KeyRight, play.East}, {ui.KeyDown, play.South}, {ui.KeyLeft, play.West}} {
		if input.IsDown(each.key) {
			held |= each.direction
		}
		for input.Consume(each.key, ui.Plain()) {
			continue
		}
	}

	return held
}

// layoutStage places the stage's floor inside the stage, under its
// caption, at the largest whole size that fits. A stage too short for the
// floor at the tile's own size is left out.
func (s *State) layoutStage(docs frame.Docs) {
	within := s.board.stage
	if within.Empty() {
		s.stage.area = ui.Zero()

		return
	}
	tile := tileSize(docs)
	room := within.Inset(stagePad)
	room.Min.Y += ui.LineHeight
	room.Max.Y -= ui.LineHeight
	zoom := min(stageZoomMost, room.Dy()/(stageRows*tile))
	if zoom < 1 {
		s.board.stage, s.stage.area = ui.Zero(), ui.Zero()

		return
	}
	cell := zoom * tile
	cols := max(stageColsMin, min(stageColsMost, room.Dx()/cell))
	cols -= 1 - cols%ui.Half
	s.stage.fit(cols)
	corner := image.Pt(room.Min.X+(room.Dx()-cols*cell)/ui.Half, room.Min.Y+(room.Dy()-stageRows*cell)/ui.Half)
	s.stage.cell = cell
	s.stage.area = image.Rectangle{Min: corner, Max: corner.Add(image.Pt(cols*cell, stageRows*cell))}
}

// drawStage draws the stage: its caption, the floor, the figure where it
// stands or slides, showing what a game shows for it, and what that is in
// words.
func (s *State) drawStage(screen *ebiten.Image, _ frame.Docs, figure art.Figure) {
	within := s.board.stage
	if within.Empty() || s.stage.run == nil {
		return
	}
	ui.FillRound(screen, within, ui.Radius, ui.ColorStage())
	left := within.Min.X + stagePad
	s.theme.DrawLabel(screen, "Try it · the arrow keys walk the figure here, as a game shows it", left,
		within.Min.Y+stagePad, ui.ColorStageMuted())
	area, cell := s.stage.area, s.stage.cell
	for row := range stageRows {
		for col := range s.stage.cols {
			tone := cellDark
			if (row+col)%ui.Half == 0 {
				tone = cellLight
			}
			corner := area.Min.Add(image.Pt(col*cell, row*cell))
			ui.FillRect(screen, image.Rectangle{Min: corner, Max: corner.Add(image.Pt(cell, cell))},
				ui.HexAlpha(reverseTone, uint8(tone)))
		}
	}
	across, down := s.stage.run.Player().At()
	corner := area.Min.Add(image.Pt(int(math.Round(across*float64(cell))), int(math.Round(down*float64(cell)))))
	box := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(cell, cell))}
	slot := s.stage.slot()
	shown, shows := figure.Shows(slot, s.art.undrawn)
	said := artplugin.SlotLabel(slot)
	switch picture, held := s.art.picture(shown.Sprite); {
	case shows && held:
		drawPicture(screen, picture, box, shown.Flipped, false)
		if !shown.Own(slot) {
			said += " · showing " + borrowedWhole(shown)
		}
	default:
		centre := ui.Center(box)
		pen.FillCircle(screen, float32(centre.X), float32(centre.Y), float32(cell)/discShare, ui.ColorStageMuted(), true)
		said += " · nothing is drawn yet, so it shows as a character with no sprite"
	}
	s.theme.DrawText(screen, s.theme.FitText(said, within.Dx()-ui.Half*stagePad), left,
		within.Max.Y-stagePad-ui.LineHeight+ui.Gap, ui.ColorStageInk())
}

// reverseTone is the light the floor's cells are drawn in over the stage.
const reverseTone = 0xffffff
