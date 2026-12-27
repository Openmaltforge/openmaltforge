package fenetre

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClass  = user32.NewProc("RegisterClassExW")
	pCreateWindow   = user32.NewProc("CreateWindowExW")
	pDefWindowProc  = user32.NewProc("DefWindowProcW")
	pShowWindow     = user32.NewProc("ShowWindow")
	pDestroyWindow  = user32.NewProc("DestroyWindow")
	pGetMessage     = user32.NewProc("GetMessageW")
	pTranslate      = user32.NewProc("TranslateMessage")
	pDispatch       = user32.NewProc("DispatchMessageW")
	pPostMessage    = user32.NewProc("PostMessageW")
	pPostQuit       = user32.NewProc("PostQuitMessage")
	pReleaseCapture = user32.NewProc("ReleaseCapture")
	pIsZoomed       = user32.NewProc("IsZoomed")
	pSetWindowPos   = user32.NewProc("SetWindowPos")
	pSetTimer       = user32.NewProc("SetTimer")
	pLoadIcon       = user32.NewProc("LoadIconW")
	pLoadCursor     = user32.NewProc("LoadCursorW")
	pMonitorFrom    = user32.NewProc("MonitorFromWindow")
	pMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	pDpiContext     = user32.NewProc("SetProcessDpiAwarenessContext")
	pDpiWindow      = user32.NewProc("GetDpiForWindow")
	pDwmExtend      = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	pModuleHandle   = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy    = 0x0002
	wmMove       = 0x0003
	wmSize       = 0x0005
	wmSetFocus   = 0x0007
	wmClose      = 0x0010
	wmEraseBkgnd = 0x0014
	wmGetMinMax  = 0x0024
	wmNcCalcSize = 0x0083
	wmNcLDown    = 0x00A1
	wmTimer      = 0x0113
	wmDpiChanged = 0x02E0
	styleFenetre = 0x00CF0000 // WS_OVERLAPPEDWINDOW : ombre, ancrage aux bords et animations gardés
	styleClip    = 0x02000000 // WS_CLIPCHILDREN
	icoApp       = 1          // groupe d'icônes de l'exécutable (dev/icon/mkicons.py)
)

type rect struct{ G, H, D, B int32 }

type moniteur struct {
	Taille        uint32
	Ecran, Bureau rect
	Options       uint32
}

type wndclass struct {
	Size, Style           uint32
	Proc                  uintptr
	ClsExtra, WndExtra    int32
	Inst, Icon, Cur, Fond uintptr
	Menu, Nom             *uint16
	IconSm                uintptr
}

// pt : adresse reçue de Windows → pointeur.
func pt[T any](p uintptr) *T { return *(**T)(unsafe.Pointer(&p)) }

// webView2 : version du moteur installé ("" si absent).
func webView2() string {
	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil {
		return ""
	}
	return v
}

func disponible() bool { return os.Getenv(varNavigateur) != "navigateur" && webView2() != "" }

// ecranDe : écran qui contient la fenêtre (zone de travail = sans la barre des tâches).
func ecranDe(h uintptr) moniteur {
	m := moniteur{}
	m.Taille = uint32(unsafe.Sizeof(m))
	mon, _, _ := pMonitorFrom.Call(h, 2)
	pMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&m)))
	return m
}

func agrandie(h uintptr) bool { r, _, _ := pIsZoomed.Call(h); return r != 0 }

