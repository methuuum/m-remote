package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var interactive atomic.Bool
var historyMu sync.Mutex
var history []string
var captureMu sync.Mutex
var inputMu sync.Mutex
var filenameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()-]{0,119}$`)

func record(s string) {
	historyMu.Lock()
	defer historyMu.Unlock()
	history = append(history, time.Now().Format("15:04:05")+"  "+s)
	if len(history) > 100 {
		history = history[len(history)-100:]
	}
}
func historyText() string {
	historyMu.Lock()
	defer historyMu.Unlock()
	return strings.Join(history, "\n")
}

type rect struct{ Left, Top, Right, Bottom int32 }

var displayMu sync.Mutex
var displayResult []rect
var displayCB = syscall.NewCallback(func(h, dc, p, data uintptr) uintptr {
	displayResult = append(displayResult, *(*rect)(unsafe.Pointer(p)))
	return 1
})

func displays() []rect {
	displayMu.Lock()
	defer displayMu.Unlock()
	displayResult = nil
	call(user, "EnumDisplayMonitors", 0, 0, displayCB, 0)
	return append([]rect{}, displayResult...)
}
func capture(m, maxWidth, quality int, w io.Writer) error {
	captureMu.Lock()
	defer captureMu.Unlock()
	ds := displays()
	if m < 0 || m >= len(ds) {
		return fmt.Errorf("invalid display")
	}
	r := ds[m]
	sw, sh := int(r.Right-r.Left), int(r.Bottom-r.Top)
	if sw < 1 || sh < 1 {
		return fmt.Errorf("invalid resolution")
	}
	if maxWidth < 320 || maxWidth > 3840 {
		maxWidth = 1280
	}
	dw, dh := sw, sh
	if dw > maxWidth {
		dw = maxWidth
		dh = sh * dw / sw
	}
	if dh < 1 || dh > 4320 {
		return fmt.Errorf("resolution unsupported")
	}
	if quality < 20 || quality > 90 {
		quality = 65
	}
	dc := call(user, "GetDC", 0)
	if dc == 0 {
		return fmt.Errorf("desktop unavailable")
	}
	defer call(user, "ReleaseDC", 0, dc)
	mem := call(gdi, "CreateCompatibleDC", dc)
	if mem == 0 {
		return fmt.Errorf("DC unavailable")
	}
	defer call(gdi, "DeleteDC", mem)
	bmp := call(gdi, "CreateCompatibleBitmap", dc, uintptr(dw), uintptr(dh))
	if bmp == 0 {
		return fmt.Errorf("bitmap unavailable")
	}
	defer call(gdi, "DeleteObject", bmp)
	old := call(gdi, "SelectObject", mem, bmp)
	call(gdi, "SetStretchBltMode", mem, 4)
	ok := call(gdi, "StretchBlt", mem, 0, 0, uintptr(dw), uintptr(dh), dc, uintptr(r.Left), uintptr(r.Top), uintptr(sw), uintptr(sh), 0x00cc0020)
	call(gdi, "SelectObject", mem, old)
	if ok == 0 {
		return fmt.Errorf("capture failed")
	}
	hdr := [40]byte{}
	binary.LittleEndian.PutUint32(hdr[:], 40)
	binary.LittleEndian.PutUint32(hdr[4:], uint32(dw))
	binary.LittleEndian.PutUint32(hdr[8:], uint32(-dh))
	binary.LittleEndian.PutUint16(hdr[12:], 1)
	binary.LittleEndian.PutUint16(hdr[14:], 32)
	pixels := make([]byte, dw*dh*4)
	if call(gdi, "GetDIBits", mem, bmp, 0, uintptr(dh), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&hdr[0])), 0) == 0 {
		return fmt.Errorf("read failed")
	}
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+2], pixels[i+3] = pixels[i+2], pixels[i], 255
	}
	return jpeg.Encode(w, &image.RGBA{Pix: pixels, Stride: dw * 4, Rect: image.Rect(0, 0, dw, dh)}, &jpeg.Options{Quality: quality})
}
func keyboard(vk, scan uint16, flags uint32) bool {
	var in [40]byte
	binary.LittleEndian.PutUint32(in[:], 1)
	binary.LittleEndian.PutUint16(in[8:], vk)
	binary.LittleEndian.PutUint16(in[10:], scan)
	binary.LittleEndian.PutUint32(in[12:], flags)
	return call(user, "SendInput", 1, uintptr(unsafe.Pointer(&in[0])), 40) == 1
}
func press(vk uint16) { keyboard(vk, 0, 0); keyboard(vk, 0, 2) }
func clipText() (string, error) {
	if call(user, "OpenClipboard", 0) == 0 {
		return "", fmt.Errorf("clipboard busy")
	}
	defer call(user, "CloseClipboard")
	h := call(user, "GetClipboardData", 13)
	if h == 0 {
		return "", nil
	}
	p := call(kernel, "GlobalLock", h)
	if p == 0 {
		return "", fmt.Errorf("clipboard unavailable")
	}
	defer call(kernel, "GlobalUnlock", h)
	size := call(kernel, "GlobalSize", h) / 2
	if size > 32768 {
		size = 32768
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), int(size))), nil
}
func setClip(s string) error {
	u, e := syscall.UTF16FromString(s)
	if e != nil || len(u) > 32768 {
		return fmt.Errorf("invalid text")
	}
	if call(user, "OpenClipboard", mainWindow) == 0 {
		return fmt.Errorf("clipboard busy")
	}
	defer call(user, "CloseClipboard")
	h := call(kernel, "GlobalAlloc", 2, uintptr(len(u)*2))
	if h == 0 {
		return fmt.Errorf("allocation failed")
	}
	p := call(kernel, "GlobalLock", h)
	if p == 0 {
		call(kernel, "GlobalFree", h)
		return fmt.Errorf("lock failed")
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	call(kernel, "GlobalUnlock", h)
	call(user, "EmptyClipboard")
	if call(user, "SetClipboardData", 13, h) == 0 {
		call(kernel, "GlobalFree", h)
		return fmt.Errorf("set failed")
	}
	return nil
}

type memStatus struct {
	Length, Load                                                             uint32
	Total, Avail, PageTotal, PageAvail, VirtualTotal, VirtualAvail, Extended uint64
}

var cpuMu sync.Mutex
var prevIdle, prevKernel, prevUser uint64

func stats() map[string]any {
	cpuMu.Lock()
	defer cpuMu.Unlock()
	m := memStatus{Length: 64}
	call(kernel, "GlobalMemoryStatusEx", uintptr(unsafe.Pointer(&m)))
	var idle, k, u uint64
	cpu := -1.0
	if call(kernel, "GetSystemTimes", uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u))) != 0 {
		if prevKernel != 0 && k+u > prevKernel+prevUser {
			total := k + u - prevKernel - prevUser
			delta := idle - prevIdle
			cpu = 100 * (1 - float64(delta)/float64(total))
		}
		prevIdle, prevKernel, prevUser = idle, k, u
	}
	var power [12]byte
	power[0], power[2] = 255, 255
	call(kernel, "GetSystemPowerStatus", uintptr(unsafe.Pointer(&power[0])))
	return map[string]any{"battery_percent": power[2], "ac_online": power[0], "cpu_percent": cpu, "ram_total_bytes": m.Total, "ram_used_bytes": m.Total - m.Avail, "ram_percent": m.Load}
}
func shareDir() (string, error) {
	d, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	d = filepath.Join(d, "M Remote", "Transfers")
	e = os.MkdirAll(d, 0700)
	return d, e
}
func safeFile(s string) bool {
	if !filenameRE.MatchString(s) || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") {
		return false
	}
	base := strings.ToUpper(strings.Split(s, ".")[0])
	return !regexp.MustCompile(`^(CON|PRN|AUX|NUL|COM[0-9]|LPT[0-9])$`).MatchString(base)
}

type command struct {
	Monitor, Width, Quality, DX, DY, X, Y, Delta int
	Kind, Text, Key, Name                        string
}

func features(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	switch p {
	case "/screen", "/displays", "/input", "/media", "/monitor", "/clipboard", "/files", "/upload", "/download", "/history":
	default:
		return false
	}
	if !interactive.Load() {
		http.Error(w, "Enable interactive access at the host", 403)
		return true
	}
	j := func(x any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(x) }
	if p == "/upload" || p == "/download" || p == "/files" {
		d, e := shareDir()
		if e != nil {
			http.Error(w, "Share folder unavailable", 500)
			return true
		}
		if p == "/files" && r.Method == "GET" {
			entries, _ := os.ReadDir(d)
			names := []string{}
			for _, f := range entries {
				if f.Type().IsRegular() && safeFile(f.Name()) {
					names = append(names, f.Name())
				}
			}
			j(names)
			return true
		}
		n := r.Header.Get("X-MR-File")
		if !safeFile(n) {
			http.Error(w, "Invalid filename", 400)
			return true
		}
		f := filepath.Join(d, n)
		if p == "/upload" && r.Method == "POST" {
			out, e := os.OpenFile(f, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if e != nil {
				http.Error(w, "File already exists or unavailable", 409)
				return true
			}
			_, e = io.Copy(out, http.MaxBytesReader(w, r.Body, 64<<20))
			ce := out.Close()
			if e != nil || ce != nil {
				os.Remove(f)
				http.Error(w, "Upload failed or exceeds 64 MB", 400)
				return true
			}
			record("Received file: " + n)
			w.WriteHeader(201)
			return true
		}
		if p == "/download" && r.Method == "GET" {
			fi, e := os.Lstat(f)
			if e != nil || !fi.Mode().IsRegular() || fi.Size() > 64<<20 {
				http.Error(w, "File unavailable", 404)
				return true
			}
			rd, e := os.Open(f)
			if e != nil {
				http.Error(w, "File unavailable", 404)
				return true
			}
			defer rd.Close()
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", fmt.Sprint(fi.Size()))
			io.Copy(w, rd)
			record("Sent file: " + n)
			return true
		}
		http.Error(w, "Method not allowed", 405)
		return true
	}
	if r.Method == "GET" {
		switch p {
		case "/displays":
			j(displays())
		case "/monitor":
			j(stats())
		case "/history":
			j(historyText())
		case "/clipboard":
			s, e := clipText()
			if e != nil {
				http.Error(w, e.Error(), 503)
			} else {
				j(s)
			}
		default:
			http.Error(w, "Method not allowed", 405)
		}
		return true
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return true
	}
	var c command
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&c) != nil {
		http.Error(w, "Invalid request", 400)
		return true
	}
	switch p {
	case "/screen":
		w.Header().Set("Content-Type", "image/jpeg")
		if e := capture(c.Monitor, c.Width, c.Quality, w); e != nil {
			http.Error(w, e.Error(), 503)
		}
		return true
	case "/clipboard":
		if e := setClip(c.Text); e != nil {
			http.Error(w, e.Error(), 503)
			return true
		}
	case "/media":
		keys := map[string]uint16{"play": 0xb3, "next": 0xb0, "previous": 0xb1, "stop": 0xb2, "mute": 0xad, "up": 0xaf, "down": 0xae}
		if v, ok := keys[c.Key]; ok {
			press(v)
		} else {
			http.Error(w, "Invalid media key", 400)
			return true
		}
	case "/input":
		inputMu.Lock()
		defer inputMu.Unlock()
		switch c.Kind {
		case "move":
			if c.DX < -500 || c.DX > 500 || c.DY < -500 || c.DY > 500 {
				http.Error(w, "Invalid motion", 400)
				return true
			}
			call(user, "mouse_event", 1, uintptr(c.DX), uintptr(c.DY), 0, 0)
		case "point":
			ds := displays()
			if c.Monitor < 0 || c.Monitor >= len(ds) || c.X < 0 || c.X > 10000 || c.Y < 0 || c.Y > 10000 {
				http.Error(w, "Invalid point", 400)
				return true
			}
			d := ds[c.Monitor]
			call(user, "SetCursorPos", uintptr(d.Left+(d.Right-d.Left-1)*int32(c.X)/10000), uintptr(d.Top+(d.Bottom-d.Top-1)*int32(c.Y)/10000))
			call(user, "mouse_event", 2, 0, 0, 0, 0)
			call(user, "mouse_event", 4, 0, 0, 0, 0)
		case "left", "right", "double":
			down, up := uintptr(2), uintptr(4)
			if c.Kind == "right" {
				down, up = 8, 16
			}
			n := 1
			if c.Kind == "double" {
				n = 2
			}
			for i := 0; i < n; i++ {
				call(user, "mouse_event", down, 0, 0, 0, 0)
				call(user, "mouse_event", up, 0, 0, 0, 0)
			}
		case "scroll":
			if c.Delta < -1200 || c.Delta > 1200 {
				http.Error(w, "Invalid scroll", 400)
				return true
			}
			call(user, "mouse_event", 0x800, 0, 0, uintptr(c.Delta), 0)
		case "text":
			if len(c.Text) > 4096 {
				http.Error(w, "Text too long", 400)
				return true
			}
			u, e := syscall.UTF16FromString(c.Text)
			if e != nil {
				http.Error(w, "Invalid text", 400)
				return true
			}
			for _, x := range u[:len(u)-1] {
				keyboard(0, x, 4)
				keyboard(0, x, 6)
			}
		case "key":
			keys := map[string]uint16{"enter": 13, "backspace": 8, "tab": 9, "escape": 27, "up": 38, "down": 40, "left": 37, "right": 39, "space": 32, "delete": 46}
			if v, ok := keys[c.Key]; ok {
				press(v)
			} else {
				http.Error(w, "Invalid key", 400)
				return true
			}
		default:
			http.Error(w, "Invalid input", 400)
			return true
		}
	default:
		http.Error(w, "Method not allowed", 405)
		return true
	}
	w.WriteHeader(204)
	return true
}
