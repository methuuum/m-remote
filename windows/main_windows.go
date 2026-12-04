package main

import (
	"context"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	user                                     = syscall.NewLazyDLL("user32.dll")
	kernel                                   = syscall.NewLazyDLL("kernel32.dll")
	gdi                                      = syscall.NewLazyDLL("gdi32.dll")
	createWindow                             = user.NewProc("CreateWindowExW")
	defWindow                                = user.NewProc("DefWindowProcW")
	send                                     = user.NewProc("SendMessageW")
	setText                                  = user.NewProc("SetWindowTextW")
	msgbox                                   = user.NewProc("MessageBoxW")
	font                                     uintptr
	status, codeEdit, adapterBox, mainWindow uintptr
	brush                                    uintptr
	key                                      string
	fingerprint                              string
	hostCert                                 tls.Certificate
	accessButton                             uintptr
	themeIndex                               int
	themeBG                                  uint32 = 0x00201810
	themeFG                                  uint32 = 0x00e8e0d8
	keyMu                                    sync.RWMutex
	enabled                                  atomic.Bool
	server                                   *http.Server
	listener                                 net.Listener
	adapters                                 []adapter
	selected                                 int
)

type adapter struct{ name, ip, mac, broadcast string }
type wndClass struct {
	size, style                uint32
	proc                       uintptr
	clsExtra, wndExtra         int32
	instance, icon, cursor, bg uintptr
	menu, name                 *uint16
	iconSmall                  uintptr
}
type message struct {
	hwnd           uintptr
	msg            uint32
	wparam, lparam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

func w(s string) uintptr { p, _ := syscall.UTF16PtrFromString(s); return uintptr(unsafe.Pointer(p)) }
func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func alert(s string)             { msgbox.Call(mainWindow, w(s), w("M Remote"), 0x40) }
func update(h uintptr, s string) { setText.Call(h, w(s)) }
func control(cls, txt string, style uint32, x, y, width, height int, id uintptr) uintptr {
	h, _, _ := createWindow.Call(0, w(cls), w(txt), uintptr(style|0x50000000), uintptr(x), uintptr(y), uintptr(width), uintptr(height), mainWindow, id, 0, 0)
	send.Call(h, 0x30, font, 1)
	return h
}
func loadKey() error {
	dir, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	dir = filepath.Join(dir, "M Remote")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	p := filepath.Join(dir, "pair.key")
	b, e := os.ReadFile(p)
	if e == nil {
		s := strings.TrimSpace(string(b))
		if bb, err := hex.DecodeString(s); err == nil && len(bb) == 32 {
			key = s
			return nil
		}
		return fmt.Errorf("invalid pairing key; remove %s to reset", p)
	}
	if !os.IsNotExist(e) {
		return e
	}
	k, e := newKey()
	if e != nil {
		return e
	}
	if e = os.WriteFile(p, []byte(k), 0600); e != nil {
		return e
	}
	key = k
	return nil
}
func getAdapters() []adapter {
	var a []adapter
	is, _ := net.Interfaces()
	for _, i := range is {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || len(i.HardwareAddr) != 6 {
			continue
		}
		addresses, _ := i.Addrs()
		for _, x := range addresses {
			n, ok := x.(*net.IPNet)
			if !ok {
				continue
			}
			ip := n.IP.To4()
			if ip == nil || !ip.IsPrivate() || len(n.Mask) != 4 {
				continue
			}
			b := make(net.IP, 4)
			for j := range b {
				b[j] = ip[j] | ^n.Mask[j]
			}
			a = append(a, adapter{i.Name, ip.String(), i.HardwareAddr.String(), b.String()})
		}
	}
	return a
}
func localPeer(addr string) bool {
	host, _, e := net.SplitHostPort(addr)
	if e != nil {
		return false
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsPrivate() {
		return false
	}
	is, _ := net.Interfaces()
	for _, i := range is {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		aa, _ := i.Addrs()
		for _, a := range aa {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.Contains(ip) {
				return true
			}
		}
	}
	return false
}
func pairing() {
	if selected < 0 || selected >= len(adapters) {
		update(codeEdit, "No private IPv4 adapter found")
		return
	}
	a := adapters[selected]
	keyMu.RLock()
	k := key
	keyMu.RUnlock()
	update(codeEdit, strings.Join([]string{"MR2", a.ip, a.mac, a.broadcast, k, fingerprint}, "|"))
}
func rotate() {
	if r, _, _ := msgbox.Call(mainWindow, w("Reset pairing? All previously paired phones will lose host access."), w("M Remote"), 0x24); r != 6 {
		return
	}
	k, e := newKey()
	if e == nil {
		d, _ := os.UserConfigDir()
		e = os.WriteFile(filepath.Join(d, "M Remote", "pair.key"), []byte(k), 0600)
	}
	if e != nil {
		alert(e.Error())
		return
	}
	keyMu.Lock()
	key = k
	keyMu.Unlock()
	interactive.Store(false)
	update(accessButton, "Enable interactive access")
	record("Pairing reset")
	pairing()
}
func startServer() error {
	l, e := net.Listen("tcp4", fmt.Sprintf(":%d", port))
	if e != nil {
		return e
	}
	listener = l
	v := verifier{}
	var lastPower atomic.Int64
	mux := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Cache-Control", "no-store")
		if !localPeer(r.RemoteAddr) {
			http.Error(rw, "Local network only", 403)
			return
		}
		if !enabled.Load() {
			http.Error(rw, "Host paused", 503)
			return
		}
		keyMu.RLock()
		k := key
		keyMu.RUnlock()
		if !v.verify(k, r, time.Now()) {
			http.Error(rw, "Unauthorized", 401)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/status" {
			rw.Header().Set("Content-Type", "application/json")
			name, _ := os.Hostname()
			json.NewEncoder(rw).Encode(map[string]string{"name": name, "version": "0.2.0", "interactive": fmt.Sprint(interactive.Load())})
			return
		}
		if features(rw, r) {
			return
		}
		if r.Method != "POST" {
			http.Error(rw, "Method not allowed", 405)
			return
		}
		switch r.URL.Path {
		case "/shutdown", "/restart", "/sleep", "/lock", "/hibernate":
		default:
			http.NotFound(rw, r)
			return
		}
		now := time.Now().Unix()
		prev := lastPower.Load()
		if now-prev < 5 || !lastPower.CompareAndSwap(prev, now) {
			http.Error(rw, "Try again later", 429)
			return
		}
		path := r.URL.Path
		record("Power request: " + path)
		rw.WriteHeader(202)
		fmt.Fprintln(rw, "Accepted")
		if f, ok := rw.(http.Flusher); ok {
			f.Flush()
		}
		go func() {
			time.Sleep(700 * time.Millisecond)
			if !enabled.Load() {
				return
			}
			switch path {
			case "/shutdown":
				runCommand("shutdown.exe", "/s", "/t", "0")
			case "/restart":
				runCommand("shutdown.exe", "/r", "/t", "0")
			case "/lock":
				call(user, "LockWorkStation")
			case "/hibernate":
				runCommand("shutdown.exe", "/h")
			case "/sleep":
				call(syscall.NewLazyDLL("powrprof.dll"), "SetSuspendState", 0, 0, 0)
			}
		}()
	})
	server = &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 4096}
	server.TLSConfig = &tls.Config{Certificates: []tls.Certificate{hostCert}, MinVersion: tls.VersionTLS12}
	go server.ServeTLS(l, "", "")
	return nil
}
func runCommand(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Run()
}
func autoStart(on bool) {
	var e error
	const reg = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	if on {
		p, x := os.Executable()
		if x != nil {
			alert(x.Error())
			return
		}
		e = runCommand("reg.exe", "add", reg, "/v", "M Remote", "/t", "REG_SZ", "/d", `"`+p+`"`, "/f")
	} else {
		e = runCommand("reg.exe", "delete", reg, "/v", "M Remote", "/f")
	}
	if e != nil {
		alert("Could not update startup (or it was already disabled).")
		return
	}
	if on {
		alert("Start with Windows enabled for this user, after sign-in.")
	} else {
		alert("Start with Windows disabled.")
	}
}

