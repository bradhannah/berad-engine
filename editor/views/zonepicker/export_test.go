package zonepicker

import "github.com/hajimehoshi/ebiten/v2"

// Look returns a zone's ground floor as the picker draws it small, for
// tests.
func (p *Picker) Look(each Zone) *ebiten.Image { return p.looks.ground(each) }
