package stage03

import "testing"

func TestSpecification(t *testing.T) {
	if err := Validate([]Requirement{{"AUTH-1", "gate", "inactive employee denied"}}); err != nil {
		t.Fatal(err)
	}
	for _, items := range [][]Requirement{nil, {{"x", "", "check"}}, {{"x", "gate", "check"}, {"x", "gate", "check"}}} {
		if Validate(items) == nil {
			t.Fatal("invalid specification accepted")
		}
	}
}