func ouvrir(o Options, pret func()) error {
	runtime.LockOSThread()
	if pDpiContext.Find() == nil {
		pDpiContext.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	}
	var (
		hwnd      uintptr
		wv        = edge.NewChromium()
		incorpore bool // moteur prêt
		affichee  bool
		sousGarde bool // appel dont une erreur est sans gravité
		demande   time.Time
	)
	/* la bibliothèque arrête le programme après cet appel : erreur sans gravité = interrompue par panic / recover ;
	   moteur qui n'a jamais démarré = réouverture dans le navigateur */
	wv.SetErrorCallback(func(err error) {
		if sousGarde {
			panic(err)
		}
		if !affichee {
			relance()
		}
	})
	essaie := func(f func()) {
		if !incorpore {
			return
		}
		av := sousGarde
		sousGarde = true
		defer func() { sousGarde = av; _ = recover() }()
		f()
	}
	js := func(s string) { essaie(func() { wv.Eval(s) }) }
	taille := func() { essaie(wv.Resize) }
	fermer := func() {
		if !affichee || (!demande.IsZero() && time.Since(demande) > 3*time.Second) {
			pDestroyWindow.Call(hwnd)
			return
		}
		demande = time.Now()
		js("__omfFermer()")
	}

	proc := syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		switch msg {
		case wmNcCalcSize:
			if wp != 0 { // pas de cadre : la page occupe toute la fenêtre (agrandie : zone de travail de l'écran)
				if agrandie(h) {
					*pt[rect](lp) = ecranDe(h).Bureau
				}
				return 0
			}
		case wmSize:
			if wp != 1 { // pas réduite
				taille()
				if wp == 2 {
					js("window.__omfMax&&__omfMax(true)")
				} else {
					js("window.__omfMax&&__omfMax(false)")
				}
			}
			return 0
		case wmMove:
			essaie(func() { _ = wv.NotifyParentWindowPositionChanged() })
		case wmSetFocus:
			essaie(wv.Focus)
			return 0
		case wmDpiChanged:
			r := pt[rect](lp)
			pSetWindowPos.Call(h, 0, uintptr(r.G), uintptr(r.H), uintptr(r.D-r.G), uintptr(r.B-r.H), 0x14)
			return 0
		case wmGetMinMax:
			mm := pt[[10]int32](lp) // taille minimale
			mm[6], mm[7] = 380, 300
			return 0
		case wmEraseBkgnd:
			return 1
		case wmTimer:
			if !affichee {
				relance()
			}
			return 0
		case wmClose:
			fermer()
			return 0
		case wmDestroy:
			wv.ShuttingDown()
			pPostQuit.Call(0)
			return 0
		}
		r, _, _ := pDefWindowProc.Call(h, msg, wp, lp)
		return r
	})

	inst, _, _ := pModuleHandle.Call(0)
	nom, _ := windows.UTF16PtrFromString("OpenMaltForge")
	titre, _ := windows.UTF16PtrFromString(o.Titre)
	ico, _, _ := pLoadIcon.Call(inst, icoApp)
	cur, _, _ := pLoadCursor.Call(0, 32512)
	c := wndclass{Proc: proc, Inst: inst, Icon: ico, IconSm: ico, Cur: cur, Nom: nom}
	c.Size = uint32(unsafe.Sizeof(c))
	if r, _, _ := pRegisterClass.Call(uintptr(unsafe.Pointer(&c))); r == 0 {
		return ErrAbsent
	}
	const defaut = 0x80000000 // CW_USEDEFAULT
	hwnd, _, _ = pCreateWindow.Call(0, uintptr(unsafe.Pointer(nom)), uintptr(unsafe.Pointer(titre)),
		styleFenetre|styleClip, defaut, defaut, largeur, hauteur, 0, 0, inst, 0)
	if hwnd == 0 {
		return ErrAbsent
	}
	/* 1440 × 900 à l'échelle de l'écran, sans dépasser la zone de travail, au centre */
	ech := 96.0
	if pDpiWindow.Find() == nil {
		if d, _, _ := pDpiWindow.Call(hwnd); d != 0 {
			ech = float64(d)
		}
	}
	b := ecranDe(hwnd).Bureau
	l, h := min(int32(largeur*ech/96), b.D-b.G), min(int32(hauteur*ech/96), b.B-b.H)
	pSetWindowPos.Call(hwnd, 0, uintptr(b.G+(b.D-b.G-l)/2), uintptr(b.H+(b.B-b.H-h)/2), uintptr(l), uintptr(h), 0x24) // cadre recalculé
	if pDwmExtend.Find() == nil {
		pDwmExtend.Call(hwnd, uintptr(unsafe.Pointer(&[4]int32{0, 0, 0, 1}))) // ombre de la fenêtre
	}

	wv.DataPath = filepath.Join(o.Dir, ".webview2")
	wv.AdditionalBrowserArgs = []string{"--autoplay-policy=no-user-gesture-required"}
	wv.AdditionalBrowserArgs = append(wv.AdditionalBrowserArgs, essaiArgs...)
	wv.MessageCallback = func(m string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		quoi, val, _ := strings.Cut(m, ":")
		switch quoi {
		case "pret":
			if !affichee {
				affichee = true
				pret()
				essai(wv)
			}
			demande = time.Time{}
			if agrandie(hwnd) {
				js("__omfMax(true)")
			}
		case "min":
			pShowWindow.Call(hwnd, 6)
		case "max":
			if agrandie(hwnd) {
				pShowWindow.Call(hwnd, 9)
			} else {
				pShowWindow.Call(hwnd, 3)
			}
		case "ferme":
			pDestroyWindow.Call(hwnd)
		case "bouge":
			pReleaseCapture.Call()
			pPostMessage.Call(hwnd, wmNcLDown, 2, 0) // HTCAPTION
		case "bord":
			if e, ok := map[string]uintptr{"W": 10, "E": 11, "N": 12, "NW": 13, "NE": 14, "S": 15, "SW": 16, "SE": 17}[val]; ok {
				pReleaseCapture.Call()
				pPostMessage.Call(hwnd, wmNcLDown, e, 0)
			}
		case "lien":
			lien(val)
		case "essai":
			essaiDit(val)
		}
	}
	wv.ProcessFailedCallback = func(*edge.ICoreWebView2, *edge.ICoreWebView2ProcessFailedEventArgs) {
		if !affichee { // moteur tombé avant d'afficher la page
			relance()
		}
	}
	pSetTimer.Call(hwnd, 1, uintptr(attente/time.Millisecond), 0)
	pShowWindow.Call(hwnd, 1)
	wv.Embed(hwnd)
	incorpore = true
	essaie(func() { // échelle de l'écran suivie par le moteur (la bibliothèque la désactive)
		if c3 := wv.GetController().GetICoreWebView2Controller3(); c3 != nil {
			_ = c3.PutShouldDetectMonitorScaleChanges(true)
		}
	})
	essaie(func() { wv.SetBackgroundColour(0x0e, 0x12, 0x18, 255) })
	wv.Init(script("windows"))
	taille()
	wv.Navigate(o.URL)
	essaie(wv.Focus)

	var msg [8]uint64
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return nil
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// essai, essaiDit : banc d'essai (essai_windows.go, option de compilation « essai »).
var (
	essai     = func(*edge.Chromium) {}
	essaiDit  = func(string) {}
	essaiArgs []string
)

// Le PDF passe par Edge sans fenêtre (toujours présent avec Windows), comme avant.
func pdf(context.Context, string) ([]byte, int, error) { return nil, 0, ErrAbsent }
