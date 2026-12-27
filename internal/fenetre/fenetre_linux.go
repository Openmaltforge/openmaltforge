package fenetre

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"openmaltforge/internal/desktop"
)

/* bibliothèques du système : WebKitGTK 4.1 (GTK 3), sinon 4.0 (distributions plus anciennes, mêmes fonctions) */

type ptr = uintptr

var (
	gtkInitCheck       func(ptr, ptr) bool
	gtkMain            func()
	gtkMainQuit        func()
	gtkWindowNew       func(int32) ptr
	gtkSetTitle        func(ptr, string)
	gtkSetDecorated    func(ptr, bool)
	gtkSetSize         func(ptr, int32, int32)
	gtkSetPosition     func(ptr, int32)
	gtkSetIconName     func(ptr, string)
	gtkSetIcon         func(ptr, ptr)
	gtkAdd             func(ptr, ptr)
	gtkShowAll         func(ptr)
	gtkHide            func(ptr)
	gtkDestroy         func(ptr)
	gtkIconify         func(ptr)
	gtkMaximize        func(ptr)
	gtkUnmaximize      func(ptr)
	gtkIsMaximized     func(ptr) bool
	gtkMoveDrag        func(ptr, int32, int32, int32, uint32)
	gtkResizeDrag      func(ptr, int32, int32, int32, int32, uint32)
	gtkSizeAllocate    func(ptr, ptr)
	gtkPageSetupNew    func() ptr
	gtkPaperSizeNew    func(string) ptr
	gtkSetPaper        func(ptr, ptr)
	gtkMargin          [4]func(ptr, float64, int32)
	gtkPrintSettings   func() ptr
	gtkSettingsSet     func(ptr, string, string)
	gdkDisplay         func() ptr
	gdkSeat            func(ptr) ptr
	gdkPointer         func(ptr) ptr
	gdkPosition        func(ptr, ptr, *int32, *int32)
	gdkSetProgramClass func(string)
	gSetPrgname        func(string)
	gObjectNew         func(uintptr, uint32, *ptr, *gvalue) ptr
	gObjectUnref       func(ptr)
	gObjectRefSink     func(ptr) ptr
	gValueInit         func(*gvalue, uintptr) ptr
	gValueObject       func(*gvalue, ptr)
	gValueString       func(*gvalue, string)
	gSignal            func(ptr, string, ptr, ptr, ptr, int32) uint64
	gIdleAdd           func(ptr, ptr) uint32
	gFree              func(ptr)
	gDgettext          func(string, string) string
	pixbufNew          func(string, ptr) ptr
	wkContextNew       func(ptr) ptr
	wkUcmNew           func() ptr
	wkUcmHandler       func(ptr, string) bool
	wkUcmScript        func(ptr, ptr)
	wkScriptNew        func(string, int32, int32, ptr, ptr) ptr
	wkSettings         func(ptr) ptr
	wkSetGesture       func(ptr, bool)
	wkSetClipboard     func(ptr, bool)
	wkSetBackground    func(ptr, *[4]float64)
	wkLoad             func(ptr, string)
	wkLoadHTML         func(ptr, string, string)
	wkRunJS            func(ptr, string)
	wkZoom             func(ptr, float64)
	wkGetZoom          func(ptr) float64
	wkResultValue      func(ptr) ptr
	jscString          func(ptr) ptr
	wkNavAction        func(ptr) ptr
	wkNavRequest       func(ptr) ptr
	wkReqURI           func(ptr) string
	wkIgnore           func(ptr)
	wkPrintNew         func(ptr) ptr
	wkPrintSettings    func(ptr, ptr)
	wkPrintSetup       func(ptr, ptr)
	wkPrintDialog      func(ptr, ptr) int32
	wkPrint            func(ptr)
	wkViewType         func() uintptr
	wkDataType         func() uintptr
)

type gvalue [3]uint64 // GValue : type (8 octets) + 2 × 8 octets de données

