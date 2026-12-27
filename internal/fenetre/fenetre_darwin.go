package fenetre

import (
	"context"
	"errors"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

/* Fenêtre macOS : NSWindow + WKWebView, appelés par le moteur Objective-C sans CGO. La barre de titre est transparente et
   posée sur l'en-tête de l'application : seuls restent les trois boutons du Mac, à gauche. */

func init() { runtime.LockOSThread() } // AppKit n'accepte que le premier fil du programme

type (
	id     = objc.ID
	point  struct{ X, Y float64 }
	taille struct{ L, H float64 }
	cadre  struct {
		O point
		T taille
	}
)

const (
	a4L, a4H = 595.28, 841.89 // points
	cocoa    = "/System/Library/Frameworks/Cocoa.framework/Cocoa"
	webkit   = "/System/Library/Frameworks/WebKit.framework/WebKit"
)

var (
	delegue   id // instance d'OMFDelegue : tous les rappels
	mainWin   id
	mainView  id
	bibCocoa  uintptr
	recepteur = map[id]func(string){} // vue → messages de la page
	chargee   = map[id]func(){}       // vue → page chargée
	imprimee  = map[id]func(bool){}   // impression → terminée
	fileMu    sync.Mutex
	file      []func()
)

func sel(s string) objc.SEL { return objc.RegisterName(s) }
func cls(s string) id       { return id(objc.GetClass(s)) }
func envoie(o id, s string, a ...any) id {
	return o.Send(sel(s), a...)
}
func ns(s string) id    { return envoie(cls("NSString"), "stringWithUTF8String:", s) }
func nsURL(s string) id { return envoie(cls("NSURL"), "URLWithString:", ns(s)) }
func texte(o id) string {
	if o == 0 {
		return ""
	}
	return objc.Send[string](o, sel("UTF8String"))
}
func js(v id, s string) { envoie(v, "evaluateJavaScript:completionHandler:", ns(s), uintptr(0)) }

// rappelle exécute un bloc Objective-C reçu en paramètre (adresse de la fonction : 3e mot du bloc).
func rappelle(b objc.Block, a uintptr) {
	p := *(*unsafe.Pointer)(unsafe.Pointer(&b))
	purego.SyscallN(*(*uintptr)(unsafe.Add(p, 16)), uintptr(b), a)
}

// surFil exécute f sur le fil de l'interface.
func surFil(f func()) {
	fileMu.Lock()
	file = append(file, f)
	fileMu.Unlock()
	envoie(delegue, "performSelectorOnMainThread:withObject:waitUntilDone:", sel("omfFile:"), uintptr(0), false)
}

func disponible() (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	if os.Getenv(varNavigateur) == "navigateur" {
		return false
	}
	var err error
	if bibCocoa, err = purego.Dlopen(cocoa, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return false
	}
	if _, err = purego.Dlopen(webkit, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return false
	}
	return cls("WKWebView") != 0 && cls("NSWindow") != 0
}

// vue crée une page web ; js0 est ajouté au début (0) ou à la fin (1) de son chargement.
func vue(js0 string, quand int, f cadre, recu func(string)) id {
	conf := envoie(envoie(cls("WKWebViewConfiguration"), "alloc"), "init")
	envoie(conf, "setMediaTypesRequiringUserActionForPlayback:", uint(0)) // sons du déroulé du brassin
	ucm := envoie(conf, "userContentController")
	envoie(ucm, "addScriptMessageHandler:name:", delegue, ns("fenetre"))
	if js0 != "" {
		s := envoie(envoie(cls("WKUserScript"), "alloc"), "initWithSource:injectionTime:forMainFrameOnly:",
			ns(js0), quand, quand == 1)
		envoie(ucm, "addUserScript:", s)
	}
	v := envoie(envoie(cls("WKWebView"), "alloc"), "initWithFrame:configuration:", f, conf)
	envoie(v, "setNavigationDelegate:", delegue)
	envoie(v, "setUIDelegate:", delegue)
	recepteur[v] = recu
	return v
}

func libere(v id) {
	delete(recepteur, v)
	delete(chargee, v)
	envoie(envoie(envoie(v, "configuration"), "userContentController"), "removeScriptMessageHandlerForName:", ns("fenetre"))
	envoie(v, "setNavigationDelegate:", uintptr(0))
	envoie(v, "setUIDelegate:", uintptr(0))
	envoie(v, "autorelease")
}

func charge(v id, u string) {
	envoie(v, "loadRequest:", envoie(cls("NSURLRequest"), "requestWithURL:", nsURL(u)))
}

func ouvrir(o Options, pret func()) error {
	affichee, fini := false, false
	defer func() {
		if e := recover(); e != nil {
			if !affichee {
				relance()
			}
			panic(e)
		}
	}()
	var demande time.Time
	fermer := func() { // la page enregistre (ou demande) avant de se fermer ; page bloquée : deuxième demande
		if !affichee || (!demande.IsZero() && time.Since(demande) > 3*time.Second) {
			fini = true
			return
		}
		demande = time.Now()
		js(mainView, "__omfFermer()")
	}

	c, err := objc.RegisterClass("OMFDelegue", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: func(_ id, _ objc.SEL, _, m id) {
			if f := recepteur[envoie(m, "webView")]; f != nil {
				f(texte(envoie(m, "body")))
			}
		}},
		{Cmd: sel("omfFile:"), Fn: func(_ id, _ objc.SEL, _ id) {
			fileMu.Lock()
			l := file
			file = nil
			fileMu.Unlock()
			for _, f := range l {
				f()
			}
		}},
		{Cmd: sel("omfImprime:ok:contexte:"), Fn: func(_ id, _ objc.SEL, op id, ok bool, _ uintptr) {
			if f := imprimee[op]; f != nil {
				delete(imprimee, op)
				f(ok)
			}
		}},
		{Cmd: sel("windowShouldClose:"), Fn: func(_ id, _ objc.SEL, _ id) bool { fermer(); return false }},
		{Cmd: sel("applicationShouldTerminate:"), Fn: func(_ id, _ objc.SEL, _ id) uint { fermer(); return 0 }},
		{Cmd: sel("windowDidEnterFullScreen:"), Fn: func(_ id, _ objc.SEL, _ id) { js(mainView, "__omfPlein(true)") }},
		{Cmd: sel("windowDidExitFullScreen:"), Fn: func(_ id, _ objc.SEL, _ id) { js(mainView, "__omfPlein(false)") }},
		{Cmd: sel("webView:didFinishNavigation:"), Fn: func(_ id, _ objc.SEL, v, _ id) {
			if f := chargee[v]; f != nil {
				delete(chargee, v)
				f()
			}
		}},
		{Cmd: sel("webViewWebContentProcessDidTerminate:"), Fn: func(_ id, _ objc.SEL, v id) {
			if v != mainView {
				return
			}
			if !affichee {
				relance()
			}
			envoie(v, "reload")
		}},
		{Cmd: sel("webView:decidePolicyForNavigationAction:decisionHandler:"), Fn: func(_ id, _ objc.SEL, v, a id, b objc.Block) {
			u := texte(envoie(envoie(envoie(a, "request"), "URL"), "absoluteString"))
			if v != mainView || strings.HasPrefix(u, o.URL) || strings.HasPrefix(u, "blob:") ||
				strings.HasPrefix(u, "data:") || strings.HasPrefix(u, "about:") {
				rappelle(b, 1)
				return
			}
			rappelle(b, 0)
			lien(u)
		}},
		{Cmd: sel("webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:"), Fn: func(_ id, _ objc.SEL, _, p, _ id, b objc.Block) {
			d := envoie(cls("NSOpenPanel"), "openPanel")
			envoie(d, "setAllowsMultipleSelection:", objc.Send[bool](p, sel("allowsMultipleSelection")))
			if objc.Send[int](d, sel("runModal")) == 1 {
				rappelle(b, uintptr(envoie(d, "URLs")))
			} else {
				rappelle(b, 0)
			}
		}},
	})
	if err != nil {
		return ErrAbsent
	}
	delegue = envoie(envoie(id(c), "alloc"), "init")

	pool := envoie(envoie(cls("NSAutoreleasePool"), "alloc"), "init")
	app := envoie(cls("NSApplication"), "sharedApplication")
	envoie(app, "setActivationPolicy:", 0) // icône dans le Dock et barre de menus
	envoie(app, "setDelegate:", delegue)
	envoie(app, "setMainMenu:", menus(app))

	/* boutons du Mac + page sur toute la hauteur ; taille limitée à l'écran */
	l, h := float64(largeur), float64(hauteur)
	if e := envoie(cls("NSScreen"), "mainScreen"); e != 0 {
		r := objc.Send[cadre](e, sel("visibleFrame"))
		l, h = min(l, r.T.L), min(h, r.T.H)
	}
	f := cadre{T: taille{l, h}}
	w := envoie(envoie(cls("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		f, uint(1|2|4|8|1<<15), uint(2), false)
	mainWin = w
	envoie(w, "setReleasedWhenClosed:", false)
	envoie(w, "setTitle:", ns(o.Titre))
	envoie(w, "setTitleVisibility:", 1)
	envoie(w, "setTitlebarAppearsTransparent:", true)
	envoie(w, "setMinSize:", taille{380, 300})
	envoie(w, "setBackgroundColor:", envoie(cls("NSColor"), "colorWithSRGBRed:green:blue:alpha:",
		0x0e/255., 0x12/255., 0x18/255., 1.))
	envoie(w, "setDelegate:", delegue)

	var prise point // souris − coin de la fenêtre au début d'un déplacement
	souris := func() point { return objc.Send[point](cls("NSEvent"), sel("mouseLocation")) }
	plein := func() bool { return objc.Send[uint](w, sel("styleMask"))&(1<<14) != 0 }
	mainView = vue(script("darwin"), 0, f, func(m string) {
		quoi, val, _ := strings.Cut(m, ":")
		switch quoi {
		case "pret":
			if !affichee {
				affichee = true
				pret()
			}
			demande = time.Time{}
			if plein() {
				js(mainView, "__omfPlein(true)")
			}
		case "max":
			if !plein() {
				envoie(w, "zoom:", uintptr(0))
			}
		case "ferme":
			fini = true
		case "bouge":
			r, s := objc.Send[cadre](w, sel("frame")), souris()
			prise = point{s.X - r.O.X, s.Y - r.O.Y}
		case "suit":
			if !plein() {
				s := souris()
				envoie(w, "setFrameOrigin:", point{s.X - prise.X, s.Y - prise.Y})
			}
		case "lien":
			lien(val)
		case "zoom":
			envoie(mainView, "setPageZoom:", zoom(objc.Send[float64](mainView, sel("pageZoom")), val))
		case "imprime":
			imprime(mainView, 0, "", nil)
		case "courses":
			v := vue("", 0, cadre{T: taille{794, 1123}}, func(string) {})
			chargee[v] = func() { imprime(v, 14*72/25.4, "", func(bool) { libere(v) }) }
			/* largeur imposée : le Mac réduit la page à la feuille, à l'échelle exacte */
			val = strings.Replace(val, "</head>", "<style>html{min-width:688px}</style></head>", 1)
			envoie(v, "loadHTMLString:baseURL:", ns(val), nsURL(o.URL))
		}
	})
	envoie(mainView, "setAutoresizingMask:", uint(2|16))
	envoie(w, "setContentView:", mainView)
	envoie(w, "center")
	charge(mainView, o.URL)
	envoie(app, "finishLaunching")
	envoie(w, "makeKeyAndOrderFront:", uintptr(0))
	envoie(app, "activateIgnoringOtherApps:", true)
	envoie(pool, "drain")

	t0 := time.Now()
	mode := envoie(ns("kCFRunLoopDefaultMode"), "retain")
	for !fini {
		p := envoie(envoie(cls("NSAutoreleasePool"), "alloc"), "init")
		e := envoie(app, "nextEventMatchingMask:untilDate:inMode:dequeue:", ^uint(0),
			envoie(cls("NSDate"), "dateWithTimeIntervalSinceNow:", 0.25), mode, true)
		if e != 0 {
			envoie(app, "sendEvent:", e)
			envoie(app, "updateWindows")
		}
		envoie(p, "drain")
		if !affichee && time.Since(t0) > attente {
			relance()
		}
	}
	envoie(w, "orderOut:", uintptr(0))
	return nil
}

// menus : barre de menus du Mac ; sans elle, Cmd C / V / X / A / Z / Q ne font rien.
func menus(app id) id {
	noms := map[string][]string{
		"fr": {"Masquer OpenMaltForge", "Quitter OpenMaltForge", "Édition", "Annuler", "Rétablir", "Couper", "Copier", "Coller", "Tout sélectionner", "Fenêtre", "Réduire"},
		"en": {"Hide OpenMaltForge", "Quit OpenMaltForge", "Edit", "Undo", "Redo", "Cut", "Copy", "Paste", "Select All", "Window", "Minimize"},
		"es": {"Ocultar OpenMaltForge", "Salir de OpenMaltForge", "Edición", "Deshacer", "Rehacer", "Cortar", "Copiar", "Pegar", "Seleccionar todo", "Ventana", "Minimizar"},
		"it": {"Nascondi OpenMaltForge", "Esci da OpenMaltForge", "Modifica", "Annulla", "Ripristina", "Taglia", "Copia", "Incolla", "Seleziona tutto", "Finestra", "Riduci"},
		"pt": {"Ocultar OpenMaltForge", "Sair do OpenMaltForge", "Editar", "Desfazer", "Refazer", "Cortar", "Copiar", "Colar", "Selecionar tudo", "Janela", "Minimizar"},
	}
	n := noms["en"]
	if l := envoie(envoie(cls("NSLocale"), "preferredLanguages"), "firstObject"); l != 0 {
		if s := texte(l); len(s) >= 2 && noms[s[:2]] != nil {
			n = noms[s[:2]]
		}
	}
	barre := envoie(envoie(cls("NSMenu"), "alloc"), "init")
	menu := func(titre string, lignes ...[3]string) {
		it := envoie(envoie(cls("NSMenuItem"), "alloc"), "init")
		m := envoie(envoie(cls("NSMenu"), "alloc"), "initWithTitle:", ns(titre))
		for _, l := range lignes {
			envoie(m, "addItemWithTitle:action:keyEquivalent:", ns(l[0]), sel(l[1]), ns(l[2]))
		}
		envoie(it, "setSubmenu:", m)
		envoie(barre, "addItem:", it)
	}
	menu("OpenMaltForge", [3]string{n[0], "hide:", "h"}, [3]string{n[1], "terminate:", "q"})
	menu(n[2], [3]string{n[3], "undo:", "z"}, [3]string{n[4], "redo:", "Z"}, [3]string{n[5], "cut:", "x"},
		[3]string{n[6], "copy:", "c"}, [3]string{n[7], "paste:", "v"}, [3]string{n[8], "selectAll:", "a"})
	menu(n[9], [3]string{n[10], "performMiniaturize:", "m"})
	return barre
}

// constante lit une constante NSString d'AppKit.
func constante(n string) id {
	p, err := purego.Dlsym(bibCocoa, n)
	if err != nil || p == 0 {
		return 0
	}
	return **(**id)(unsafe.Pointer(&p))
}

// imprime la page d'une vue sur A4 (marge en points) : fenêtre d'impression du Mac, ou fichier PDF si « fichier ».
func imprime(v id, marge float64, fichier string, fin func(bool)) bool {
	info := envoie(envoie(cls("NSPrintInfo"), "sharedPrintInfo"), "copy")
	envoie(info, "setPaperSize:", taille{a4L, a4H})
	for _, m := range []string{"setTopMargin:", "setBottomMargin:", "setLeftMargin:", "setRightMargin:"} {
		envoie(info, m, marge)
	}
	envoie(info, "setHorizontallyCentered:", false)
	envoie(info, "setVerticallyCentered:", false)
	if fichier != "" {
		tache, cle := constante("NSPrintSaveJob"), constante("NSPrintJobSavingURL")
		if tache == 0 || cle == 0 {
			return false
		}
		envoie(info, "setJobDisposition:", tache)
		envoie(envoie(info, "dictionary"), "setObject:forKey:",
			envoie(cls("NSURL"), "fileURLWithPath:", ns(fichier)), cle)
	}
	op := envoie(v, "printOperationWithPrintInfo:", info)
	if op == 0 {
		return false
	}
	envoie(envoie(op, "view"), "setFrame:", cadre{T: taille{a4L, a4H}}) // sinon pages vides
	if fichier != "" {
		envoie(op, "setShowsPrintPanel:", false)
		envoie(op, "setShowsProgressPanel:", false)
	}
	if fin != nil {
		imprimee[op] = fin
	}
	envoie(op, "runOperationModalForWindow:delegate:didRunSelector:contextInfo:", mainWin, delegue,
		sel("omfImprime:ok:contexte:"), uintptr(0))
	return true
}

func pdf(ctx context.Context, u string) ([]byte, int, error) {
	f, err := os.CreateTemp("", "openmaltforge-*.pdf")
	if err != nil {
		return nil, 0, err
	}
	nom := f.Name()
	f.Close()
	defer os.Remove(nom)
	if _, err = url.Parse(u); err != nil {
		return nil, 0, err
	}
	type res struct {
		n   int
		err error
	}
	c := make(chan res, 4)
	echec := errors.New("impression en PDF impossible")
	surFil(func() {
		var v id
		v = vue(scriptPDF, 1, cadre{T: taille{794, 1123}}, func(m string) {
			n, _ := strconv.Atoi(strings.TrimPrefix(m, "pdf:"))
			if n < 0 || !imprime(v, 0, nom, func(ok bool) {
				libere(v)
				if ok {
					c <- res{n, nil}
				} else {
					c <- res{0, echec}
				}
			}) {
				libere(v)
				c <- res{0, echec}
			}
		})
		charge(v, u)
	})
	select {
	case r := <-c:
		if r.err != nil {
			return nil, 0, r.err
		}
		b, err := os.ReadFile(nom)
		if err == nil && len(b) == 0 {
			err = echec
		}
		return b, r.n, err
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	}
}
