package ui

import (
	"slices"
	"testing"
)

// A window being resized asks its elements for their height at one width after
// another, and those that stay the same keep their measures meanwhile. The last
// widths are the ones that are asked for again: with those not kept, every
// container measures its content twice, and the work doubles at each level.
func TestLastMeasuresAreKept(t *testing.T) {
	var col *node
	coreNewTester(func(c *context) {
		col = coreColumn(c).Children(func() { coreText(c, "one two three four five six seven eight nine ten") })
	}, 400, 400)
	forgetLayout(col)
	for i := range 3 * len(col.measures) {
		w := float32(300 - 10*i)
		h := naturalHeight(col, w, inf)
		if !slices.Contains(col.measures[:], measure{availW: w, h: h}) {
			t.Fatalf("the height at width %v, the %dth, was not kept", w, i+1)
		}
	}
}
