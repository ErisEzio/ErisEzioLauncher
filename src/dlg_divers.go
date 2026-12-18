package main

// Bibliothèque de jeux, relance d'une fenêtre, grille avec aperçu.

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

// ---------- bibliothèque ----------

const (
	idbListe = iota + 10
	idbChoisir
	idbAjouter
	idbRetirer
	idbFermer
)

// Renvoie la ROM choisie et son émulateur ("" si rien).
func dlgBibliotheque() (string, string) {
	d := &dialogue{titre: T("biblio"), largeur: 480, hauteur: 520}
	x, w := 16, 448
	d.cartes = []carte{{x: x, y: 38, w: w, h: 400, titre: T("biblioJeux"), couleur: cDiscret}}
	var lb uintptr
	var jeux []jeuBiblio
	choixRom, choixEmu := "", ""
	charger := func() {
		jeux = nil
		for _, j := range lireBiblio() {
			if existe(j.Rom) {
				jeux = append(jeux, j)
			}
		}
		envoyer(lb, lbResetCont, 0, 0)
		for _, j := range jeux {
			envoyer(lb, lbAddString, 0, u16s(infoRom(j.Rom).titre))
		}
		if len(jeux) > 0 {
			envoyer(lb, lbSetCurSel, 0, 0)
		}
	}
	d.mesure = func(m *measureItem) { m.itemHeight = uint32(px(46)) }
	d.dessin = func(di *drawItem) bool {
		if di.CtlType != 2 { // ODT_LISTBOX
			return false
		}
		if int32(di.itemID) < 0 || int(di.itemID) >= len(jeux) {
			remplir(di.hDC, di.rcItem, cCarte)
			if len(jeux) == 0 && di.itemID == 0 {
				pSetBkMode.Call(di.hDC, 1)
				ecrire(di.hDC, T("biblioVide"), di.rcItem, fNormal, cDiscret, dtSingleLine|dtVCenter|dtCenter|dtEndEllipsis)
			}
			return true
		}
		j := jeux[di.itemID]
		info := infoRom(j.Rom)
		r := di.rcItem
		fond := cCarte
		if di.itemState&odsSelected != 0 {
			fond = cActifClair
		}
		remplir(di.hDC, r, fond)
		pSetBkMode.Call(di.hDC, 1)
		// Coordonnées logiques relatives à l'élément.
		yl := int(float64(r.Top)/echelle + 0.5)
		dessinerIcone(di.hDC, info, 6, yl+5, 36)
		ecrire(di.hDC, info.titre, RECT{r.Left + px(50), r.Top + px(4), r.Right - px(6), r.Top + px(24)}, fNormal, cTexte, dtSingleLine|dtVCenter|dtEndEllipsis)
		sous := profils[j.Emu].nom + "  ·  " + filepath.Base(j.Rom)
		ecrire(di.hDC, sous, RECT{r.Left + px(50), r.Top + px(24), r.Right - px(6), r.Bottom - px(4)}, fPetit, cDiscret, dtSingleLine|dtVCenter|dtEndEllipsis)
		return true
	}
	choisir := func() {
		if i := int(envoyer(lb, lbGetCurSel, 0, 0)); i >= 0 && i < len(jeux) {
			choixRom, choixEmu = jeux[i].Rom, jeux[i].Emu
			d.fermer(1)
		}
	}
	d.commande = func(id, code int, ctl uintptr) {
		switch {
		case id == idbListe && code == lbnDblClk:
			choisir()
		case code != bnClicked:
		case id == idbChoisir:
			choisir()
		case id == idbAjouter:
			if p := ouvrirFichier(T("choisirRom"), T("fRoms")+"\x00*.nds;*.srl;*.dsi;*.gba;*.gb;*.gbc;*.3ds;*.cci;*.cxi;*.cia;*.zip;*.7z\x00"+T("fTous")+"\x00*.*\x00\x00"); p != "" {
				noterJeu(p, emulateurPourRom(p, variante))
				charger()
			}
		case id == idbRetirer:
			if i := int(envoyer(lb, lbGetCurSel, 0, 0)); i >= 0 && i < len(jeux) {
				retirerJeu(jeux[i].Rom)
				charger()
			}
		case id == idbFermer:
			d.fermer(0)
		}
	}
	d.ouvrir(func() {
		lb = d.ctl("LISTBOX", "", wsTabStop|wsVScroll|0x0001|0x0100|0x0010|0x0040 /* NOTIFY|NOINTEGRALHEIGHT|OWNERDRAWFIXED|HASSTRINGS */, wsExClient, idbListe, x+12, 64, w-24, 362)
		lb4 := (w - 24) / 4
		d.bouton(T("biblioChoisir"), idbChoisir, boutonPrincipal, x, 450, lb4+18, 40)
		d.bouton(T("biblioAjouter"), idbAjouter, boutonNormal, x+lb4+26, 450, lb4+6, 40)
		d.bouton(T("savRetirer"), idbRetirer, boutonNormal, x+2*lb4+40, 450, lb4, 40)
		d.bouton(T("fermer"), idbFermer, boutonNormal, x+3*lb4+48, 450, w-(3*lb4+48), 40)
		charger()
		if len(jeux) == 0 {
			envoyer(lb, lbAddString, 0, u16s(T("biblioVide")))
		}
		pSetFocusW.Call(lb)
	})
	return choixRom, choixEmu
}

