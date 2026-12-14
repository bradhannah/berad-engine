package pixelview_test

import (
	"slices"
	"testing"

	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/engine/art"
)

// TestATileGetsASecondSequence gives a tile of two frames another sequence
// (increment 91): a copy of the frame in hand, made first and then given
// to the sprite as one gesture, and taken in hand. It comes next after the
// sequence that was in hand, and that one after it. A letter takes a
// sequence in hand; its numbers say how often each comes next, and the
// last above none stays; a frame is added to it, timed and taken away; and
// its last frame goes with the sequence.
func TestATileGetsASecondSequence(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if f.offers("sequence-add") {
		t.Fatal("a tile that does not move is not offered + Sequence")
	}
	f.click("ui:frame-add")
	f.settle()
	if !f.offers("sequence-add") || f.offers("sequence-1") || f.offers("next-more-1") || !f.has("sequences:1") {
		t.Fatal("a tile of two frames has one sequence, and + Sequence")
	}
	before := len(f.requests.Commands)
	f.click("ui:sequence-add")
	f.settle()
	sent := f.requests.Commands[before:]
	if len(sent) != 2 || sent[0].Command.Edit != project.CreateEdit || sent[1].Command.Edit != artplugin.ArrangeEdit ||
		sent[0].Command.Gesture != sent[1].Command.Gesture {
		t.Fatalf("+ Sequence makes a drawing, then gives it to the sprite, as one gesture: %+v", sent)
	}
	said := "Added sequence B to Lantern, a copy of frame 2 of A: it comes next after A, and A after it"
	if !f.has("sequences:2") || !f.has("sequence:2") || !f.has("frames:1") || !f.has("frame:1") || !f.has("drawings:3") ||
		!f.has("next:1,0") || !f.has("lengths:15") || f.said(artplugin.ArrangeEdit) != said {
		t.Fatalf("the new sequence is one frame, in hand: %q", f.said(artplugin.ArrangeEdit))
	}
	sprite := f.spriteNow()
	motion := sprite.MotionOf(0)
	if err := sprite.Validate(); err != nil || !slices.Equal(motion.Then, []int{1, 1}) || len(motion.More) != 1 ||
		!slices.Equal(motion.More[0].Then, []int{1, 0}) || len(motion.More[0].Frames) != 1 {
		t.Fatalf("B comes next after A as often as A does, and A after B: %+v %v", motion, err)
	}
	for _, button := range []string{"sequence-1", "sequence-2", "next-less-1", "next-more-2", "frame-remove", "frame-less-1"} {
		if !f.offers(button) {
			t.Fatalf("a tile of two sequences has %s", button)
		}
	}
	f.click("ui:sequence-1")
	if !f.has("sequence:1") || !f.has("frames:2") || !f.has("frame:1") || !f.has("next:1,1") {
		t.Fatal("a letter takes its sequence in hand, at its first frame")
	}
	f.click("ui:next-more-1")
	f.settle()
	if !f.has("next:2,1") || f.said(artplugin.ArrangeEdit) != "When sequence A of Lantern ends, next is now A 2, B 1" {
		t.Fatalf("a number says how often a sequence comes next: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:next-less-2")
	f.settle()
	f.click("ui:next-less-1")
	f.settle()
	arranged := len(f.requests.Of(artplugin.ArrangeEdit))
	f.click("ui:next-less-1")
	f.settle()
	if !f.has("next:1,0") || len(f.requests.Of(artplugin.ArrangeEdit)) != arranged {
		t.Fatal("the last number above none stays: something comes next")
	}
	for range art.MaxWeight + 2 {
		f.click("ui:next-more-2")
		f.settle()
	}
	if !f.has("next:1,9") {
		t.Fatal("a number goes no higher than a weight does")
	}
	f.click("ui:sequence-2")
	f.click("ui:frame-add")
	f.settle()
	if !f.has("frames:2") || !f.has("frame:2") || !f.has("drawings:4") ||
		f.said(artplugin.ArrangeEdit) != "Added frame 2 to sequence B of Lantern, a copy of frame 1" {
		t.Fatalf("a frame is added to the sequence in hand: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:frame-more-1")
	f.settle()
	if !f.has("lengths:18,15") ||
		f.said(artplugin.ArrangeEdit) != "Frame 1 of sequence B of Lantern now shows for 0.30 s: a turn of 0.55 s" {
		t.Fatalf("a frame of the sequence in hand shows for longer: %q", f.said(artplugin.ArrangeEdit))
	}
	f.click("ui:sequence-1")
	if !f.has("lengths:15,15") {
		t.Fatal("the first sequence's frames keep their lengths")
	}
	f.click("ui:sequence-2")
	f.click("ui:frame-remove")
	f.settle()
	if !f.has("frames:1") || !f.has("sequences:2") ||
		f.said(artplugin.ArrangeEdit) != "Took frame 1 away from sequence B of Lantern" {
		t.Fatalf("Remove takes a frame from the sequence in hand: %q", f.said(artplugin.ArrangeEdit))
	}
	deleted := len(f.requests.Of(project.DeleteEdit))
	f.click("ui:frame-remove")
	f.settle()
	sprite = f.spriteNow()
	motion = sprite.MotionOf(0)
	if !f.has("sequences:1") || !f.has("frames:2") || !f.has("drawings:2") || f.offers("sequence-1") ||
		len(f.requests.Of(project.DeleteEdit)) != deleted+1 || sprite.Validate() != nil || motion.Several() ||
		len(motion.Then) != 0 || f.said(artplugin.ArrangeEdit) != "Took sequence B of Lantern away" {
		t.Fatalf("a sequence's last frame goes with the sequence: %q, %+v", f.said(artplugin.ArrangeEdit), motion)
	}
}

// TestTheFirstSequenceIsTakenAway takes a tile's first sequence away: the
// next becomes the first, and its first frame the tile itself. Where
// nothing would come next when another ends, the first does.
func TestTheFirstSequenceIsTakenAway(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:frame-add")
	f.settle()
	f.click("ui:sequence-add")
	f.settle()
	f.click("ui:sequence-1")
	f.click("ui:sequence-add")
	f.settle()
	if !f.has("sequences:3") || !f.has("sequence:3") || !f.has("next:1,0,0") {
		t.Fatal("a third sequence comes next after the one that was in hand")
	}
	// B is followed by C alone, and then C is taken away.
	f.click("ui:sequence-2")
	f.click("ui:next-more-3")
	f.settle()
	f.click("ui:next-less-1")
	f.settle()
	if !f.has("next:0,0,1") {
		t.Fatal("B is followed by C alone")
	}
	f.click("ui:sequence-3")
	f.click("ui:frame-remove")
	f.settle()
	motion := f.spriteNow().MotionOf(0)
	if !f.has("sequences:2") || !f.has("sequence:2") || !slices.Equal(motion.Then, []int{1, 1}) ||
		!slices.Equal(motion.More[0].Then, []int{1, 0}) {
		t.Fatalf("with C gone, A comes next after B: %+v", motion)
	}
	// A is taken down to one frame and then away: B is the tile now.
	f.click("ui:sequence-1")
	f.click("ui:frame-remove")
	f.settle()
	was := f.spriteNow()
	f.click("ui:frame-remove")
	f.settle()
	sprite := f.spriteNow()
	if !f.has("sequences:1") || !f.has("frames:1") || !f.has("drawings:1") || sprite.Moving() || sprite.Validate() != nil ||
		sprite.Tile != was.MotionOf(0).More[0].Frames[0].Tile || f.offers("sequence-add") || f.offers("frame-remove") {
		t.Fatalf("with A gone, B's frame is the tile itself: %+v", sprite)
	}
}

// TestSequencesPlayAsTheirNumbersSay plays a tile whose first sequence is
// always followed by its second, and the second by the first: each shows
// whole, for its frames' lengths, and a card is ringed only while its
// sequence shows.
func TestSequencesPlayAsTheirNumbersSay(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.click("ui:frame-add")
	f.settle()
	f.click("ui:sequence-add")
	f.settle()
	f.click("ui:sequence-1")
	f.click("ui:next-less-1")
	f.settle()
	if !f.has("next:0,1") {
		t.Fatal("A is always followed by B")
	}
	f.click("ui:frames-play")
	if !f.has("playing") || !f.has("showing-sequence:1") || !f.has("showing:1") {
		t.Fatal("Play starts at the first frame of the first sequence")
	}
	turned := 0
	for ; turned < 60 && !f.has("showing-sequence:2"); turned++ {
		f.idle(1)
	}
	if turned < 25 || turned > 34 {
		t.Fatalf("A's two frames of a quarter second show before B: %d frames", turned)
	}
	for turned = 0; turned < 60 && !f.has("showing-sequence:1"); turned++ {
		f.idle(1)
	}
	if turned < 12 || turned > 18 {
		t.Fatalf("B's one frame of a quarter second shows before A again: %d frames", turned)
	}
	if !f.has("sequence:1") || !f.has("frame:1") {
		t.Fatal("what is in hand stays in hand while the frames play")
	}
}

// TestATileIsCopiedWithItsSequences adds a tile to those picked at random:
// a copy of the tile in hand with every sequence, and + Frame in every
// tile puts a frame in the sequence each tile has in hand.
func TestATileIsCopiedWithItsSequences(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeIt(art.ArrangeRandom)
	f.click("ui:frame-add")
	f.settle()
	f.click("ui:sequence-add")
	f.settle()
	f.click("ui:next-more-1")
	f.settle()
	f.click("ui:tile-add")
	f.settle()
	sprite := f.spriteNow()
	first, copied := sprite.MotionOf(0), sprite.MotionOf(1)
	if err := sprite.Validate(); err != nil || !f.has("in-hand:2") || !f.has("drawings:6") || !f.has("sequences:2") ||
		!slices.Equal(copied.Then, first.Then) || !slices.Equal(copied.More[0].Then, []int{2, 0}) ||
		copied.More[0].Frames[0].Tile == first.More[0].Frames[0].Tile {
		t.Fatalf("the copy has the tile's sequences, each frame a drawing of its own: %+v %v", copied, err)
	}
	f.click("ui:sequence-2")
	f.click("ui:frame-every")
	f.settle()
	sprite = f.spriteNow()
	if !f.has("drawings:8") || !f.has("frames:2") || len(sprite.MotionOf(0).Next) != 1 ||
		len(sprite.MotionOf(0).More[0].Frames) != 2 || len(sprite.MotionOf(1).More[0].Frames) != 2 {
		t.Fatalf("each tile gets a frame in the sequence it has in hand: %+v", sprite.Moves)
	}
}
