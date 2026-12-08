// Package fusiongpu talks to the lighting controller of recent Gigabyte
// graphics cards ("RGB Fusion 2", the 64-byte protocol at I2C address
// 0x75), as OpenRGB documents it. The command that saves to the card's
// memory (0x13) is never sent.
package fusiongpu

import (
	"errors"
	"fmt"
	"time"
)

const (
	Addr = 0x75

	pktLen     = 64
	cmdDetect  = 0x10
	cmdMode    = 0x12 // at most about nine a second
	modeStatic = 0x01
	brightMax  = 0x0A

	// Zones is how many zone numbers the vendor's software writes.
	Zones = 6
)

// Bus is the card's I2C bus, as internal/adl gives it.
type Bus interface {
	Write(adapter int, addr byte, data []byte) error
	Read(adapter int, addr byte, n int) ([]byte, error)
}

// Controller is one card's lighting controller.
type Controller struct {
	bus     Bus
	adapter int
	Reply   [4]byte // what it answered when asked who it is
}

// Open asks the controller who it is; no light changes.
func Open(bus Bus, adapter int) (c *Controller, err error) {
	// The first exchange after a pause is sometimes refused outright.
	for try := 0; try < 3; try++ {
		if c, err = open(bus, adapter); err == nil {
			return c, nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil, err
}

func open(bus Bus, adapter int) (*Controller, error) {
	q := make([]byte, pktLen)
	q[0], q[1] = cmdDetect, 0x01
	if err := write(bus, adapter, q); err != nil {
		return nil, err
	}
	r, err := bus.Read(adapter, Addr, 4)
	if err != nil {
		return nil, err
	}
	if len(r) < 4 || r[0] != 0x01 || (r[1] != 0x01 && r[1] != 0x02) || r[2] != 0x01 {
		return nil, fmt.Errorf("not a Gigabyte lighting controller (answered % x)", r)
	}
	c := &Controller{bus: bus, adapter: adapter}
	copy(c.Reply[:], r)
	return c, nil
}

// Static shows one colour on a zone until something else is sent or the
// PC is powered off.
func (c *Controller) Static(zone int, r, g, b uint8) error {
	return c.send(cmdMode, modeStatic, 0x01, zone, r, g, b)
}

func (c *Controller) send(typ, mode, speed byte, zone int, r, g, b uint8) error {
	if zone < 0 || zone >= Zones {
		return errors.New("no such zone")
	}
	p := make([]byte, pktLen)
	p[0], p[1], p[2], p[3], p[4] = typ, 0x01, mode, speed, brightMax
	p[5], p[6], p[7] = r, g, b
	p[9] = byte(zone)
	return write(c.bus, c.adapter, p)
}

// write retries: the driver now and then refuses a transfer that works a
// moment later (the bus is shared with the card's own housekeeping).
func write(bus Bus, adapter int, p []byte) (err error) {
	for try := 0; try < 4; try++ {
		if err = bus.Write(adapter, Addr, p); err == nil {
			return nil
		}
		time.Sleep(60 * time.Millisecond)
	}
	return err
}
