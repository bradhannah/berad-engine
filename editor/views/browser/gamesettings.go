package browser

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bradhannah/berad-engine/editor/client"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/protocol"
	"github.com/bradhannah/berad-engine/editor/ui"
	"github.com/bradhannah/berad-engine/editor/views/frame"
	"github.com/bradhannah/berad-engine/engine/game"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/play"
)

// The Settings inspector shows the game settings below the tile size: the
// screen's size in cells and where the player starts (increment 14), what
// shows the player (increment 71) and the walking pace (increment 88).

// tileSizeLines is how many lines explain the tile size, above the screen.
const tileSizeLines = 3

// gameSettings reads the project's game settings.
func (s *State) gameSettings(docs frame.Docs) (game.Settings, bool) {
	var settings game.Settings
	loaded := false
	docs.View(game.SettingsID(), func(document client.Document) {
		if found, ok := document.Model.(*gameplugin.SettingsDocument); ok {
			settings, loaded = found.Settings, true
		}
	})

	return settings, loaded
}

// layoutScreen places the screen's two fields below the tile size and what
// it decides.
func (s *State) layoutScreen(left int) {
	top := s.tileSize.Rect.Max.Y + ui.Gap + tileSizeLines*ui.LineHeight + panelGap + ui.LineHeight
	s.screenCols.Rect = image.Rect(left, top, left+tileSizeWidth, top+ui.ButtonH)
	rowsLeft := s.screenCols.Rect.Max.X + ui.Gap*ui.Half + s.theme.TextWidth("×") + ui.Gap*ui.Half
	s.screenRows.Rect = image.Rect(rowsLeft, top, rowsLeft+tileSizeWidth, top+ui.ButtonH)
	top = s.playerTop() + ui.Half*ui.LineHeight + ui.Gap
	width := frame.Inspector(s.size).Dx() - ui.Half*ui.Inset
	half := (width - buttonGap) / ui.Half
	s.playerChoose.Rect = image.Rect(left, top, left+half, top+ui.ButtonH)
	s.playerOpen.Rect = image.Rect(left+half+buttonGap, top, left+width, top+ui.ButtonH)
	top = s.playerChoose.Rect.Max.Y + panelGap + ui.LineHeight
	s.pace.Rect = image.Rect(left, top, left+tileSizeWidth, top+ui.ButtonH)
}

// startTop is where the player start's heading goes, below the screen's
// fields and their note, and playerTop where the player's heading goes,
// below the start.
func (s *State) startTop() int {
	return s.screenRows.Rect.Max.Y + ui.Gap + ui.LineHeight + panelGap
}

func (s *State) playerTop() int { return s.startTop() + ui.Half*ui.LineHeight + panelGap }

// updatePlayer handles the Settings inspector's buttons for what shows the
// player, a figure or a sprite (increments 71 and 86).
func (s *State) updatePlayer(input *ui.Input, ctx *frame.Context) {
	if s.playerChoose.Rect.Empty() {
		return
	}
	settings, _ := s.gameSettings(ctx.Docs)
	s.playerOpen.Disabled = settings.Player.IsZero()
	s.playerOpen.Label = s.openLabel(ctx.Docs, settings.Player)
	switch {
	case s.playerChoose.Update(input):
		s.chooseShownBy(ctx, "What shows the player?", "No sprite: a disc", dialogPlayerSprite, settings.Player)
	case s.playerOpen.Update(input):
		if !settings.Player.IsZero() {
			s.openShownBy(ctx, settings.Player)
		}
	}
}

// setPlayerSprite saves the figure or sprite chosen in the dialog for the
// player.
func (s *State) setPlayerSprite(ctx *frame.Context, chosen string) {
	sprite, err := ids.Parse(chosen)
	if chosen == noSprite || err != nil {
		sprite = ids.ULID{}
	}
	said := "The player is drawn as a disc"
	if !sprite.IsZero() {
		said = "The player is shown by " + s.index(ctx.Docs).Name(sprite, "what was chosen")
	}
	s.command(ctx, game.SettingsID(), gameplugin.PlayerEdit, "", gameplugin.PlayerArgs{Sprite: sprite},
		func(protocol.Result, error) { ctx.Frame.Status(said) }, nil)
}

// commitScreen saves the typed screen size, an odd number of cells across
// and down.
func (s *State) commitScreen(ctx *frame.Context) {
	typedColumns, typedRows := s.screenCols.Field.Value(), s.screenRows.Field.Value()
	_, columnsChanged := s.screenCols.Field.Commit()
	_, rowsChanged := s.screenRows.Field.Commit()
	if !columnsChanged && !rowsChanged {
		s.focus.Set(nil)

		return
	}
	columns, columnsErr := strconv.Atoi(strings.TrimSpace(typedColumns))
	rows, rowsErr := strconv.Atoi(strings.TrimSpace(typedRows))
	if columnsErr != nil || rowsErr != nil || game.CheckScreen(columns, rows) != nil {
		s.screenCols.Field.Failed()
		s.screenRows.Field.Failed()
		ctx.Frame.Status(fmt.Sprintf("Enter odd numbers of cells from %d to %d", game.MinScreen, game.MaxScreen))

		return
	}
	failed := func() {
		s.screenCols.Field.Failed()
		s.screenRows.Field.Failed()
	}
	s.command(ctx, game.SettingsID(), gameplugin.ScreenEdit, "", gameplugin.ScreenArgs{Columns: columns, Rows: rows},
		func(protocol.Result, error) {
			s.focus.Set(nil)
			s.screenCols.Field.Revert()
			s.screenRows.Field.Revert()
			ctx.Frame.Status(fmt.Sprintf("The screen shows %d by %d cells", columns, rows))
		}, failed)
}