const (
	gTypeString = 16 << 2
	gTypeObject = 20 << 2
)

var chargement = sync.OnceValue(func() (err error) {
	defer func() { // fonction absente d'une version ancienne
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return errors.New("pas d'écran")
	}
	const mode = purego.RTLD_NOW | purego.RTLD_GLOBAL
	var wk, jsc uintptr
	for _, v := range []string{"4.1", "4.0"} {
		n := map[string][2]string{"4.1": {"0", "0"}, "4.0": {"37", "18"}}[v]
		if wk, err = purego.Dlopen("libwebkit2gtk-"+v+".so."+n[0], mode); err != nil {
			continue
		}
		if jsc, err = purego.Dlopen("libjavascriptcoregtk-"+v+".so."+n[1], mode); err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	ouvre := func(n string) uintptr {
		h, e := purego.Dlopen(n, mode)
		if e != nil {
			panic(e)
		}
		return h
	}
	gtk, gdk := ouvre("libgtk-3.so.0"), ouvre("libgdk-3.so.0")
	gob, gl, pix := ouvre("libgobject-2.0.so.0"), ouvre("libglib-2.0.so.0"), ouvre("libgdk_pixbuf-2.0.so.0")
	f := func(p any, h uintptr, n string) { purego.RegisterLibFunc(p, h, n) }
	f(&gtkInitCheck, gtk, "gtk_init_check")
	f(&gtkMain, gtk, "gtk_main")
	f(&gtkMainQuit, gtk, "gtk_main_quit")
	f(&gtkWindowNew, gtk, "gtk_window_new")
	f(&gtkSetTitle, gtk, "gtk_window_set_title")
	f(&gtkSetDecorated, gtk, "gtk_window_set_decorated")
	f(&gtkSetSize, gtk, "gtk_window_set_default_size")
	f(&gtkSetPosition, gtk, "gtk_window_set_position")
	f(&gtkSetIconName, gtk, "gtk_window_set_icon_name")
	f(&gtkSetIcon, gtk, "gtk_window_set_icon")
	f(&gtkAdd, gtk, "gtk_container_add")
	f(&gtkShowAll, gtk, "gtk_widget_show_all")
	f(&gtkHide, gtk, "gtk_widget_hide")
	f(&gtkDestroy, gtk, "gtk_widget_destroy")
	f(&gtkIconify, gtk, "gtk_window_iconify")
	f(&gtkMaximize, gtk, "gtk_window_maximize")
	f(&gtkUnmaximize, gtk, "gtk_window_unmaximize")
	f(&gtkIsMaximized, gtk, "gtk_window_is_maximized")
	f(&gtkMoveDrag, gtk, "gtk_window_begin_move_drag")
	f(&gtkResizeDrag, gtk, "gtk_window_begin_resize_drag")
	f(&gtkSizeAllocate, gtk, "gtk_widget_size_allocate")
	f(&gtkPageSetupNew, gtk, "gtk_page_setup_new")
	f(&gtkPaperSizeNew, gtk, "gtk_paper_size_new")
	f(&gtkSetPaper, gtk, "gtk_page_setup_set_paper_size")
	for i, c := range []string{"top", "bottom", "left", "right"} {
		f(&gtkMargin[i], gtk, "gtk_page_setup_set_"+c+"_margin")
	}
	f(&gtkPrintSettings, gtk, "gtk_print_settings_new")
	f(&gtkSettingsSet, gtk, "gtk_print_settings_set")
	f(&gdkDisplay, gdk, "gdk_display_get_default")
	f(&gdkSeat, gdk, "gdk_display_get_default_seat")
	f(&gdkPointer, gdk, "gdk_seat_get_pointer")
	f(&gdkPosition, gdk, "gdk_device_get_position")
	f(&gdkSetProgramClass, gdk, "gdk_set_program_class")
	f(&gSetPrgname, gl, "g_set_prgname")
	f(&gObjectNew, gob, "g_object_new_with_properties")
	f(&gObjectUnref, gob, "g_object_unref")
	f(&gObjectRefSink, gob, "g_object_ref_sink")
	f(&gValueInit, gob, "g_value_init")
	f(&gValueObject, gob, "g_value_set_object")
	f(&gValueString, gob, "g_value_set_string")
	f(&gSignal, gob, "g_signal_connect_data")
	f(&gIdleAdd, gl, "g_idle_add")
	f(&gFree, gl, "g_free")
	f(&gDgettext, gl, "g_dgettext")
	f(&pixbufNew, pix, "gdk_pixbuf_new_from_file")
	f(&wkContextNew, wk, "webkit_web_context_new_with_website_data_manager")
	f(&wkUcmNew, wk, "webkit_user_content_manager_new")
	f(&wkUcmHandler, wk, "webkit_user_content_manager_register_script_message_handler")
	f(&wkUcmScript, wk, "webkit_user_content_manager_add_script")
	f(&wkScriptNew, wk, "webkit_user_script_new")
	f(&wkSettings, wk, "webkit_web_view_get_settings")
	f(&wkSetGesture, wk, "webkit_settings_set_media_playback_requires_user_gesture")
	f(&wkSetClipboard, wk, "webkit_settings_set_javascript_can_access_clipboard")
	f(&wkSetBackground, wk, "webkit_web_view_set_background_color")
	f(&wkLoad, wk, "webkit_web_view_load_uri")
	f(&wkLoadHTML, wk, "webkit_web_view_load_html")
	f(&wkZoom, wk, "webkit_web_view_set_zoom_level")
	f(&wkGetZoom, wk, "webkit_web_view_get_zoom_level")
	f(&wkResultValue, wk, "webkit_javascript_result_get_js_value")
	f(&jscString, jsc, "jsc_value_to_string")
	f(&wkNavAction, wk, "webkit_navigation_policy_decision_get_navigation_action")
	f(&wkNavRequest, wk, "webkit_navigation_action_get_request")
	f(&wkReqURI, wk, "webkit_uri_request_get_uri")
	f(&wkIgnore, wk, "webkit_policy_decision_ignore")
	f(&wkPrintNew, wk, "webkit_print_operation_new")
	f(&wkPrintSettings, wk, "webkit_print_operation_set_print_settings")
	f(&wkPrintSetup, wk, "webkit_print_operation_set_page_setup")
	f(&wkPrintDialog, wk, "webkit_print_operation_run_dialog")
	f(&wkPrint, wk, "webkit_print_operation_print")
	f(&wkViewType, wk, "webkit_web_view_get_type")
	f(&wkDataType, wk, "webkit_website_data_manager_get_type")
	/* exécution d'un script : nom changé en 2.40 (l'ancien reste, à défaut) */
	if s, e := purego.Dlsym(wk, "webkit_web_view_evaluate_javascript"); e == nil {
		var ev func(ptr, string, int, ptr, ptr, ptr, ptr, ptr)
		purego.RegisterFunc(&ev, s)
		wkRunJS = func(v ptr, js string) { ev(v, js, -1, 0, 0, 0, 0, 0) }
	} else {
		var ev func(ptr, string, ptr, ptr, ptr)
		f(&ev, wk, "webkit_web_view_run_javascript")
		wkRunJS = func(v ptr, js string) { ev(v, js, 0, 0, 0) }
	}
	return nil
})

func disponible() bool { return chargement() == nil }

/* --- passage sur le fil de GTK */

var (
	fileMu sync.Mutex
	file   []func()
	vide   ptr
)

func surFil(f func()) {
	fileMu.Lock()
	file = append(file, f)
	fileMu.Unlock()
	gIdleAdd(vide, 0)
}

/* --- signaux : un seul point d'entrée par nombre d'arguments ; le numéro (user_data) désigne la fonction Go */

type fn func(a, b, c ptr) ptr

var (
	fns                 []fn
	sig2, sig3, sig4    ptr
	mainWin, mainView   ptr
	mainCtx             ptr
	enAttente           = map[ptr]ptr{} // vues d'impression gardées le temps de leur travail
	dossierImpression   string
	ouvrirDialogueImpri = func(op, win ptr) { wkPrintDialog(op, win) }
)

func signal(obj ptr, nom string, args int, f fn) {
	fns = append(fns, f)
	h := map[int]ptr{2: sig2, 3: sig3, 4: sig4}[args]
	gSignal(obj, nom, h, ptr(len(fns)-1), 0, 0)
}

func initSignaux() {
	vide = purego.NewCallback(func(_ ptr) ptr {
		fileMu.Lock()
		l := file
		file = nil
		fileMu.Unlock()
		for _, f := range l {
			f()
		}
		return 0
	})
	sig2 = purego.NewCallback(func(a, d ptr) ptr { return fns[d](a, 0, 0) })
	sig3 = purego.NewCallback(func(a, b, d ptr) ptr { return fns[d](a, b, 0) })
	sig4 = purego.NewCallback(func(a, b, c, d ptr) ptr { return fns[d](a, b, c) })
}

func texte(p ptr) string { // chaîne C → Go, puis libérée
	if p == 0 {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&p)), n)) != 0 {
		n++
	}
	s := string(unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), n))
	gFree(p)
	return s
}

