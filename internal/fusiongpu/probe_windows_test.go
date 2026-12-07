//go:build windows

package fusiongpu

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Expos-AI/phosphor/internal/adl"
)

// Shows a different colour on each zone number, one at a time, then one
// colour on all of them. PHOSPHOR_GPU=colors to run.
func TestColors(t *testing.T) {
	if os.Getenv("PHOSPHOR_GPU") != "colors" {
		t.Skip("set PHOSPHOR_GPU=colors to change the graphics card's lights")
	}
	bus, err := adl.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	as, err := bus.Adapters()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range as {
		if !strings.Contains(strings.ToUpper(a.PNP), "1458&REV") {
			continue
		}
		c, err := Open(bus, a.Index)
		if err != nil {
			t.Fatal(err)
		}
		steps := [][3]uint8{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 0}, {255, 0, 255}, {255, 255, 255}}
		for z, s := range steps {
			if err := c.Static(z, s[0], s[1], s[2]); err != nil {
				t.Fatalf("zone %d: %v", z, err)
			}
			t.Logf("zone %d <- %v", z, s)
			time.Sleep(3 * time.Second)
		}
		for z := 0; z < Zones; z++ {
			if err := c.Static(z, 34, 211, 238); err != nil {
				t.Fatalf("zone %d: %v", z, err)
			}
			time.Sleep(120 * time.Millisecond)
		}
		t.Log("all zones <- teal")
		return
	}
	t.Fatal("no Gigabyte Radeon card found")
}
