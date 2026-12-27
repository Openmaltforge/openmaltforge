/* Table de correspondance des ingrédients divers dans les 5 langues de l'application (sels, acides, sucres, clarifiants, épices…).
   Sert à l'import des recettes : « Calcium Chloride », « Cloruro de calcio » et « Chlorure de calcium » sont le même ingrédient.
   Une ligne = un ingrédient : [français, anglais, espagnol, italien, portugais, symboles / autres noms] ; synonymes séparés par « | ».
   L'ordre des mots, les accents, les pluriels et les mots de INGT_VIDE (moulu, entier, frais…) ne comptent pas.
   Un nom ne doit figurer que dans une ligne. Chargé AVANT beerxml.js. */
const INGT = [
  /* sels et minéraux */
  ['Sulfate de calcium (gypse)|Gypse|Sulfate de calcium', 'Gypsum|Calcium sulfate|Calcium sulphate|Brewing gypsum', 'Yeso|Sulfato de calcio|Sulfato cálcico', 'Gesso|Solfato di calcio', 'Gesso|Sulfato de cálcio', 'CaSO4'],
  ['Chlorure de calcium', 'Calcium chloride', 'Cloruro de calcio|Cloruro cálcico', 'Cloruro di calcio', 'Cloreto de cálcio', 'CaCl2'],
  ['Sulfate de magnésium (Epsom)|Sulfate de magnésium|Sel d’Epsom', 'Epsom salt|Magnesium sulfate|Magnesium sulphate|Epsom', 'Sal de Epsom|Sulfato de magnesio|Sulfato magnésico|Sales de Epsom', 'Sale di Epsom|Solfato di magnesio|Sale inglese', 'Sal de Epsom|Sulfato de magnésio|Sal amargo', 'MgSO4'],
  ['Chlorure de sodium|Sel|Sel de table|Sel de cuisine|Sel marin|Sel non iodé|Sel de mer', 'Sodium chloride|Salt|Table salt|Canning salt|Pickling salt|Kosher salt|Sea salt|Non-iodized salt|Brewing salt', 'Cloruro de sodio|Cloruro sódico|Sal|Sal de mesa|Sal común|Sal marina', 'Cloruro di sodio|Sale|Sale da cucina|Sale da tavola|Sale marino', 'Cloreto de sódio|Sal de cozinha|Sal marinho', 'NaCl'],
  ['Chlorure de potassium', 'Potassium chloride', 'Cloruro de potasio|Cloruro potásico', 'Cloruro di potassio', 'Cloreto de potássio', 'KCl'],
  ['Bicarbonate de sodium|Bicarbonate de soude|Bicarbonate', 'Sodium bicarbonate|Baking soda|Bicarbonate of soda', 'Bicarbonato de sodio|Bicarbonato sódico|Bicarbonato', 'Bicarbonato di sodio', 'Bicarbonato de sódio', 'NaHCO3'],
  ['Carbonate de calcium|Craie', 'Calcium carbonate|Chalk', 'Carbonato de calcio|Carbonato cálcico|Creta', 'Carbonato di calcio', 'Carbonato de cálcio|Giz', 'CaCO3'],
  ['Hydroxyde de calcium|Chaux éteinte|Chaux', 'Calcium hydroxide|Slaked lime|Pickling lime|Hydrated lime', 'Hidróxido de calcio|Cal apagada|Cal hidratada', 'Idrossido di calcio|Calce spenta|Calce idrata', 'Hidróxido de cálcio|Cal hidratada', 'Ca(OH)2'],
  ['Chlorure de magnésium', 'Magnesium chloride', 'Cloruro de magnesio|Cloruro magnésico', 'Cloruro di magnesio', 'Cloreto de magnésio', 'MgCl2'],
  ['Métabisulfite de potassium', 'Potassium metabisulfite|Potassium metabisulphite|Campden|Campden tablet', 'Metabisulfito de potasio|Metabisulfito potásico', 'Metabisolfito di potassio', 'Metabissulfito de potássio', 'K2S2O5'],
  ['Métabisulfite de sodium', 'Sodium metabisulfite|Sodium metabisulphite', 'Metabisulfito de sodio|Metabisulfito sódico', 'Metabisolfito di sodio', 'Metabissulfito de sódio', 'Na2S2O5'],
  ['Zinc|Sulfate de zinc', 'Zinc sulfate|Zinc sulphate', 'Sulfato de zinc|Cinc', 'Solfato di zinco|Zinco', 'Sulfato de zinco', 'ZnSO4'],
  /* acides */
  ['Acide lactique 80 %|Acide lactique|Acide lactique 88 %', 'Lactic acid|Lactic acid 80 %|Lactic acid 88 %', 'Ácido láctico|Ácido láctico 80 %|Ácido láctico 88 %', 'Acido lattico|Acido lattico 80 %|Acido lattico 88 %', 'Ácido lático|Ácido lático 80 %|Ácido lático 88 %|Ácido láctico'],
  ['Acide phosphorique 75 %|Acide phosphorique|Acide phosphorique 85 %|Acide orthophosphorique', 'Phosphoric acid|Phosphoric acid 75 %|Phosphoric acid 85 %', 'Ácido fosfórico|Ácido fosfórico 75 %|Ácido fosfórico 85 %', 'Acido fosforico|Acido fosforico 75 %|Acido fosforico 85 %', 'Ácido fosfórico', 'H3PO4'],
  ['Acide citrique', 'Citric acid', 'Ácido cítrico', 'Acido citrico', 'Ácido cítrico'],
  ['Acide malique', 'Malic acid', 'Ácido málico', 'Acido malico', 'Ácido málico'],
  ['Acide tartrique', 'Tartaric acid', 'Ácido tartárico', 'Acido tartarico', 'Ácido tartárico'],
  ['Acide ascorbique|Vitamine C', 'Ascorbic acid|Vitamin C', 'Ácido ascórbico|Vitamina C', 'Acido ascorbico', 'Ácido ascórbico'],
  /* sucres */
  ['Sucre blanc|Sucre|Sucre de table|Saccharose|Sucre cristal', 'Table sugar|White sugar|Sugar|Sucrose|Granulated sugar|Beet sugar', 'Azúcar blanco|Azúcar|Azúcar de mesa|Azúcar común|Sacarosa', 'Zucchero bianco|Zucchero|Zucchero da tavola|Saccarosio', 'Açúcar branco|Açúcar|Açúcar de mesa|Sacarose'],
  ['Dextrose|Glucose|Sucre de maïs', 'Corn sugar|Dextrose monohydrate|Priming sugar', 'Dextrosa|Glucosa|Azúcar de maíz', 'Destrosio|Glucosio|Zucchero di mais', 'Glicose|Glucose|Açúcar de milho'],
  ['Lactose|Sucre de lait', 'Milk sugar', 'Lactosa|Azúcar de leche', 'Lattosio|Zucchero del latte', 'Lactose|Açúcar do leite'],
  ['Maltodextrine', 'Maltodextrin|Malto-dextrin|Malto-dextrine', 'Maltodextrina', 'Maltodestrina|Maltodestrine', 'Maltodextrina'],
  ['Sucre candi|Sucre candi blanc|Sucre candi clair|Sucre candi ambré|Sucre candi brun|Sucre candi foncé', 'Candi sugar|Belgian candi sugar|Candi sugar, clear|Candi sugar, amber|Candi sugar, dark|Candy sugar|Rock candy', 'Azúcar candi|Azúcar candi claro|Azúcar candi oscuro|Azúcar cande', 'Zucchero candito|Zucchero candito chiaro|Zucchero candito scuro|Zucchero candi', 'Açúcar candi|Açúcar cândi|Açúcar candi claro|Açúcar candi escuro'],
  ['Sirop de candi|Sirop de sucre candi', 'Candi syrup|Belgian candi syrup', 'Jarabe de candi|Sirope de candi', 'Sciroppo di zucchero candito|Sciroppo candito', 'Xarope de candi|Xarope de açúcar candi'],
  ['Cassonade blonde|Sucre roux clair|Vergeoise blonde', 'Light brown sugar|Brown sugar, light', 'Azúcar moreno claro', 'Zucchero bruno chiaro', 'Açúcar mascavado claro|Açúcar mascavo claro'],
  ['Cassonade brune|Cassonade|Sucre roux|Sucre brun|Vergeoise brune', 'Dark brown sugar|Brown sugar|Brown sugar, dark', 'Azúcar moreno|Azúcar moreno oscuro', 'Zucchero bruno|Zucchero bruno scuro', 'Açúcar mascavado|Açúcar mascavo|Açúcar mascavado escuro|Açúcar mascavo escuro'],
  ['Sucre de canne', 'Cane sugar', 'Azúcar de caña', 'Zucchero di canna', 'Açúcar de cana'],
  ['Sucre demerara|Demerara', 'Demerara sugar', 'Azúcar demerara', 'Zucchero demerara', 'Açúcar demerara'],
  ['Mélasse', 'Molasses|Treacle|Black treacle', 'Melaza', 'Melassa', 'Melaço'],
  ['Sucre inverti|Sirop de sucre inverti', 'Invert sugar|Invert sugar syrup', 'Azúcar invertido', 'Zucchero invertito', 'Açúcar invertido'],
  ['Golden syrup', 'Lyle’s golden syrup', '', '', ''],
  ['Miel|Miel de fleurs|Miel toutes fleurs', 'Honey|Clover honey|Wildflower honey|Orange blossom honey', 'Miel de abeja|Miel de flores', 'Miele|Miele millefiori', 'Mel'],
  ['Sirop d’érable', 'Maple syrup|Pure maple syrup', 'Jarabe de arce|Sirope de arce', 'Sciroppo d’acero', 'Xarope de ácer|Xarope de bordo'],
  ['Sirop d’agave', 'Agave syrup|Agave nectar', 'Jarabe de agave|Sirope de agave|Néctar de agave', 'Sciroppo d’agave', 'Xarope de agave|Néctar de agave'],
  /* clarifiants, enzymes, nutriments, divers */
  ['Irish moss|Mousse d’Irlande|Carragheen|Carraghénane', 'Carrageen|Carrageenan', 'Musgo irlandés|Musgo de Irlanda', 'Muschio irlandese|Muschio d’Irlanda', 'Musgo irlandês|Musgo da Irlanda'],
  ['Protafloc', 'Protafloc tablet', '', '', ''],
  ['Whirlfloc', 'Whirlfloc tablet|Whirlfloc T|Whirlfloc tab', 'Tableta de Whirlfloc|Pastilla de Whirlfloc', 'Compressa di Whirlfloc', 'Pastilha de Whirlfloc'],
  ['Gélatine', 'Gelatin|Gelatine|Gelatin finings', 'Gelatina', 'Gelatina', 'Gelatina'],
  ['Ichtyocolle|Colle de poisson', 'Isinglass', 'Cola de pescado|Ictiocola', 'Colla di pesce|Ittiocolla', 'Cola de peixe|Ictiocola'],
  ['Nutriment de levure|Nutriment pour levure|Nutriments', 'Yeast nutrient|Yeast nutrients', 'Nutriente de levadura|Nutriente para levadura', 'Nutriente per lievito|Nutrienti per lievito', 'Nutriente de levedura|Nutriente para levedura'],
  ['Servomyces', 'Servomyces yeast nutrient', '', '', ''],
  ['Amylase|Enzyme amylase|Alpha-amylase', 'Amylase enzyme|Alpha amylase enzyme|Fungal alpha amylase enzyme', 'Amilasa|Enzima amilasa|Alfa-amilasa', 'Amilasi|Enzima amilasi|Alfa-amilasi', 'Amilase|Enzima amilase|Alfa-amilase'],
  ['Balles de riz', 'Rice hulls|Rice husks', 'Cáscara de arroz|Cascarilla de arroz', 'Lolla di riso|Pula di riso', 'Casca de arroz'],
  ['Tanin|Tanin œnologique', 'Tannin|Wine tannin', 'Tanino', 'Tannino', 'Tanino'],
  ['Charbon actif', 'Activated charcoal|Activated carbon', 'Carbón activado|Carbón activo', 'Carbone attivo', 'Carvão ativado'],
  /* épices, herbes, agrumes, arômes */
  ['Coriandre (graines)|Coriandre', 'Coriander|Coriander seed', 'Cilantro en grano|Semillas de cilantro|Coriandro', 'Coriandolo|Semi di coriandolo', 'Coentro|Sementes de coentro'],
  ['Cannelle|Bâton de cannelle', 'Cinnamon|Cinnamon stick|Cinnamon powder', 'Canela|Canela en rama', 'Cannella|Stecca di cannella', 'Canela|Pau de canela'],
  ['Zeste d’orange amère|Écorce d’orange amère|Curaçao', 'Bitter orange peel|Orange peel, bitter|Bitter orange zest|Curacao orange peel', 'Piel de naranja amarga|Cáscara de naranja amarga|Corteza de naranja amarga', 'Scorza d’arancia amara|Buccia d’arancia amara', 'Casca de laranja amarga|Raspa de laranja amarga'],
  ['Zeste d’orange douce|Zeste d’orange|Écorce d’orange douce|Écorce d’orange', 'Sweet orange peel|Orange peel, sweet|Orange peel|Orange zest|Sweet orange zest', 'Piel de naranja dulce|Piel de naranja|Cáscara de naranja dulce|Cáscara de naranja|Ralladura de naranja', 'Scorza d’arancia dolce|Scorza d’arancia|Buccia d’arancia', 'Casca de laranja doce|Casca de laranja|Raspa de laranja'],
  ['Zeste de citron|Écorce de citron', 'Lemon peel|Lemon zest', 'Piel de limón|Cáscara de limón|Ralladura de limón', 'Scorza di limone|Buccia di limone', 'Casca de limão siciliano|Raspa de limão siciliano'],
  ['Zeste de citron vert|Écorce de citron vert', 'Lime peel|Lime zest', 'Piel de lima|Cáscara de lima|Ralladura de lima', 'Scorza di lime|Buccia di lime', 'Casca de lima|Raspa de lima'],
  ['Zeste de pamplemousse|Écorce de pamplemousse', 'Grapefruit peel|Grapefruit zest', 'Piel de pomelo|Cáscara de pomelo|Ralladura de pomelo', 'Scorza di pompelmo|Buccia di pompelmo', 'Casca de toranja|Raspa de toranja'],
  ['Zeste yuzu|Zeste de yuzu|Écorce de yuzu', 'Yuzu peel|Yuzu zest', 'Piel de yuzu|Cáscara de yuzu|Ralladura de yuzu', 'Scorza di yuzu|Buccia di yuzu', 'Casca de yuzu|Raspa de yuzu'],
  ['Poivre de sansho|Sansho|Poivre sansho', 'Sansho pepper|Japanese pepper', 'Pimienta sansho|Pimienta de sansho', 'Pepe sansho|Pepe di sansho', 'Pimenta sansho|Pimenta de sansho'],
  ['Poivre noir|Poivre|Poivre noir en grains', 'Black pepper|Black peppercorn|Peppercorn', 'Pimienta negra|Pimienta', 'Pepe nero|Pepe', 'Pimenta preta|Pimenta-do-reino'],
  ['Piment chipotle|Chipotle', 'Chipotle pepper|Chipotle chili|Chipotle chile', 'Chile chipotle', 'Peperoncino chipotle', 'Pimenta chipotle|Malagueta chipotle'],
  ['Piment habanero|Habanero', 'Habanero pepper|Habenero pepper|Habanero chili', 'Chile habanero', 'Peperoncino habanero', 'Pimenta habanero|Malagueta habanero'],
  ['Thym', 'Thyme', 'Tomillo', 'Timo', 'Tomilho'],
  ['Romarin', 'Rosemary', 'Romero', 'Rosmarino', 'Alecrim'],
  ['Sauge', 'Sage', 'Salvia', 'Salvia', 'Sálvia'],
  ['Persil', 'Parsley', 'Perejil', 'Prezzemolo', 'Salsa|Salsinha'],
  ['Menthe', 'Mint', 'Menta', 'Menta', 'Menta|Hortelã'],
  ['Gingembre|Racine de gingembre', 'Ginger|Ginger root', 'Jengibre|Raíz de jengibre', 'Zenzero|Radice di zenzero', 'Gengibre|Raiz de gengibre'],
  ['Cardamome', 'Cardamom|Cardamom pod', 'Cardamomo', 'Cardamomo', 'Cardamomo'],
  ['Clou de girofle|Girofle', 'Clove', 'Clavo|Clavo de olor', 'Chiodo di garofano', 'Cravo|Cravinho|Cravo-da-índia'],
  ['Noix de muscade|Muscade', 'Nutmeg', 'Nuez moscada', 'Noce moscata', 'Noz-moscada'],
  ['Piment de la Jamaïque|Quatre-épices de Jamaïque', 'Allspice', 'Pimienta de Jamaica', 'Pimento|Pepe della Giamaica', 'Pimenta-da-jamaica'],
  ['Graine de paradis|Maniguette', 'Grains of paradise|Paradise seed', 'Grano del paraíso|Granos del paraíso', 'Grani del paradiso', 'Grão-do-paraíso|Grãos do paraíso'],
  ['Anis étoilé|Badiane', 'Star anise', 'Anís estrellado', 'Anice stellato', 'Anis-estrelado'],
  ['Carvi|Cumin des prés', 'Caraway|Caraway seed', 'Alcaravea', 'Carvi|Cumino dei prati', 'Alcaravia'],
  ['Baies de genièvre|Genièvre', 'Juniper berry|Juniper berries|Juniper', 'Bayas de enebro|Enebro', 'Bacche di ginepro|Ginepro', 'Bagas de zimbro|Zimbro'],
  ['Réglisse|Racine de réglisse|Bâton de réglisse', 'Licorice root|Licorice|Liquorice|Liquorice root', 'Regaliz|Raíz de regaliz', 'Liquirizia|Radice di liquirizia', 'Alcaçuz|Raiz de alcaçuz'],
  ['Camomille|Fleurs de camomille', 'Chamomile|Chamomile flower|Camomile', 'Manzanilla|Flores de manzanilla', 'Camomilla|Fiori di camomilla', 'Camomila|Flores de camomila'],
  ['Hibiscus|Fleurs d’hibiscus', 'Hibiscus flower', 'Hibisco|Flor de Jamaica|Flores de hibisco', 'Ibisco|Karkadè|Fiori di ibisco', 'Hibisco|Flores de hibisco'],
  ['Gousse de vanille|Vanille', 'Vanilla bean|Vanilla|Vanilla pod', 'Vaina de vainilla|Vainilla', 'Bacca di vaniglia|Vaniglia', 'Fava de baunilha|Baunilha|Vagem de baunilha'],
  ['Éclats de cacao|Éclats de fèves de cacao|Grué de cacao', 'Cacao nib|Cocoa nib', 'Nibs de cacao', 'Granella di cacao|Fave di cacao', 'Nibs de cacau'],
  ['Café|Grains de café', 'Coffee|Coffee bean', 'Café|Granos de café', 'Caffè|Chicchi di caffè', 'Café|Grãos de café'],
  ['Noix de coco|Coco', 'Coconut', 'Coco', 'Cocco|Noce di cocco', 'Coco'],
  ['Bourgeons d’épicéa|Pousses d’épicéa', 'Spruce tip', 'Brotes de abeto', 'Germogli di abete|Gemme di abete', 'Brotos de abeto|Rebentos de abeto'],
  ['Copeaux de chêne|Copeaux de chêne américain|Copeaux de chêne français', 'Oak chip|American oak chip|French oak chip', 'Virutas de roble', 'Trucioli di rovere|Chips di rovere', 'Lascas de carvalho']
];
/* mots sans importance pour la correspondance : articles, forme et état (même ingrédient) */
const INGT_VIDE = new Set(
  (
    'de du des d la le les l un une et en au aux ' +
    'of the a in ground whole crushed cracked fresh freshly dried powder powdered stick seed crystal tablet indian moroccan madagascar ' +
    'moulu moulue entier entiere frai fraiche sec seche sechee poudre concasse concassee ecrase ecrasee graine ' +
    'el los del y molido molida entero entera fresco fresca seco seca polvo semilla triturado triturada ' +
    'il lo gli di della dello dei degli da macinato macinata intero intera secco secca polvere semi ' +
    'o os as do dos das moido moida inteiro inteira po semente triturada'
  ).split(' ')
);
/* clé d'un nom : mots utiles, sans accents ni pluriel en « s », dans l'ordre alphabétique */
const ingKey = s =>
  [
    ...new Set(
      String(s || '')
        .replace(/œ/gi, 'oe')
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .toLowerCase()
        .split(/[^a-z0-9]+/)
        .map(w => (w.length > 3 ? w.replace(/s$/, '') : w))
        .filter(w => w && !INGT_VIDE.has(w))
    )
  ]
    .sort()
    .join(' ');
