/* Fenêtre d'OpenMaltForge (6.18.0) : script ajouté par le programme au chargement de la page, quand elle s'affiche dans
   le moteur du système (WebKitGTK, WKWebView, WebView2) et non dans un navigateur. Pose les boutons de fenêtre dans
   l'en-tête et transmet au programme ce qu'il est seul à pouvoir faire (déplacer, agrandir, imprimer, ouvrir un lien…).
   __SYS__ : linux, darwin ou windows. */
(() => {
  if (window.top !== window) {
    /* cadres (documentation) : seulement les liens vers l'extérieur */
    addEventListener(
      'click',
      e => {
        const a = e.target.closest && e.target.closest('a[href]');
        if (!a || !/^(https?|mailto):/.test(a.href) || a.origin === location.origin) return;
        e.preventDefault();
        try {
          window.top.__omfDit('lien:' + a.href);
        } catch (_) {}
      },
      true
    );
    return;
  }
  const SYS = '__SYS__',
    KIT = SYS !== 'windows',
    dit = (window.__omfDit = m =>
      KIT ? window.webkit.messageHandlers.fenetre.postMessage(m) : window.chrome.webview.postMessage(m));

  const CSS = `
#omfwin{position:fixed;top:0;right:0;z-index:2147483000;display:flex;height:40px}
#omfwin button{all:unset;border:0!important;background:none!important;border-radius:0!important;padding:0!important;box-sizing:border-box;width:44px;height:40px;display:flex;align-items:center;justify-content:center;color:#c9d1dc;cursor:default}
:root.light #omfwin button{color:#333}
#omfwin button:hover{background:rgba(128,128,128,.28)!important}
#omfwin button.f:hover{background:#d9363e!important;color:#fff!important}
#omfwin svg{width:14px;height:14px;fill:none;stroke:currentColor;stroke-width:1.3}
.omfbord{position:fixed;z-index:2147483001}
.omfmax .omfbord{display:none}
html body>header{user-select:none;-webkit-user-select:none}
html:not(.omf-darwin) body>header{padding-right:142px!important}
html.omf-darwin:not(.omfplein) body>header{padding-left:84px!important}
html body #brrunv{padding-top:44px!important}
@media (min-width:900px){
html body>header{flex-wrap:nowrap!important;padding-top:0!important;height:40px!important}
html body>header>*{flex:none!important;white-space:nowrap}
html body>header>#hbar{flex:1 1 0!important;order:0!important;min-width:0;flex-wrap:nowrap!important;overflow:hidden}
}
@media print{#omfwin,.omfbord{display:none!important}}
/* WebKit : listes et flèches natives aux couleurs du thème */
html.omf-kit:not(.light){color-scheme:dark}
html.omf-kit select{-webkit-appearance:none!important;appearance:none!important;padding-right:22px!important;background-repeat:no-repeat!important;background-position:right 7px center!important;background-size:10px!important;background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 10 6' fill='none' stroke='%238a93a0' stroke-width='1.5'%3E%3Cpath d='M1 1l4 4 4-4'/%3E%3C/svg%3E")!important}
html.omf-kit input[type=number]:not(:hover):not(:focus)::-webkit-inner-spin-button{opacity:0}
/* WebKit : pas de marges « @page », coupures de page à éviter à la main */
@media print{
html.omf-kit body .shpage{min-height:295mm!important}
html.omf-kit body .shpage *{break-inside:auto!important;page-break-inside:auto!important}
html.omf-kit body main .lblpre,html.omf-kit body main .lbpage{height:285mm!important}
}`;

  const pose = () => {
    const H = document.documentElement,
      st = document.createElement('style');
    H.classList.add('omf-' + SYS);
    if (KIT) H.classList.add('omf-kit');
    st.textContent = CSS;
    H.append(st); /* après les feuilles de l'application */
    if (SYS !== 'darwin') {
      const d = document.createElement('div');
      d.id = 'omfwin';
      d.innerHTML =
        '<button data-w="min" aria-label="Réduire"><svg viewBox="0 0 14 14"><path d="M2 7h10"/></svg></button>' +
        '<button data-w="max" aria-label="Agrandir"><svg viewBox="0 0 14 14"><rect x="2.5" y="2.5" width="9" height="9" rx="1"/></svg></button>' +
        '<button class="f" data-w="fermer" aria-label="Fermer"><svg viewBox="0 0 14 14"><path d="M2.5 2.5l9 9M11.5 2.5l-9 9"/></svg></button>';
      d.addEventListener('click', e => {
        const b = e.target.closest('[data-w]');
        if (b) b.dataset.w === 'fermer' ? window.__omfFermer() : dit(b.dataset.w);
      });
      document.body.append(d);
      /* bords et coins : redimensionner */
      const B = 5,
        C = 10,
        bord = (n, cur, css) => {
          const z = document.createElement('div');
          z.className = 'omfbord';
          z.style.cssText = css + ';cursor:' + cur + '-resize';
          z.addEventListener('mousedown', e => {
            if (e.button) return;
            e.preventDefault();
            dit('bord:' + n);
          });
          document.body.append(z);
        };
      bord('N', 'n', `top:0;left:0;right:0;height:${B - 1}px`);
      bord('S', 's', `bottom:0;left:0;right:0;height:${B}px`);
      bord('W', 'w', `top:0;bottom:0;left:0;width:${B}px`);
      bord('E', 'e', `top:0;bottom:0;right:0;width:${B - 1}px`);
      bord('NW', 'nw', `top:0;left:0;width:${C}px;height:${B}px`);
      bord('NE', 'ne', `top:0;right:0;width:${C}px;height:${B}px`);
      bord('SW', 'sw', `bottom:0;left:0;width:${C}px;height:${C}px`);
      bord('SE', 'se', `bottom:0;right:0;width:${C}px;height:${C}px`);
    }
    dit('pret');
  };
  /* état de la fenêtre, donné par le programme */
  window.__omfMax = v => document.documentElement.classList.toggle('omfmax', !!v);
  window.__omfPlein = v => document.documentElement.classList.toggle('omfplein', !!v);

  /* fermeture : question s'il reste des modifications non enregistrées, puis dernières écritures (déroulé du brassin) */
  let ferme = false;
  window.__omfFermer = async () => {
    if (ferme) return;
    ferme = true;
    try {
      if (typeof READY !== 'undefined' && READY && PEND && autoMin() !== 0) {
        const ok = await bcAsk('Des modifications ne sont pas enregistrées. Fermer OpenMaltForge quand même ?', {
          title: 'Fermer OpenMaltForge',
          ok: 'Fermer',
          cancel: 'Annuler'
        });
        if (!ok) {
          ferme = false;
          return;
        }
      }
    } catch (_) {}
    try {
      dispatchEvent(new Event('pagehide'));
    } catch (_) {}
    setTimeout(() => dit('ferme'), 400);
  };

  /* zone libre de l'en-tête (ou du haut du déroulé) : glisser = déplacer, double-clic = agrandir */
  const libre = e =>
    e.button === 0 &&
    e.clientY < 44 &&
    e.target.closest &&
    e.target.closest('body > header, #brrunv') &&
    !e.target.closest('button, a, input, select, textarea, label, nav, #hbar > *, #omfwin, .omfbord');
  let p = null,
    suit = false;
  addEventListener('mousedown', e => (p = libre(e) ? [e.screenX, e.screenY] : null), true);
  addEventListener(
    'mousemove',
    e => {
      if (!(e.buttons & 1)) p = suit = null;
      if (p && Math.hypot(e.screenX - p[0], e.screenY - p[1]) > 3) {
        p = null;
        suit = SYS === 'darwin';
        dit('bouge');
      } else if (suit) dit('suit'); /* Mac : la fenêtre suit la souris */
    },
    true
  );
  addEventListener('mouseup', () => (p = suit = null), true);
  addEventListener('dblclick', e => libre(e) && dit('max'), true);

  /* liens vers l'extérieur : navigateur ou logiciel de mail habituel */
  addEventListener(
    'click',
    e => {
      const a = e.target.closest && e.target.closest('a[href]');
      if (!a || a.dataset.donopen || !/^(https?|mailto):/.test(a.href) || a.origin === location.origin) return;
      e.preventDefault();
      dit('lien:' + a.href);
    },
    true
  );

  if (KIT) {
    /* fichiers exportés : écrits par le programme dans le dossier Téléchargements */
    const prend = a => {
      if (!a.hasAttribute('download') || !/^(blob|data):/.test(a.href)) return false;
      const nom = a.download || 'fichier';
      fetch(a.href)
        .then(r => r.blob())
        .then(b =>
          fetch('api/telecharge?nom=' + encodeURIComponent(nom), {
            method: 'POST',
            headers: { 'X-OpenMaltForge': '1' },
            body: b
          })
        )
        .then(async r => {
          const t = await r.text();
          if (!r.ok) throw new Error(t);
          notify('telecharge', 'Fichier enregistré dans Téléchargements : ' + t, 'ok');
        })
        .catch(e => notify('telecharge', '⚠ Export impossible : ' + ((e && e.message) || e), 'err'));
      return true;
    };
    const clic = HTMLAnchorElement.prototype.click;
    HTMLAnchorElement.prototype.click = function () {
      if (!prend(this)) clic.call(this);
    };
    addEventListener(
      'click',
      e => {
        const a = e.target.closest && e.target.closest('a[download]');
        if (a && prend(a)) e.preventDefault();
      },
      true
    );
    /* zoom de la page : Ctrl (ou Cmd) + / − / 0 */
    addEventListener('keydown', e => {
      if (!(e.ctrlKey || e.metaKey) || e.altKey) return;
      const z = { '+': '+', '=': '+', '-': '-', 0: '0' }[e.key];
      if (!z) return;
      e.preventDefault();
      dit('zoom:' + z);
    });
    window.print = () => dit('imprime');
    /* liste de courses : WebKit imprime toujours la page entière, jamais un cadre ; son document part à part */
    addEventListener('load', () => {
      window.coursesPrint = () => {
        const f = document.createElement('iframe');
        f.style.cssText =
          'position:fixed;left:-10000px;top:0;width:' + Math.round((182 * 96) / 25.4) + 'px;height:1200px;border:0';
        document.body.appendChild(f);
        const w = f.contentWindow;
        w.document.open();
        w.document.write(coursesHtml());
        w.document.close();
        if (LANG !== 'fr') {
          w.document.documentElement.lang = LANG;
          trTree(w.document.head.querySelector('title'));
          trTree(w.document.body);
        }
        setTimeout(() => {
          coursesFit(w);
          dit('courses:<!DOCTYPE html>' + w.document.documentElement.outerHTML);
          f.remove();
        }, 150);
      };
    });
  }
  document.body ? pose() : addEventListener('DOMContentLoaded', pose);
})();
