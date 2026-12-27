//go:build essai

package fenetre

import (
	"os"
	"strings"

	"github.com/wailsapp/go-webview2/pkg/edge"
)

// Banc d'essai (voir essai_linux.go) ; les messages vont dans le fichier $OMF_ESSAI_LOG.
func init() {
	essaiArgs = strings.Fields(os.Getenv("OMF_ESSAI_ARGS"))
	essai = func(wv *edge.Chromium) {
		if b, err := os.ReadFile(os.Getenv("OMF_ESSAI_JS")); err == nil {
			wv.Eval("(async()=>{const dis=x=>__omfDit('essai:'+x),w=ms=>new Promise(r=>setTimeout(r,ms));try{" + string(b) + "}catch(e){dis('ERREUR '+e)}})()")
		}
	}
	essaiDit = func(s string) {
		if f, err := os.OpenFile(os.Getenv("OMF_ESSAI_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			f.WriteString(s + "\n")
			f.Close()
		}
	}
}