var iconHandle uintptr
var trayOn bool

// NOTIFYICONDATAW v1 layout (64-bit), enough for icon, callback and tooltip.
type trayData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [64]uint16
}

func tray(action uintptr) bool {
	d := trayData{Hwnd: mainWindow, ID: 1, Flags: 7, Callback: 0x8001, Icon: iconHandle}
	d.Size = uint32(unsafe.Sizeof(d))
	copy(d.Tip[:], syscall.StringToUTF16("M Remote - host running; double-click to open"))
	return call(syscall.NewLazyDLL("shell32.dll"), "Shell_NotifyIconW", action, uintptr(unsafe.Pointer(&d))) != 0
}

var themes = [][2]uint32{{0x00201810, 0x00e8e0d8}, {0x00f5f1ed, 0x00201810}, {0x00331a24, 0x00f5e5ff}, {0x002a2112, 0x00ffe5bc}}

func themePath() string { d, _ := os.UserConfigDir(); return filepath.Join(d, "M Remote", "theme.txt") }
func proc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x8001:
		if lp == 0x203 || lp == 0x205 {
			call(user, "ShowWindow", mainWindow, 9)
			call(user, "SetForegroundWindow", mainWindow)
			if trayOn {
				tray(2)
				trayOn = false
			}
		}
		return 0
	case 0x111:
		id := wp & 0xffff
		switch id {
		case 10:
			if wp>>16 == 1 {
				r, _, _ := send.Call(adapterBox, 0x147, 0, 0)
				selected = int(r)
				pairing()
			}
		case 11:
			enabled.Store(!enabled.Load())
			if !enabled.Load() {
				interactive.Store(false)
				update(accessButton, "Enable interactive access")
				record("Host paused; interactive access disabled")
			}
			if enabled.Load() {
				update(status, "ONLINE  |  Local remote control enabled")
			} else {
				update(status, "PAUSED  |  Incoming commands rejected")
			}
		case 12:
			rotate()
		case 13:
			autoStart(true)
		case 14:
			autoStart(false)
		case 15:
			send.Call(codeEdit, 0xB1, 0, ^uintptr(0))
			send.Call(codeEdit, 0x301, 0, 0)
			alert("Pairing code copied. Share only with your own trusted phone.")
		case 17:
			if interactive.Load() {
				interactive.Store(false)
				update(accessButton, "Enable interactive access")
				record("Interactive access disabled")
			} else if r, _, _ := msgbox.Call(mainWindow, w("Allow paired phones to view your screen, control input, read clipboard and transfer files until disabled or host exits?"), w("M Remote - consent"), 0x24); r == 6 {
				interactive.Store(true)
				update(accessButton, "Disable interactive access")
				record("Interactive access enabled locally")
			}
		case 18:
			alert(historyText())
		case 19:
			if d, e := shareDir(); e == nil {
				exec.Command("explorer.exe", d).Start()
			}
		case 21:
			if iconHandle != 0 && tray(0) {
				trayOn = true
				call(user, "ShowWindow", mainWindow, 0)
			} else {
				alert("System tray unavailable")
			}
		case 20:
			if wp>>16 != 1 {
				break
			}
			idx, _, _ := send.Call(lp, 0x147, 0, 0)
			if idx >= uintptr(len(themes)) {
				break
			}
			themeIndex = int(idx)
			os.WriteFile(themePath(), []byte(strconv.Itoa(themeIndex)), 0600)
			themeBG, themeFG = themes[themeIndex][0], themes[themeIndex][1]
			old := brush
			brush = call(gdi, "CreateSolidBrush", uintptr(themeBG))
			call(user, "SetClassLongPtrW", mainWindow, uintptr(^uint32(9)), brush)
			call(gdi, "DeleteObject", old)
			call(user, "RedrawWindow", mainWindow, 0, 0, 0x185)
		case 16:
			alert("Enable Wake-on-LAN / PCIe wake in BIOS and the Ethernet adapter. Disable Fast Startup if needed. Keep AC power connected. Shutdown wake is hardware-dependent.")
		}
		return 0
	case 0x138, 0x133:
		call(gdi, "SetTextColor", wp, uintptr(themeFG))
		call(gdi, "SetBkColor", wp, uintptr(themeBG))
		return brush
	case 2:
		if trayOn {
			tray(2)
		}
		enabled.Store(false)
		if server != nil {
			server.Close()
		}
		call(user, "PostQuitMessage", 0)
		return 0
	}
	r, _, _ := defWindow.Call(h, uintptr(m), wp, lp)
	return r
}
func main() {
	runtime.LockOSThread()
	if e := loadKey(); e != nil {
		alert(e.Error())
		return
	}
	dir, _ := os.UserConfigDir()
	var e error
	hostCert, fingerprint, e = certificate(filepath.Join(dir, "M Remote"))
	if e != nil {
		alert("TLS setup failed: " + e.Error())
		return
	}
	call(user, "SetProcessDPIAware")
	adapters = getAdapters()
	selected = 0
	enabled.Store(true)
	if e := startServer(); e != nil {
		alert("Cannot start host: " + e.Error())
		return
	}
	defer server.Shutdown(context.Background())
	inst := call(kernel, "GetModuleHandleW", 0)
	if b, e := os.ReadFile(themePath()); e == nil {
		if i, e := strconv.Atoi(string(b)); e == nil && i >= 0 && i < len(themes) {
			themeIndex = i
			themeBG, themeFG = themes[i][0], themes[i][1]
		}
	}
	iconHandle = call(user, "LoadIconW", inst, 1)
	if iconHandle == 0 {
		iconHandle = call(user, "LoadIconW", 0, 32512)
	}
	brush = call(gdi, "CreateSolidBrush", uintptr(themeBG))
	font = call(gdi, "CreateFontW", ^uintptr(17), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, w("Segoe UI"))
	cls, _ := syscall.UTF16PtrFromString("MRemoteNativeWindow")
	wc := wndClass{size: uint32(unsafe.Sizeof(wndClass{})), proc: syscall.NewCallback(proc), instance: inst, icon: iconHandle, iconSmall: iconHandle, cursor: call(user, "LoadCursorW", 0, 32512), bg: brush, name: cls}
	call(user, "RegisterClassExW", uintptr(unsafe.Pointer(&wc)))
	mainWindow, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(cls)), w("M Remote | Windows Host v0.2.0"), 0x00ca0000, 100, 100, 620, 515, 0, 0, inst, 0)
	if mainWindow == 0 {
		return
	}
	mark := control("STATIC", "", 3, 22, 12, 32, 32, 0)
	send.Call(mark, 0x170, iconHandle, 0)
	control("STATIC", "M REMOTE  /  WINDOWS HOST", 0, 65, 18, 490, 25, 0)
	status = control("STATIC", "ONLINE  |  Local remote control enabled", 0, 22, 51, 550, 24, 0)
	control("STATIC", "Network adapter (select the PC's Ethernet adapter for wake)", 0, 22, 87, 550, 24, 0)
	adapterBox = control("COMBOBOX", "", 0x200003|0x10000, 22, 114, 540, 180, 10)
	for _, a := range adapters {
		send.Call(adapterBox, 0x143, 0, w(a.name+"  |  "+a.ip))
	}
	send.Call(adapterBox, 0x14e, 0, 0)
	control("STATIC", "Private pairing code - keep it secret", 0, 22, 157, 550, 24, 0)
	codeEdit = control("EDIT", "", 0x00800880|0x10000, 22, 185, 540, 29, 0)
	pairing()
	control("BUTTON", "Copy pairing code", 0, 22, 226, 174, 34, 15)
	control("BUTTON", "Reset pairing", 0, 205, 226, 160, 34, 12)
	control("BUTTON", "Pause / resume", 0, 374, 226, 188, 34, 11)
	control("BUTTON", "Enable startup", 0, 22, 275, 174, 34, 13)
	control("BUTTON", "Disable startup", 0, 205, 275, 160, 34, 14)
	control("BUTTON", "Wake setup", 0, 374, 275, 188, 34, 16)
	control("STATIC", "LAN only  •  Pinned TLS  •  Port 43821", 0, 22, 405, 540, 24, 0)
	control("STATIC", "Window or tray must stay active. Closing stops the host.", 0, 22, 430, 550, 24, 0)
	accessButton = control("BUTTON", "Enable interactive access", 0, 22, 324, 270, 34, 17)
	control("BUTTON", "History", 0, 300, 324, 120, 34, 18)
	themeBox := control("COMBOBOX", "", 0x200003|0x10000, 430, 324, 132, 170, 20)
	for _, name := range []string{"Midnight", "Light", "Miami", "Glass blue"} {
		send.Call(themeBox, 0x143, 0, w(name))
	}
	send.Call(themeBox, 0x14e, uintptr(themeIndex), 0)
	control("BUTTON", "Open transfer folder", 0, 22, 365, 270, 34, 19)
	control("BUTTON", "Minimize to tray", 0, 300, 365, 262, 34, 21)
	record("Host started; interactive access off")
	call(user, "ShowWindow", mainWindow, 5)
	call(user, "UpdateWindow", mainWindow)
	var msg message
	for {
		r := call(user, "GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		call(user, "TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call(user, "DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
}
