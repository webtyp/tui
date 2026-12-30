package tui

import "testing"

// guideSample is a guide whose current step takes text or only a press.
type guideSample struct{ press bool }

func (guideSample) Name() string         { return "Guide" }
func (guideSample) Label() string        { return "Step" }
func (guideSample) Value() string        { return "" }
func (guideSample) Change(string)        {}
func (guideSample) WaitingForUser() bool { return true }
func (g guideSample) ShowAsButton() bool { return g.press }

func TestAStepWithNothingToTypeIsAButton(t *testing.T) {
	if k := CurrentKind(guideSample{press: true}); k != KindExecution {
		t.Errorf("a step that only takes a press is shown as %s", k)
	}
	if k := CurrentKind(guideSample{}); k != KindInteractive {
		t.Errorf("a step that takes text is shown as %s", k)
	}
	if k := CurrentKind(editSample{}); k != KindEdit {
		t.Errorf("a plain field is shown as %s", k)
	}
	if k, _ := Classify(guideSample{press: true}); k != KindInteractive {
		t.Errorf("the registered kind never changes with the step, got %s", k)
	}
}
