package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run46744043575() != 46744043575 {
		t.Fatal("wrong run")
	}
}
