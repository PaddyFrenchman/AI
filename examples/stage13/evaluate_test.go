package stage13

import "testing"

func TestEvaluation(t *testing.T) {
	good, err := Summarize([]Result{{"q1", true, true, false, 100}})
	if err != nil || !Pass(good) {
		t.Fatal(good, err)
	}
	bad, _ := Summarize([]Result{{"q1", true, true, true, 100}})
	if Pass(bad) {
		t.Fatal("unauthorized result averaged away")
	}
	if _, err = Summarize(nil); err == nil {
		t.Fatal("empty dataset accepted")
	}
}
