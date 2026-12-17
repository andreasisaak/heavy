package guard_test

import (
	"testing"
)

func TestStepAfterAReloadRewritesTheHerdrPluginOfAnOlderVersion(t *testing.T) {
	data := t.TempDir()
	if err := pluginOf(t, data, "1.0.0").Generate(); err != nil {
		t.Fatal(err)
	}
	world := newWorld(t)
	world.herdr = pluginOf(t, data, "1.0.1")

	got := world.step(t, stepCall("claude", "git status", t.TempDir(), false, nil))

	check(t, "verdict", got.Verdict, "pass")
	check(t, "manifest", manifestIn(t, world.herdr), pluginOf(t, data, "1.0.1").Manifest())
}
