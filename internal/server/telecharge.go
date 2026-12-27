package server

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Telechargements (6.18.0) : dossier des fichiers exportés quand la fenêtre est celle du moteur du système (WebKit) ;
// "" sinon : c'est alors le navigateur qui enregistre les fichiers et l'adresse est refusée.
var Telechargements string

// telecharge écrit un fichier exporté (POST /api/telecharge?nom=…) dans le dossier Téléchargements, sans jamais
// remplacer un fichier existant : « nom (1).pdf », « nom (2).pdf »…
func (s *Server) telecharge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if !writeAllowed(w, r) {
		return
	}
	if Telechargements == "" {
		http.NotFound(w, r)
		return
	}
	nom := strings.TrimLeft(strings.Map(func(c rune) rune {
		if c < 32 || strings.ContainsRune(`/\\:*?"<>|`, c) {
			return '_'
		}
		return c
	}, r.URL.Query().Get("nom")), ". ")
	if nom == "" {
		nom = "fichier"
	}
	if err := os.MkdirAll(Telechargements, 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ext := filepath.Ext(nom)
	base := strings.TrimSuffix(nom, ext)
	var f *os.File
	var err error
	for i := 0; i < 1000; i++ {
		if i > 0 {
			nom = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		if f, err = os.OpenFile(filepath.Join(Telechargements, nom), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); !errors.Is(err, os.ErrExist) {
			break
		}
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, err = io.Copy(f, r.Body)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(f.Name())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, nom)
}