// objet crée un GObject avec des propriétés (objets ou chaînes).
func objet(t uintptr, noms []string, vals []any) ptr {
	cn, gv := make([]ptr, len(noms)), make([]gvalue, len(noms))
	keep := make([][]byte, len(noms))
	for i, n := range noms {
		keep[i] = append([]byte(n), 0)
		cn[i] = ptr(unsafe.Pointer(&keep[i][0]))
		switch v := vals[i].(type) {
		case ptr:
			gValueInit(&gv[i], gTypeObject)
			gValueObject(&gv[i], v)
		case string:
			gValueInit(&gv[i], gTypeString)
			gValueString(&gv[i], v)
		}
	}
	o := gObjectNew(t, uint32(len(noms)), &cn[0], &gv[0])
	runtime.KeepAlive(keep)
	return o
}

// vue crée une vue web avec un script au chargement (0 = début du document, 1 = fin) et reçoit ses messages.
func vue(js string, quand, cadres int32, recu func(string)) ptr {
	ucm := wkUcmNew()
	signal(ucm, "script-message-received::fenetre", 3, func(_, r, _ ptr) ptr {
		recu(texte(jscString(wkResultValue(r))))
		return 0
	})
	wkUcmHandler(ucm, "fenetre")
	if js != "" {
		wkUcmScript(ucm, wkScriptNew(js, cadres, quand, 0, 0))
	}
	return objet(wkViewType(), []string{"web-context", "user-content-manager"}, []any{mainCtx, ucm})
}

