//go:build windows

// Package adl reaches the I2C bus of a Radeon graphics card through AMD's
// own driver library (atiadlxx.dll, installed with the driver), which is
// how the card's lighting controller is addressed. No extra driver.
package adl

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dll          = windows.NewLazySystemDLL("atiadlxx.dll")
	procCreate   = dll.NewProc("ADL2_Main_Control_Create")
	procDestroy  = dll.NewProc("ADL2_Main_Control_Destroy")
	procAdapters = dll.NewProc("ADL2_Adapter_AdapterInfoX4_Get")
	procI2C      = dll.NewProc("ADL2_Display_WriteAndReadI2C")
)

// The library asks the caller for memory; it must not be Go memory.
var allocCB = windows.NewCallback(func(size uintptr) uintptr {
	p, _ := windows.LocalAlloc(windows.LPTR, uint32(size))
	return p
})

type adapterInfo struct {
	Size, AdapterIndex                   int32
	UDID                                 [256]byte
	Bus, Device, Function, VendorID      int32
	AdapterName, DisplayName             [256]byte
	Present, Exist                       int32
	DriverPath, DriverPathExt, PNPString [256]byte
	OSDisplayIndex                       int32
	InfoMask, InfoValue                  int32
}

type i2c struct {
	Size, Line, Address, Offset, Action, Speed, DataSize int32
	Data                                                 *byte
}

const (
	lineOEM     = 1 // the bus the board maker's own chips sit on
	actionRead  = 1
	actionWrite = 2
)

// Adapter is one graphics card as the driver lists it.
type Adapter struct {
	Index int
	Bus   int
	Name  string
	PNP   string // PCI\VEN_1002&DEV_7550&SUBSYS_24261458&REV_C0
}

// Context is an open session with the driver library.
type Context struct{ h uintptr }

// Open loads the AMD driver library. It fails on a PC without a Radeon.
func Open() (*Context, error) {
	if err := dll.Load(); err != nil {
		return nil, fmt.Errorf("no AMD graphics driver: %w", err)
	}
	for _, p := range []*windows.LazyProc{procCreate, procDestroy, procAdapters, procI2C} {
		if err := p.Find(); err != nil {
			return nil, err
		}
	}
	c := &Context{}
	if r, _, _ := procCreate.Call(allocCB, 1, uintptr(unsafe.Pointer(&c.h))); int32(r) != 0 {
		return nil, fmt.Errorf("ADL2_Main_Control_Create: %d", int32(r))
	}
	return c, nil
}

func (c *Context) Close() { procDestroy.Call(c.h); c.h = 0 }

func cstr(b []byte) string {
	if i := strings.IndexByte(string(b), 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// Adapters lists the cards, one entry per card (the driver lists one per
// display output).
func (c *Context) Adapters() ([]Adapter, error) {
	var n int32
	var list *adapterInfo
	if r, _, _ := procAdapters.Call(c.h, ^uintptr(0), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&list))); int32(r) != 0 || n <= 0 || list == nil {
		return nil, fmt.Errorf("ADL2_Adapter_AdapterInfoX4_Get: %d (%d adapters)", int32(r), n)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(list)))
	infos := unsafe.Slice(list, n)
	var out []Adapter
	seen := map[int32]bool{}
	for _, a := range infos {
		if seen[a.Bus] || a.Present == 0 || !strings.HasPrefix(cstr(a.PNPString[:]), "PCI\\") { // the driver leaves Size empty; the PNP id shows the layout is right
			continue
		}
		seen[a.Bus] = true
		out = append(out, Adapter{Index: int(a.AdapterIndex), Bus: int(a.Bus), Name: cstr(a.AdapterName[:]), PNP: cstr(a.PNPString[:])})
	}
	return out, nil
}

func (c *Context) xfer(adapter int, addr byte, action int32, buf []byte) error {
	if len(buf) == 0 {
		return nil
	}
	x := i2c{Line: lineOEM, Address: int32(addr) << 1, Action: action, Speed: 100, DataSize: int32(len(buf)), Data: &buf[0]}
	x.Size = int32(unsafe.Sizeof(x))
	if r, _, _ := procI2C.Call(c.h, uintptr(adapter), uintptr(unsafe.Pointer(&x))); int32(r) != 0 {
		return fmt.Errorf("I2C at 0x%02X: driver error %d", addr, int32(r))
	}
	return nil
}

// Write sends bytes to the chip at a 7-bit address on the card's OEM bus.
func (c *Context) Write(adapter int, addr byte, data []byte) error {
	return c.xfer(adapter, addr, actionWrite, data)
}

// Read reads n bytes from the chip at a 7-bit address.
func (c *Context) Read(adapter int, addr byte, n int) ([]byte, error) {
	buf := make([]byte, n)
	return buf, c.xfer(adapter, addr, actionRead, buf)
}
