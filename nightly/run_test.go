package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run47017970876() != 47017970876 {
		t.Fatal("wrong run")
	}
}