func ouvrir(o Options, pret func()) error {
	runtime.LockOSThread()
	gSetPrgname("openmaltforge")
	if !gtkInitCheck(0, 0) {
		return ErrAbsent
	}
	gdkSetProgramClass("openmaltforge") // regroupe la fenêtre sous l'icône OpenMaltForge du panneau
	initSignaux()
	dossierImpression = o.Dir
	dm := objet(wkDataType(), []string{"base-data-directory", "base-cache-directory"},
		[]any{filepath.Join(o.Dir, ".webkit"), filepath.Join(o.Dir, ".webkit", "cache")})
	mainCtx = wkContextNew(dm)

	w := gtkWindowNew(0)
	mainWin = w
	gtkSetTitle(w, o.Titre)
	gtkSetDecorated(w, false)
	gtkSetSize(w, largeur, hauteur)
	gtkSetPosition(w, 1)
	gtkSetIconName(w, "openmaltforge")
	if f := desktop.IconFile(o.Dir); f != "" {
		if p := pixbufNew(f, 0); p != 0 {
			gtkSetIcon(w, p)
		}
	}

	affichee, fini, bloquee := false, false, false
	fin := func() {
		if !fini {
			fini = true
			gtkHide(w)
			gtkMainQuit()
		}
	}
	var demande time.Time
	fermer := func() { // la page enregistre (ou demande) avant de se fermer ; page bloquée : deuxième demande
		if !affichee || (!demande.IsZero() && time.Since(demande) > 3*time.Second) {
			fin()
			return
		}
		demande = time.Now()
		wkRunJS(mainView, "__omfFermer()")
	}
	mainView = vue(script("linux"), 0, 0, func(m string) {
		quoi, val, _ := strings.Cut(m, ":")
		switch quoi {
		case "pret":
			if !affichee {
				affichee = true
				pret()
				pileSignaux()
				essai()
			}
			demande = time.Time{}
			wkRunJS(mainView, "__omfMax("+strconv.FormatBool(gtkIsMaximized(w))+")")
		case "min":
			gtkIconify(w)
		case "max":
			if gtkIsMaximized(w) {
				gtkUnmaximize(w)
			} else {
				gtkMaximize(w)
			}
		case "ferme":
			fin()
		case "bouge":
			x, y := souris()
			gtkMoveDrag(w, 1, x, y, 0)
		case "bord":
			if e, ok := map[string]int32{"NW": 0, "N": 1, "NE": 2, "W": 3, "E": 4, "SW": 5, "S": 6, "SE": 7}[val]; ok {
				x, y := souris()
				gtkResizeDrag(w, e, 1, x, y, 0)
			}
		case "lien":
			lien(val)
		case "zoom":
			wkZoom(mainView, zoom(wkGetZoom(mainView), val))
		case "imprime":
			ouvrirDialogueImpri(impression(mainView, 0), w)
		case "courses":
			imprimeHTML(val, o.URL)
		case "essai":
			essaiDit(val)
		}
	})
	s := wkSettings(mainView)
	wkSetGesture(s, false) // sons du déroulé du brassin
	wkSetClipboard(s, true)
	wkSetBackground(mainView, &[4]float64{0x0e / 255., 0x12 / 255., 0x18 / 255., 1})
	signal(mainView, "decide-policy", 4, func(_, d, t ptr) ptr {
		if t > 1 {
			return 0
		}
		u := wkReqURI(wkNavRequest(wkNavAction(d)))
		if strings.HasPrefix(u, o.URL) || strings.HasPrefix(u, "blob:") || strings.HasPrefix(u, "data:") || strings.HasPrefix(u, "about:") {
			return 0
		}
		wkIgnore(d)
		lien(u)
		return 1
	})
	signal(w, "delete-event", 3, func(_, _, _ ptr) ptr { fermer(); return 1 })
	signal(w, "notify::is-maximized", 3, func(_, _, _ ptr) ptr {
		wkRunJS(mainView, "window.__omfMax&&__omfMax("+strconv.FormatBool(gtkIsMaximized(w))+")")
		return 0
	})
	gtkAdd(w, mainView)
	wkLoad(mainView, o.URL)
	gtkShowAll(w)
	garde := time.AfterFunc(attente, func() {
		surFil(func() {
			if !affichee {
				bloquee = true
				fin()
			}
		})
	})
	gtkMain()
	garde.Stop()
	if bloquee {
		gtkDestroy(w)
		return ErrAbsent
	}
	return nil
}