// paceBottom is where the Settings inspector ends: under the line that says
// what the walking pace sets.
func (s *State) paceBottom() int { return s.pace.Rect.Max.Y + ui.Gap + ui.LineHeight + ui.Gap }

// cellsASecond says a pace in words, as "4 cells a second".
func cellsASecond(pace int) string {
	if pace == 1 {
		return "1 cell a second"
	}

	return strconv.Itoa(pace) + " cells a second"
}

// commitPace saves the typed walking pace, a whole number of cells a second.
func (s *State) commitPace(ctx *frame.Context) {
	typed := s.pace.Field.Value()
	if _, changed := s.pace.Field.Commit(); !changed {
		s.focus.Set(nil)

		return
	}
	pace, err := strconv.Atoi(strings.TrimSpace(typed))
	if err != nil || game.CheckPace(pace) != nil {
		s.pace.Field.Failed()
		ctx.Frame.Status(fmt.Sprintf("Enter a whole number of cells a second from %d to %d", play.MinPace, play.MaxPace))

		return
	}
	s.command(ctx, game.SettingsID(), gameplugin.PaceEdit, "", gameplugin.PaceArgs{Pace: pace},
		func(protocol.Result, error) {
			s.focus.Set(nil)
			s.pace.Field.Revert()
			ctx.Frame.Status("The player and the NPCs walk " + cellsASecond(pace))
		}, s.pace.Field.Failed)
}

// hasPaceState answers "pace:<cells>": the pace the project's game walks at,
// in cells a second, as saved.
func (s *State) hasPaceState(docs frame.Docs, state string) (bool, bool) {
	want, asked := strings.CutPrefix(state, "pace:")
	if !asked {
		return false, false
	}
	settings, loaded := s.gameSettings(docs)

	return loaded && strconv.Itoa(settings.WalkingPace()) == want, true
}

// drawPace draws the walking pace: its field, its unit and what it sets.
func (s *State) drawPace(screen *ebiten.Image, left int) {
	if s.pace.Rect.Empty() {
		return
	}
	s.theme.Heading(screen, "WALKING PACE", left, s.pace.Rect.Min.Y-ui.LineHeight)
	s.pace.Draw(screen)
	textY := s.pace.Rect.Min.Y + (ui.ButtonH-ui.TextSize)/ui.Half - 1
	s.theme.DrawText(screen, "cells a second", s.pace.Rect.Max.X+ui.Gap*ui.Half, textY, ui.ColorMuted())
	s.theme.DrawText(screen, "How fast the player and the NPCs walk.", left, s.pace.Rect.Max.Y+ui.Gap, ui.ColorSubdued())
}

// drawScreen draws the screen's fields and the player start.
func (s *State) drawScreen(screen *ebiten.Image, docs frame.Docs, left int) {
	if s.screenCols.Rect.Empty() {
		return
	}
	s.theme.Heading(screen, "SCREEN", left, s.screenCols.Rect.Min.Y-ui.LineHeight)
	s.screenCols.Draw(screen)
	textY := s.screenCols.Rect.Min.Y + (ui.ButtonH-ui.TextSize)/ui.Half - 1
	s.theme.DrawText(screen, "×", s.screenCols.Rect.Max.X+ui.Gap*ui.Half, textY, ui.ColorMuted())
	s.screenRows.Draw(screen)
	s.theme.DrawText(screen, "cells", s.screenRows.Rect.Max.X+ui.Gap*ui.Half, textY, ui.ColorMuted())
	top := s.screenRows.Rect.Max.Y + ui.Gap
	s.theme.DrawText(screen, "Odd numbers, so the player is in the middle.", left, top, ui.ColorSubdued())
	top = s.startTop()
	s.theme.Heading(screen, "PLAYER START", left, top)
	top += ui.LineHeight
	settings, _ := s.gameSettings(docs)
	line, ink := "Not placed. Right-click a cell on a map.", ui.ColorMuted()
	if start := settings.Start; !start.IsZero() {
		index := s.index(docs)
		line = fmt.Sprintf("%s, %s, cell %d,%d", index.Name(start.Zone, "a deleted zone"),
			index.Name(start.Floor, "a deleted floor"), start.Col, start.Row)
		ink = ui.ColorInk()
	}
	s.theme.DrawText(screen, line, left, top, ink)
	top = s.playerTop()
	s.theme.Heading(screen, "PLAYER", left, top)
	shown, shownInk := playerDisc, ui.ColorMuted()
	if !settings.Player.IsZero() {
		shown, shownInk = s.shownByLine(docs, settings.Player, playerDisc), ui.ColorInk()
	}
	s.theme.DrawText(screen, shown, left, top+ui.LineHeight, shownInk)
	s.playerChoose.Draw(screen, s.theme)
	s.playerOpen.Draw(screen, s.theme)
	s.drawPace(screen, left)
}
