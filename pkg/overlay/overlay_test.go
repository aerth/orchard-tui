package overlay

import "testing"

func TestInactive(t *testing.T) {
	var o Overlay
	if o.Active() {
		t.Fatal("zero Overlay should be inactive")
	}
	if o.Height() != 0 {
		t.Fatalf("inactive Height = %d, want 0", o.Height())
	}
	if o.View() != "" {
		t.Fatalf("inactive View = %q, want empty", o.View())
	}
}

func TestHeight(t *testing.T) {
	o := Overlay{Lines: []string{"a", "b", "c"}}
	if !o.Active() {
		t.Fatal("expected active")
	}
	if o.Height() != 3 {
		t.Fatalf("Height = %d, want 3", o.Height())
	}
	if got, want := o.View(), "a\nb\nc"; got != want {
		t.Fatalf("View = %q, want %q", got, want)
	}
}