// libere détruit une vue d'impression une fois son travail terminé (hors du signal en cours).
func libere(v ptr) {
	surFil(func() {
		if op := enAttente[v]; op != 0 {
			delete(enAttente, v)
			gObjectUnref(op)
		}
		gtkDestroy(v)
		gObjectUnref(v)
	})
}

// essai, essaiDit : banc d'essai (essai_linux.go, option de compilation « essai »).
var (
	essai    = func() {}
	essaiDit = func(string) {}
)

// pileSignaux : JavaScriptCore installe ses gestionnaires de signaux sans SA_ONSTACK, ce que Go n'accepte pas sur ses
// propres fils (arrêt brutal pendant un ramassage de mémoire du moteur) ; l'option est ajoutée ici.
func pileSignaux() {
	c, err := purego.Dlopen("libc.so.6", purego.RTLD_NOW)
	if err != nil {
		return
	}
	var sigaction func(int32, ptr, ptr) int32
	purego.RegisterLibFunc(&sigaction, c, "sigaction")
	const onstack = 0x08000000
	for n := int32(1); n < 32; n++ {
		var a [19]uint64 // struct sigaction (glibc, 64 bits) : gestionnaire, masque (128 octets), options, retour
		if sigaction(n, 0, ptr(unsafe.Pointer(&a))) != 0 || a[0] < 2 || a[17]&onstack != 0 {
			continue
		}
		a[17] |= onstack
		sigaction(n, ptr(unsafe.Pointer(&a)), 0)
	}
}

