package planner

import "testing"

func TestBuildSteps(t *testing.T) {
	if len(BuildSteps()) != 5 {
		t.Fatal()
	}
}
