package orchestrator_test

import (
	"testing"

	"github.com/bradhannah/berad-engine/editor/orchestrator"
	"github.com/bradhannah/berad-engine/editor/plugin"
	artplugin "github.com/bradhannah/berad-engine/editor/plugins/art"
	"github.com/bradhannah/berad-engine/editor/plugins/definition"
	gameplugin "github.com/bradhannah/berad-engine/editor/plugins/game"
	"github.com/bradhannah/berad-engine/editor/plugins/npc"
	"github.com/bradhannah/berad-engine/editor/plugins/project"
	"github.com/bradhannah/berad-engine/editor/plugins/tilefloor"
	"github.com/bradhannah/berad-engine/editor/plugins/workflow"
	"github.com/bradhannah/berad-engine/editor/plugins/zone"
	"github.com/bradhannah/berad-engine/engine/ids"
	"github.com/bradhannah/berad-engine/engine/tiles"
)

// withDefinitions gives an orchestrator the plug-ins a project's first
// definitions are made from.
func withDefinitions(t testing.TB) func(*orchestrator.Config) {
	t.Helper()

	return func(cfg *orchestrator.Config) {
		registry, err := plugin.NewRegistry(
			project.Plugin(), tilefloor.Plugin(), zone.Plugin(), notePlugin(), workflow.Plugin(), npc.Plugin(),
			artplugin.Plugin(), gameplugin.Plugin(), definition.Plugin(),
		)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Registry = registry
	}
}

// definitionsOf lists the definitions a project holds on disk, by ID.
func definitionsOf(t testing.TB, dir string) map[ids.ULID]string {
	t.Helper()
	cfg := baseConfig(t, dir)
	withDefinitions(t)(&cfg)
	orch, err := orchestrator.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	documents, err := orch.Documents()
	if err != nil {
		t.Fatal(err)
	}
	held := map[ids.ULID]string{}
	for _, document := range documents {
		if document.Format == tiles.FormatName {
			held[document.ID] = document.Name
		}
	}
	if err := orch.Close(); err != nil {
		t.Fatal(err)
	}

	return held
}

// TestAProjectsFirstDefinitionsAreMadeOnce opens a project made before
// definitions (increment 71): it is given the built-in ten as its own, and
// no lettered wall family, since its floor uses none. One its floor uses is
// kept from being deleted; one no floor uses is deleted, and opening the
// project again does not make it again.
func TestAProjectsFirstDefinitionsAreMadeOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	createProject(t, dir)
	const ten = 10
	first := definitionsOf(t, dir)
	grass, _ := tiles.BuiltInID("grass")
	water, _ := tiles.BuiltInID("water")
	family, _ := tiles.BuiltInID("wall.a")
	if len(first) != ten || first[grass] != "Grass" || first[water] != "Water" || first[family] != "" {
		t.Fatalf("a project made before opens with the ten as its own: %v", first)
	}
	h := start(t, dir, withDefinitions(t))
	view := h.dial(t, "browser")
	result, err := command(t, view, project.IndexID(), project.DeleteEdit, "", project.DocumentArgs{ID: grass})
	refused(t, result, err, "used by Floor 1")
	mustCommand(t, view, project.IndexID(), project.DeleteEdit, "", project.DocumentArgs{ID: water})
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
	again := definitionsOf(t, dir)
	if _, back := again[water]; back || len(again) != ten-1 || again[grass] != "Grass" {
		t.Fatalf("a definition deleted is not made again: %v", again)
	}
}