func souris() (int32, int32) {
	var x, y int32
	gdkPosition(gdkPointer(gdkSeat(gdkDisplay())), 0, &x, &y)
	return x, y
}

/* --- impression : WebKitGTK ne lit pas les marges de la page (« @page »), elles sont données ici (mm) */

func impression(v ptr, marge float64) ptr {
	op, ps := wkPrintNew(v), gtkPageSetupNew()
	gtkSetPaper(ps, gtkPaperSizeNew("iso_a4"))
	for _, m := range gtkMargin {
		m(ps, marge, 3) // GTK_UNIT_MM
	}
	wkPrintSetup(op, ps)
	return op
}

// imprimeHTML imprime un document à part (liste de courses, marges de 14 mm).
func imprimeHTML(html, base string) {
	v := gObjectRefSink(vue("", 0, 0, func(string) {}))
	signal(v, "load-changed", 3, func(_, e, _ ptr) ptr {
		if uint32(e) == 3 { // WEBKIT_LOAD_FINISHED
			op := impression(v, 14)
			enAttente[v] = op
			signal(op, "finished", 2, func(_, _, _ ptr) ptr { libere(v); return 0 })
			ouvrirDialogueImpri(op, mainWin)
		}
		return 0
	})
	wkLoadHTML(v, html, base)
}

func pdf(ctx context.Context, u string) ([]byte, int, error) {
	f, err := os.CreateTemp(dossierImpression, ".pdf-*.pdf")
	if err != nil {
		return nil, 0, err
	}
	nom := f.Name()
	f.Close()
	defer os.Remove(nom)
	type res struct {
		n   int
		err error
	}
	c := make(chan res, 4)
	surFil(func() {
		var v ptr
		pages := 0
		v = vue(scriptPDF, 1, 1, func(m string) {
			pages, _ = strconv.Atoi(strings.TrimPrefix(m, "pdf:"))
			if pages < 0 {
				c <- res{0, errors.New("mise en page impossible")}
				libere(v)
				return
			}
			op := impression(v, 0)
			enAttente[v] = op
			s := gtkPrintSettings()
			gtkSettingsSet(s, "printer", gDgettext("gtk30", "Print to File")) // nom traduit par GTK
			gtkSettingsSet(s, "output-file-format", "pdf")
			gtkSettingsSet(s, "output-uri", (&url.URL{Scheme: "file", Path: nom}).String())
			wkPrintSettings(op, s)
			echec := false
			signal(op, "failed", 3, func(_, _, _ ptr) ptr { echec = true; return 0 })
			signal(op, "finished", 2, func(_, _, _ ptr) ptr {
				libere(v)
				var e error
				if echec {
					e = errors.New("impression en PDF impossible")
				}
				c <- res{pages, e}
				return 0
			})
			wkPrint(op)
		})
		gObjectRefSink(v)
		gtkSizeAllocate(v, ptr(unsafe.Pointer(&[4]int32{0, 0, 794, 1123})))
		wkLoad(v, u)
	})
	select {
	case r := <-c:
		if r.err != nil {
			return nil, 0, r.err
		}
		b, err := os.ReadFile(nom)
		return b, r.n, err
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	}
}