// ---------- relancer une fenêtre ----------

const (
	idrListe = iota + 10
	idrRelancer
	idrOrdre
	idrFermer
)

// Renvoie 0 = rien, 1 = relancer la fenêtre *k, 2 = remettre en ordre.
func dlgRelancer(s *sessionSauvee, k *int) int {
	d := &dialogue{titre: T("relancerT"), largeur: 460, hauteur: 520}
	x, w := 16, 428
	d.cartes = []carte{
		{x: x, y: 38, w: w, h: 74, titre: T("relancerInfoT"), couleur: cActifTexte},
		{x: x, y: 122, w: w, h: 320, titre: T("relancerListe", profils[s.Emu].nom), couleur: cDiscret},
	}
	d.peindre = func(dc uintptr) {
		ecrire(dc, T("relancerInfo"), rect(x+12, 60, w-24, 46), fPetit, cTexte, dtWordBreak)
	}
	var lb uintptr
	d.commande = func(id, code int, ctl uintptr) {
		switch {
		case id == idrListe && code == lbnDblClk, id == idrRelancer && code == bnClicked:
			if i := int(envoyer(lb, lbGetCurSel, 0, 0)); i >= 0 && i < len(s.Fenetres) {
				*k = i
				d.fermer(1)
			}
		case id == idrOrdre && code == bnClicked:
			d.fermer(2)
		case id == idrFermer && code == bnClicked:
			d.fermer(0)
		}
	}
	return d.ouvrir(func() {
		lb = d.ctl("LISTBOX", "", wsTabStop|wsVScroll|0x0001|0x0100, wsExClient, idrListe, x+12, 148, w-24, 282)
		premiere := -1
		for i, f := range s.Fenetres {
			etat := T("fOuverte")
			if !f.vivante() {
				etat = T("fFermee")
				if premiere < 0 {
					premiere = i
				}
			}
			heure := "—"
			if !f.Horloge.IsZero() {
				heure = f.Horloge.Add(time.Since(f.Lancee)).Format("02/01 15:04:05")
			}
			envoyer(lb, lbAddString, 0, u16s(fmt.Sprintf("%s %d   ·   %s   ·   %s", T("fenetre"), i+1, heure, etat)))
		}
		if premiere < 0 {
			premiere = 0
		}
		envoyer(lb, lbSetCurSel, uintptr(premiere), 0)
		l3 := (w - 16) / 3
		d.bouton(T("relancerBtn"), idrRelancer, boutonPrincipal, x, 456, l3, 40)
		d.bouton(T("ordreBtn"), idrOrdre, boutonNormal, x+l3+8, 456, l3, 40)
		d.bouton(T("fermer"), idrFermer, boutonNormal, x+2*l3+16, 456, w-2*l3-16, 40)
		pSetFocusW.Call(lb)
	})
}

// ---------- grille : aperçu, zone de l'écran, alignement, marge, sens ----------

const (
	idgAlign = iota + 10
	idgMarge
	idgMoins
	idgPlus
	idgOrdre
	idgTout
	idgOK
	idgAnnuler
)

