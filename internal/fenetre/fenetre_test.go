package fenetre

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openmaltforge/internal/config"
)

// Moteur planté au lancement précédent (témoin de la même version) : navigateur, sans réessayer.
func TestTemoinPlantage(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, ".fenetre"), []byte(config.Version), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Ouvrir(Options{URL: "http://localhost:1/", Dir: d}); !errors.Is(err, ErrAbsent) {
		t.Fatalf("ErrAbsent attendu, reçu %v", err)
	}
}

func TestScriptEtZoom(t *testing.T) {
	if s := script("windows"); strings.Contains(s, "'__SYS__'") || !strings.Contains(s, "SYS = 'windows'") {
		t.Fatal("système non remplacé dans fenetre.js")
	}
	if z := zoom(zoom(1, "+"), "0"); z != 1 {
		t.Fatalf("zoom remis à 1 attendu, reçu %v", z)
	}
	if z := zoom(3, "+"); z != 3 {
		t.Fatalf("zoom borné à 3 attendu, reçu %v", z)
	}
}
