package fusiongpu

import "testing"

type fakeBus struct {
	sent  [][]byte
	reply []byte
}

func (f *fakeBus) Write(_ int, addr byte, d []byte) error {
	f.sent = append(f.sent, append([]byte{addr}, d...))
	return nil
}
func (f *fakeBus) Read(int, byte, int) ([]byte, error) { return f.reply, nil }

func TestPackets(t *testing.T) {
	f := &fakeBus{reply: []byte{1, 1, 1, 3}}
	c, err := Open(f, 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Static(2, 10, 20, 30); err != nil {
		t.Fatal(err)
	}
	want := []byte{0x75, 0x12, 0x01, 0x01, 0x01, 0x0A, 10, 20, 30, 0, 2, 0}
	if got := f.sent[len(f.sent)-1]; len(got) != 65 || string(got[:len(want)]) != string(want) {
		t.Errorf("static packet % x", got[:12])
	}
	for _, p := range f.sent {
		if p[1] == 0x13 {
			t.Error("save command sent")
		}
	}
	if _, err := Open(&fakeBus{reply: []byte{0xFF, 0xFF, 0xFF, 0xFF}}, 0); err == nil {
		t.Error("accepted a wrong answer")
	}
}
