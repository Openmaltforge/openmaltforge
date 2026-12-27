// Package fenetre (6.18.0) : fenêtre d'OpenMaltForge affichée par le moteur web du système — WebKitGTK sous Linux,
// WKWebView sous macOS, WebView2 sous Windows — sans barre de titre : les boutons sont dans l'en-tête de l'application
// (fenetre.js). Le moteur est chargé au lancement, sans CGO : s'il manque, Ouvrir renvoie ErrAbsent et le programme
// s'affiche comme avant dans un navigateur Chromium (package desktop).
package fenetre

import (
	"context"
	_ "embed"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"openmaltforge/internal/config"
	"openmaltforge/internal/desktop"
)

// Options de la fenêtre.
type Options struct {
	URL   string // adresse de l'application (http://localhost:port/)
	Dir   string // dossier de données (réglages du moteur dans .webkit / .webview2)
	Titre string
}

// ErrAbsent : moteur web du système introuvable ou inutilisable (la fenêtre n'a pas été affichée).
var ErrAbsent = errors.New("moteur web du système absent")

const (
	largeur, hauteur = 1440, 900
	attente          = 25 * time.Second // au-delà, la page ne s'affichera pas : navigateur
)

//go:embed fenetre.js
var scriptPage string

//go:embed pdf.js
var scriptPDF string

func script(sys string) string { return strings.ReplaceAll(scriptPage, "__SYS__", sys) }

var ouverte atomic.Bool

// Ouvrir affiche la fenêtre et ne rend la main qu'à sa fermeture. À appeler depuis la goroutine principale.
func Ouvrir(o Options) error {
	/* témoin : si le moteur a planté avant d'afficher la page, le lancement suivant passe par le navigateur (jusqu'à la
	   version suivante d'OpenMaltForge) */
	t := filepath.Join(o.Dir, ".fenetre")
	if b, err := os.ReadFile(t); err == nil && string(b) == config.Version {
		return ErrAbsent
	}
	if !disponible() {
		return ErrAbsent
	}
	_ = os.WriteFile(t, []byte(config.Version), 0o644)
	err := ouvrir(o, func() {
		ouverte.Store(true)
		_ = os.Remove(t)
	})
	ouverte.Store(false)
	if err == nil {
		_ = os.Remove(t) // fermée avant la fin du chargement
	}
	return err
}

// Ouverte : la fenêtre du moteur système est affichée.
func Ouverte() bool { return ouverte.Load() }

// PDF imprime une page (A4) en PDF avec le moteur de la fenêtre ouverte ; renvoie aussi le nombre de pages annoncé.
// ErrAbsent si ce moteur ne sait pas le faire : le navigateur prend alors le relais.
func PDF(ctx context.Context, u string) ([]byte, int, error) {
	if !Ouverte() {
		return nil, 0, ErrAbsent
	}
	return pdf(ctx, u)
}

// varNavigateur : « navigateur » = ne pas utiliser le moteur du système (posée par relance).
const varNavigateur = "OPENMALTFORGE_FENETRE"

// relance rouvre OpenMaltForge dans le navigateur quand le moteur du système refuse de démarrer (Windows, macOS : le
// moteur ne peut pas être arrêté proprement), puis termine ce programme.
func relance() {
	if exe, err := os.Executable(); err == nil {
		c := exec.Command(exe, os.Args[1:]...)
		c.Env = append(os.Environ(), varNavigateur+"=navigateur")
		_ = c.Start()
	}
	os.Exit(0)
}

// lien ouvre une adresse externe (site ou mail) dans le logiciel habituel ; toute autre adresse est ignorée.
func lien(s string) {
	if u, err := url.Parse(s); err == nil && (u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "mailto") {
		_ = desktop.OpenURL(s)
	}
}

// zoom : nouveau niveau après Ctrl + / − / 0.
func zoom(z float64, s string) float64 {
	switch s {
	case "+":
		return min(z*1.1, 3)
	case "-":
		return max(z/1.1, 0.4)
	}
	return 1
}
