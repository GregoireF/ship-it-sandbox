package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run47829699073() != 47829699073 {
		t.Fatal("wrong run")
	}
}
