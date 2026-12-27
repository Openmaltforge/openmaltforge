/* Page à imprimer en PDF (6.18.0) : WebKit n'a pas de « mode impression » à l'écran ; les règles d'impression sont donc
   appliquées avant de mesurer et de répartir les sections (omfPaginate, beerxml.js). */
(async () => {
  let n = 0;
  try {
    for (const s of document.styleSheets)
      for (const r of s.cssRules)
        if (r.type === 4) {
          const m = r.media.mediaText;
          if (/print/.test(m)) r.media.mediaText = 'all';
          else if (/screen/.test(m)) r.media.mediaText = 'not all';
        }
    document.body.offsetHeight;
    await document.fonts.ready;
    if (typeof omfPaginate === 'function') n = omfPaginate();
    document.body.offsetHeight;
    await document.fonts.ready;
    document.querySelectorAll('.shpage *').forEach(e => (e.style.breakInside = 'auto'));
    document.querySelectorAll('.shpage').forEach(e => {
      e.style.setProperty('min-height', '295mm', 'important');
      e.style.height = 'auto';
    });
  } catch (e) {
    n = -1;
  }
  window.webkit.messageHandlers.fenetre.postMessage('pdf:' + n);
})();
