package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run47265172814() != 47265172814 {
		t.Fatal("wrong run")
	}
}
