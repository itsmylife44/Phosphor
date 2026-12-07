//go:build windows

package adl

import (
	"os"
	"strings"
	"testing"
)

// Lists the cards and asks a Gigabyte card's lighting controller who it is
// (the question OpenRGB asks on detection; no colour is sent).
// PHOSPHOR_GPU=1 to run.
func TestProbe(t *testing.T) {
	if os.Getenv("PHOSPHOR_GPU") == "" {
		t.Skip("set PHOSPHOR_GPU=1 to talk to the graphics card")
	}
	c, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	as, err := c.Adapters()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range as {
		t.Logf("adapter %d bus %d %q %s", a.Index, a.Bus, a.Name, a.PNP)
		if !strings.Contains(strings.ToUpper(a.PNP), "1458&REV") { // Gigabyte's board
			continue
		}
		q := make([]byte, 64)
		q[0], q[1] = 0x10, 0x01
		if err := c.Write(a.Index, 0x75, q); err != nil {
			t.Logf("  0x75 write: %v", err)
		} else if r, err := c.Read(a.Index, 0x75, 4); err != nil {
			t.Logf("  0x75 read: %v", err)
		} else {
			t.Logf("  0x75 answers % x (want 01 01|02 01)", r)
		}
		q = make([]byte, 8)
		q[0] = 0xAB
		if err := c.Write(a.Index, 0x73, q); err != nil {
			t.Logf("  0x73 write: %v", err)
		} else if r, err := c.Read(a.Index, 0x73, 4); err != nil {
			t.Logf("  0x73 read: %v", err)
		} else {
			t.Logf("  0x73 answers % x (want ab ..)", r)
		}
	}
}
