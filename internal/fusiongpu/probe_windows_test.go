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
		all := func(name string, typ, mode, speed byte, r, g, b uint8) {
			for z := 0; z < Zones; z++ {
				if err := c.send(typ, mode, speed, z, r, g, b); err != nil {
					t.Fatalf("%s zone %d: %v", name, z, err)
				}
				time.Sleep(120 * time.Millisecond)
			}
			t.Log(name)
			time.Sleep(8 * time.Second)
		}
		all("1 static red, all zones", 0x12, 0x01, 0x00, 255, 0, 0)
		all("2 direct green, all zones", 0x16, 0x00, 0x00, 0, 255, 0)
		all("3 off, all zones", 0x12, 0x00, 0x00, 0, 0, 0)
		all("4 static blue, all zones", 0x12, 0x01, 0x01, 0, 0, 255)
		return
	}
	t.Fatal("no Gigabyte Radeon card found")
}
