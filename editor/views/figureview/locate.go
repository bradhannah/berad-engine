package figureview

import (
	"image"
	"strconv"
	"strings"

	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/figureart"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/art"
)

// Locate finds a named part of the window for input scripts: "slot:<slot>"
// for a slot's card, as "slot:walk:west"; "ui:<id>" for one of the
// inspector's buttons, or a button or row of the open dialog; and
// "state:…" for scripts waiting for the window:
//
//   - "loaded" once the figure has arrived;
//   - "hand:<slot>" while that slot is in hand;
//   - "holds:<slot>=<sprite>" while the slot holds the sprite of that
//     name, and "holds:<slot>=" while it is empty;
//   - "shows:<slot>=<what>" for what a character shows in the slot: the
//     slot whose sprite is drawn, with ":flipped" when it is turned over,
//     as "shows:walk:west=walk:east:flipped", or "nothing";
//   - "faces:<way>:<what>" for the figure on the stage, as a game's own
//     window says it: the way it faces and what shows for it, as
//     "faces:west:walk:east:flipped";
//   - "frame:<number>" for the frame of its sprite the figure shows on
//     the stage, counted from one;
//   - "at:C,R" when the figure stands still on that cell of the stage;
//   - "choosing" while the dialog that chooses a sprite is open;
//   - "used:<words>" while the heading says that of who shows the figure,
//     as "used:Used by the player.".
func (s *State) Locate(locate string, docs frame.Docs) (image.Point, bool) {
	kind, value, _ := strings.Cut(locate, ":")
	figure, loaded := s.current(docs)
	if loaded {
		s.art.Refresh(docs, figure, figureart.TileSize(docs))
		s.layout(docs, figure)
	}
	switch kind {
	case "state":
		return image.Pt(0, 0), loaded && s.hasState(value, docs, figure)
	case "slot":
		if slot, named := art.SlotNamed(value); named && loaded {
			return ui.Center(s.board.card(slot)), true
		}
	case "ui":
		if s.dialog != nil {
			return s.dialog.Locate(value, image.Rectangle{Min: image.Pt(0, 0), Max: s.size})
		}
		for _, button := range []*ui.Button{s.newHere, s.choose, s.open} {
			if button.ID == value && !button.Rect.Empty() && loaded {
				return ui.Center(button.Rect), true
			}
		}
	}

	return image.Pt(0, 0), false
}

// shownAs says what a slot shows for input scripts: the slot whose sprite
// is drawn, with ":flipped" when it is turned over, or "nothing".
func (s *State) shownAs(figure art.Figure, slot art.Slot) string {
	shown, ok := figure.Shows(slot, s.art.Undrawn)
	if !ok {
		return "nothing"
	}
	if shown.Flipped {
		return shown.From.String() + ":flipped"
	}

	return shown.From.String()
}

func (s *State) hasState(state string, docs frame.Docs, figure art.Figure) bool {
	kind, value, _ := strings.Cut(state, ":")
	switch kind {
	case "loaded":
		return true
	case "choosing":
		return s.dialog != nil
	case "used":
		return s.usedBy(docs) == value
	case "hand":
		return s.slot.String() == value
	case "holds", "shows":
		return s.slotState(kind, value, docs, figure)
	case "faces":
		slot := s.stage.slot()

		return s.stage.run != nil && value == slot.Facing.String()+":"+s.shownAs(figure, slot)
	case "frame":
		shown, shows := figure.Shows(s.stage.slot(), s.art.Undrawn)

		return s.stage.run != nil && shows &&
			strconv.Itoa(s.art.FrameAt(shown.Sprite, s.stage.since(shown.Sprite))+1) == value
	case "at":
		if s.stage.run == nil {
			return false
		}
		player := s.stage.run.Player()

		return !player.Moving() && value == strconv.Itoa(player.Cell.X)+","+strconv.Itoa(player.Cell.Y)
	}

	return false
}

// slotState answers "holds:<slot>=<sprite>" and "shows:<slot>=<what>".
func (s *State) slotState(kind, value string, docs frame.Docs, figure art.Figure) bool {
	named, want, _ := strings.Cut(value, "=")
	slot, known := art.SlotNamed(named)
	if !known {
		return false
	}
	if kind == "shows" {
		return s.shownAs(figure, slot) == want
	}
	sprite := figure.Sprite(slot)

	return (sprite.IsZero() && want == "") || (!sprite.IsZero() && figureart.Name(docs, sprite, "") == want)
}
