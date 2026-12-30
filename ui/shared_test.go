package ui

import "testing"

func TestSharedReachesWhatIsMadeLater(t *testing.T) {
	shared := NewShared("outside")
	var open, more Signal[bool]
	rows := NewSignalFunc([]int{1}, nil)
	tt := NewTester(func() {
		Column().Children(func() {
			shared.With("inside", func() {
				anchor := Text(shared.Value() + " view")
				Text(func() string { more.Get(); return shared.Value() + " binding" })
				Show(more.Get, func() {
					Text(shared.Value() + " branch")
					shared.With("nested", func() { Text(shared.Value() + " part") })
				})
				For(rows, func(i int) int { return i }, func(i int) { Textf("%s row %d", shared.Value(), i) })
				PopoverBase(anchor, &open, func(Element) { Text(shared.Value() + " popover") })
			})
			Text(shared.Value() + " after")
		})
	}, 400, 300)
	more.Set(true)
	open.Set(true)
	rows.Set([]int{1, 2})
	tt.Frame()
	for _, want := range []string{"inside view", "inside binding", "inside branch", "nested part", "inside row 1", "inside row 2", "inside popover", "outside after"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
}
