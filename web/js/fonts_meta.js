/* 6.14.31 : liste des polices de départ SANS leur contenu (n = nom, f = famille CSS interne, v = version de la liste :
   2, 3 et 4 = polices de l'interface, non supprimables ; 5 = Covered By Your Grace). Toujours chargée ; le contenu
   (fonts_seed.js, 7,5 Mo) n'est chargé que si une police de départ manque dans la base (fontsSeed, labels.js).
   Même liste et même ordre que FONTS_SEED : vérifié par web/fonts_test.go. */
const FONTS_LIST = [
  { n: 'Anton-Regular', f: 'LF Anton' },
  { n: 'Bangers-Regular', f: 'LF Bangers' },
  { n: 'BlackOpsOne-Regular', f: 'LF BlackOps' },
  { n: 'MetalMania-Regular', f: 'LF Metal Mania' },
  { n: 'NewRocker-Regular', f: 'LF New Rocker' },
  { n: 'Oswald', f: 'LF Oswald' },
  { n: 'PirataOne-Regular', f: 'LF Pirata' },
  { n: 'Rye-Regular', f: 'LF Rye' },
  { n: 'Sancreek-Regular', f: 'LF Sancreek' },
  { n: 'BebasNeue-Regular', f: 'Bebas Neue', v: 2 },
  { n: 'Bungee-Regular', f: 'Bungee', v: 2 },
  { n: 'Creepster-Regular', f: 'Creepster', v: 2 },
  { n: 'HennyPenny-Regular', f: 'Henny Penny', v: 2 },
  { n: 'Kalam-Regular', f: 'Kalam', v: 2 },
  { n: 'KaushanScript-Regular', f: 'Kaushan Script', v: 2 },
  { n: 'PermanentMarker-Regular', f: 'Permanent Marker', v: 2 },
  { n: 'StardosStencil-Regular', f: 'Stardos Stencil', v: 2 },
  { n: 'UnifrakturCook-Bold', f: 'UnifrakturCook', v: 2 },
  { n: 'BowlbyOne-Regular', v: 3 },
  { n: 'Caprasimo-Regular', v: 3 },
  { n: 'CourierPrime-Regular', v: 3 },
  { n: 'CourierPrime-Bold', v: 3 },
  { n: 'CourierPrime-Italic', v: 3 },
  { n: 'CourierPrime-BoldItalic', v: 3 },
  { n: 'Inter-VariableFont_opszwght', v: 3 },
  { n: 'Inter-Italic-VariableFont_opszwght', v: 3 },
  { n: 'PlayfairDisplay-VariableFont_wght', v: 3 },
  { n: 'PlayfairDisplay-Italic-VariableFont_wght', v: 3 },
  { n: 'RobotoMono-VariableFont_wght', v: 3 },
  { n: 'RobotoMono-Italic-VariableFont_wght', v: 3 },
  { n: 'RockSalt-Regular', v: 3 },
  { n: 'CoveredByYourGrace-Regular', f: 'LF Covered', v: 5 }
];
