//go:build essai

package fenetre

import (
	"fmt"
	"net/url"
	"os"
)

/*
Banc d'essai (go build -tags essai), jamais dans les livrables : une fois la page affichée, joue le script

	$OMF_ESSAI_JS, écrit ses messages « essai:… » et imprime dans $OMF_ESSAI_IMP<n>.pdf au lieu d'ouvrir la fenêtre
	d'impression.
*/
func init() {
	n := 0
	ouvrirDialogueImpri = func(op, _ ptr) {
		n++
		s := gtkPrintSettings()
		gtkSettingsSet(s, "printer", gDgettext("gtk30", "Print to File"))
		gtkSettingsSet(s, "output-file-format", "pdf")
		gtkSettingsSet(s, "output-uri", (&url.URL{Scheme: "file", Path: fmt.Sprintf("%s%d.pdf", os.Getenv("OMF_ESSAI_IMP"), n)}).String())
		wkPrintSettings(op, s)
		wkPrint(op)
	}
	essai = func() {
		if b, err := os.ReadFile(os.Getenv("OMF_ESSAI_JS")); err == nil {
			wkRunJS(mainView, "(async()=>{const dis=x=>__omfDit('essai:'+x),w=ms=>new Promise(r=>setTimeout(r,ms));try{"+string(b)+"}catch(e){dis('ERREUR '+e)}})()")
		}
	}
	essaiDit = func(s string) { fmt.Println("essai:", s) }
}