/* clé → [ligne de la table, rang du synonyme dans la ligne] */
const INGT_IDX = new Map();
INGT.forEach((l, i) =>
  l
    .join('|')
    .split('|')
    .forEach((n, r) => {
      const k = ingKey(n);
      if (k && !INGT_IDX.has(k)) INGT_IDX.set(k, [i, r]);
    })
);
/* nom → [ligne, rang] : nom entier, sinon sans sa parenthèse finale, sinon le contenu de celle-ci (« Milk Sugar (Lactose) ») */
function ingConcept(name) {
  const s = String(name || '').trim(),
    p = s.indexOf('(');
  return (
    INGT_IDX.get(ingKey(s)) ||
    (p > 0 && (INGT_IDX.get(ingKey(s.slice(0, p))) || INGT_IDX.get(ingKey(s.slice(p))))) ||
    null
  );
}
/* ingrédient de la base désigné par ce nom dans une autre langue (ou un synonyme) ; plusieurs possibles : le premier de la ligne */
function bxTrad(name) {
  const c = ingConcept(name);
  if (!c) return null;
  let best = null,
    br = Infinity;
  const q = ingKey(name);
  for (const x of S.ings || []) {
    if (ingKey(x.name) === q) return x;
    const k = ingConcept(x.name);
    if (k && k[0] === c[0] && k[1] < br) {
      best = x;
      br = k[1];
    }
  }
  /* fiche plus précise écrite telle quelle dans le nom : « Milk Sugar (Lactose Bio) » → « Lactose Bio » plutôt que « Lactose » */
  const m = best && bxMatch('ings', name),
    w = m && ingKey(m.name).split(' ');
  return m && ingKey(best.name).split(' ').every(x => w.includes(x)) ? m : best;
}
/* nom d'une ligne de recette importée → nom de la base, ou null ; la parenthèse finale est retirée si elle ne fait que répéter
   l'ingrédient (« Epsom Salt (MgSO4) »), gardée sinon (« Cinnamon sticks (keg) » → « Cannelle (keg) ») */
function ingLink(n) {
  if (!n || find('ings', n)) return null;
  const b = bxIngBase(n),
    d = find('ings', b) || (find('conso', b) ? null : bxTrad(n));
  return d ? ingNomLie(d, n) : null;
}
function ingNomLie(d, n) {
  const suf = n.slice(bxIngBase(n).length),
    c = suf && ingConcept(suf.replace(/^\s*\(|\)\s*$/g, '')),
    k = c && ingConcept(d.name);
  return d.name + ((k && k[0] === c[0]) || (suf && ingKey(suf) === ingKey(d.name)) ? '' : suf);
}