func dlgGrille() {
	ini := lireIni()
	o := lireOptGrille(ini)
	ecr := choisirEcran(ecranChoisi())
	mon, trav := ecr.RcMonitor, ecr.RcWork
	n, l, _ := depuisChamps()
	dec := decalageCoche()
	w0, h0, pas := estimationFenetre()

	d := &dialogue{titre: T("grilleT"), largeur: 460, hauteur: 560}
	x, w := 16, 428
	demi := (w - 8) / 2
	ap := RECT{int32(x + 12), 64, int32(x + w - 12), 64 + 240} // zone d'aperçu (logique)
	// Échelle : l'écran entier tient dans l'aperçu.
	mw, mh := float64(mon.Right-mon.Left), float64(mon.Bottom-mon.Top)
	k := float64(ap.Right-ap.Left) / mw
	if k2 := float64(ap.Bottom-ap.Top) / mh; k2 < k {
		k = k2
	}
	ox := float64(ap.Left) + (float64(ap.Right-ap.Left)-mw*k)/2
	oy := float64(ap.Top) + (float64(ap.Bottom-ap.Top)-mh*k)/2
	versApercu := func(r RECT) RECT {
		return RECT{
			int32(ox + float64(r.Left-mon.Left)*k), int32(oy + float64(r.Top-mon.Top)*k),
			int32(ox + float64(r.Right-mon.Left)*k), int32(oy + float64(r.Bottom-mon.Top)*k),
		}
	}
	tw, th := float64(trav.Right-trav.Left), float64(trav.Bottom-trav.Top)
	versZone := func(xl, yl int) (float64, float64) {
		fx := (float64(xl)-ox)/k + float64(mon.Left-trav.Left)
		fy := (float64(yl)-oy)/k + float64(mon.Top-trav.Top)
		cl := func(v float64) float64 {
			if v < 0 {
				return 0
			}
			if v > 1 {
				return 1
			}
			return v
		}
		return cl(fx / tw), cl(fy / th)
	}
	glisse := false
	var gx, gy float64
	var cbAlign, edMarge, cbOrdre uintptr

	d.cartes = []carte{
		{x: x, y: 38, w: w, h: 296, titre: T("grilleApercu"), couleur: cDiscret},
		{x: x, y: 344, w: demi, h: 62, titre: T("grilleAlign"), couleur: cDiscret},
		{x: x + demi + 8, y: 344, w: demi, h: 62, titre: T("grilleMarge"), couleur: cDiscret},
		{x: x, y: 416, w: w, h: 62, titre: T("grilleOrdre"), couleur: cDiscret},
	}
	lireChamps := func() {
		if cbAlign != 0 {
			o.align = maxi(0, selection(cbAlign))
			o.inverse = selection(cbOrdre) == 1
			if v, err := strconv.Atoi(strings.TrimSpace(texteDe(edMarge))); err == nil && v >= 0 && v <= 500 {
				o.marge = v
			}
		}
	}
	d.peindre = func(dc uintptr) {
		lireChamps()
		lp := func(r RECT) RECT { return RECT{px(int(r.Left)), px(int(r.Top)), px(int(r.Right)), px(int(r.Bottom))} }
		am := versApercu(mon)
		remplir(dc, lp(am), melanger(cTexte, cCarte, 0.82))
		zr := zoneGrille(trav, o)
		g := calculerGrille(n, l, w0, h0, zr, pas, o, dec)
		for i := 0; i < n; i++ {
			fx, fy := g.position(i)
			r := lp(versApercu(RECT{fx, fy, fx + g.W, fy + g.H}))
			arrondi(dc, r, cCarte, cCarteBord, 1, 2)
			if r.Right-r.Left > px(14) {
				ecrire(dc, strconv.Itoa(i+1), RECT{r.Left, r.Top, r.Right, r.Top + (r.Bottom-r.Top)/3}, fMini, cDiscret, dtCenter|dtVCenter|dtSingleLine)
			}
		}
		z := lp(versApercu(zoneGrille(trav, optGrille{zone: o.zone})))
		pen, _, _ := pCreatePen.Call(2 /* PS_DOT */, 1, cActif)
		vp, _, _ := pSelectObject.Call(dc, pen)
		nul, _, _ := pGetStockObject.Call(5) // NULL_BRUSH
		vb, _, _ := pSelectObject.Call(dc, nul)
		pRectangle.Call(dc, uintptr(z.Left), uintptr(z.Top), uintptr(z.Right), uintptr(z.Bottom))
		pSelectObject.Call(dc, vp)
		pSelectObject.Call(dc, vb)
		pDeleteObject.Call(pen)
		ecrire(dc, T("grilleAide"), rect(x+12, 306, w-24, 22), fPetit, cDiscret, dtSingleLine|dtVCenter|dtCenter|dtEndEllipsis)
	}
	d.souris = func(m uint32, xl, yl int) {
		dans := xl >= int(ap.Left) && xl < int(ap.Right) && yl >= int(ap.Top) && yl < int(ap.Bottom)
		switch m {
		case wmLButDown:
			if dans {
				glisse = true
				gx, gy = versZone(xl, yl)
				pSetCapture.Call(d.hwnd)
			}
		case wmMouseMove, wmLButUp:
			if !glisse {
				return
			}
			fx, fy := versZone(xl, yl)
			x0, x1, y0, y1 := gx, fx, gy, fy
			if x1 < x0 {
				x0, x1 = x1, x0
			}
			if y1 < y0 {
				y0, y1 = y1, y0
			}
			if x1-x0 > 0.05 && y1-y0 > 0.05 {
				o.zone = [4]float64{x0, y0, x1 - x0, y1 - y0}
			}
			if m == wmLButUp {
				glisse = false
				pReleaseCapture.Call()
			}
			redessinerDlg(d)
		}
	}
	d.commande = func(id, code int, ctl uintptr) {
		switch {
		case (id == idgAlign || id == idgOrdre) && code == cbnSelChange, id == idgMarge && code == 0x0300:
			redessinerDlg(d)
		case code != bnClicked:
		case id == idgMoins, id == idgPlus:
			v, _ := strconv.Atoi(strings.TrimSpace(texteDe(edMarge)))
			if id == idgMoins {
				v -= 5
			} else {
				v += 5
			}
			if v < 0 {
				v = 0
			}
			if v > 500 {
				v = 500
			}
			pSetWindowTextW.Call(edMarge, u16s(strconv.Itoa(v)))
		case id == idgTout:
			o.zone = [4]float64{0, 0, 1, 1}
		case id == idgOK:
			lireChamps()
			ini := lireIni()
			ecrireOptGrille(ini, o)
			ecrireIni(ini)
			d.fermer(1)
		case id == idgAnnuler:
			d.fermer(0)
		}
	}
	d.ouvrir(func() {
		cbAlign = d.liste(idgAlign, []string{T("aHautGauche"), T("aCentreHaut"), T("aCentre")}, o.align, x+12, 370, demi-24)
		edMarge = d.ctl("EDIT", strconv.Itoa(o.marge), esNumber|esAutoHScroll|wsTabStop, wsExClient, idgMarge, x+demi+20, 370, demi-24-60, 26)
		bornesNombres[edMarge] = [2]int{0, 500}
		d.bouton("−", idgMoins, boutonNormal, x+w-12-56, 369, 26, 28)
		d.bouton("+", idgPlus, boutonNormal, x+w-12-28, 369, 26, 28)
		cbOrdre = d.liste(idgOrdre, []string{T("oGaucheDroite"), T("oDroiteGauche")}, map[bool]int{false: 0, true: 1}[o.inverse], x+12, 442, demi-24)
		d.bouton(T("grilleTout"), idgTout, boutonNormal, x+demi+20, 440, demi-24, 30)
		d.bouton(T("ok"), idgOK, boutonPrincipal, x, 498, demi, 40)
		d.bouton(T("annuler"), idgAnnuler, boutonNormal, x+demi+8, 498, demi, 40)
	})
}

var (
	pGetStockObject = gdi32.NewProc("GetStockObject")
	pRectangle      = gdi32.NewProc("Rectangle")
)

// Taille d'une fenêtre pour l'aperçu : dernière mesure, sinon estimation.
func estimationFenetre() (int32, int32, int32) {
	var w, h, p int32
	if c, _ := fmt.Sscanf(glob["mesure_"+variante], "%dx%dx%d", &w, &h, &p); c == 3 && w > 0 && h > 0 {
		return w, h, p
	}
	k := dpiEchelle
	switch {
	case emu.totalW > 0:
		f := facteurDS()
		if f == 0 {
			f = 1
		}
		w = int32(emu.totalW*f*k) + int32(16*k)
		h = int32(emu.totalH*f*k) + int32(52*k)
		p = int32(32*k) + int32(20*k) + int32(emu.hautH*f*k)
	case emu.cleIni == "mGBA":
		t := float64(tailleMgba(lireIni()))
		w, h = int32(240*t*k)+int32(16*k), int32(160*t*k)+int32(78*k)
	default:
		w, h = int32(480*k), int32(380*k)
	}
	return w, h, p
}

var _ = unsafe.Pointer(nil)
