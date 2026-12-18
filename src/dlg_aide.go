package main

// Fenêtre de bienvenue (premier lancement) et guide en images.

import (
	"path/filepath"
	"strconv"
)

const urlGuidePDF = "https://github.com/ErisEzio/ErisEzioLauncher/blob/main/docs/Guide_Launcher_Bot_Peche.pdf"

var liensTelechargement = []struct{ nom, url string }{
	{"RunAsDate", "https://www.nirsoft.net/utils/run_as_date.html"},
	{"melonDS", "https://melonds.kuribo64.net/downloads.php"},
	{"DeSmuME", "https://desmume.org/download/"},
	{"mGBA", "https://mgba.io/downloads.html"},
	{"VBA-M", "https://visualboyadvance-m.org/"},
	{"Azahar", "https://azahar-emu.org/"},
}

func ouvrirGuidePDF() {
	for _, p := range []string{
		filepath.Join(dossierExe(), "Guide_Launcher_Bot_Peche.pdf"),
		filepath.Join(dossierExe(), "docs", "Guide_Launcher_Bot_Peche.pdf"),
	} {
		if existe(p) {
			ouvrir(p)
			return
		}
	}
	ouvrir(urlGuidePDF)
}

const (
	idwGuide = iota + 10
	idwPDF
	idwNePlus
	idwGo
	idwLien // + indice
)

func dlgBienvenue() {
	d := &dialogue{titre: T("bienvenueT"), largeur: 560, hauteur: 530}
	x, w := 16, 528
	d.cartes = []carte{
		{x: x, y: 38, w: w, h: 70, entete: true, active: true},
		{x: x, y: 118, w: w, h: 132, titre: T("bienvenueEtapes"), couleur: cActifTexte},
		{x: x, y: 260, w: w, h: 72, titre: T("bienvenueAide"), couleur: cDiscret},
		{x: x, y: 342, w: w, h: 110, titre: T("bienvenueTelech"), couleur: cDiscret},
	}
	d.peindre = func(dc uintptr) {
		if icone44 != 0 {
			pDrawIconEx.Call(dc, uintptr(px(x+12)), uintptr(px(51)), icone44, uintptr(px(44)), uintptr(px(44)), 0, 0, 3)
		}
		ecrire(dc, T("bienvenue"), rect(x+68, 48, w-80, 26), fTitre, cTexte, dtSingleLine|dtVCenter|dtEndEllipsis)
		ecrire(dc, T("bienvenueSous"), rect(x+68, 74, w-80, 22), fPetit, cDiscret, dtSingleLine|dtVCenter|dtEndEllipsis)
		ecrire(dc, T("revoirAide"), rect(x, 462, w, 22), fPetit, cDiscret, dtSingleLine|dtVCenter|dtCenter|dtEndEllipsis)
		for i := 0; i < 3; i++ {
			y := 142 + i*34
			arrondi(dc, rect(x+12, y, 26, 26), cActif, cActif, 1, 26)
			ecrire(dc, strconv.Itoa(i+1), rect(x+12, y, 26, 26), fMini, rgb(255, 255, 255), dtCenter|dtVCenter|dtSingleLine)
			ecrire(dc, T("etape"+strconv.Itoa(i+1)), rect(x+46, y, w-58, 26), fNormal, cTexte, dtSingleLine|dtVCenter|dtEndEllipsis)
		}
	}
	d.commande = func(id, code int, ctl uintptr) {
		if code != bnClicked {
			return
		}
		switch {
		case id == idwGuide:
			dlgGuide()
		case id == idwPDF:
			ouvrirGuidePDF()
		case id == idwGo:
			d.fermer(1)
		case id >= idwLien && id < idwLien+len(liensTelechargement):
			ouvrir(liensTelechargement[id-idwLien].url)
		}
	}
	d.ouvrir(func() {
		demi := (w - 24 - 8) / 2
		d.bouton(T("voirGuide"), idwGuide, boutonPrincipal, x+12, 284, demi, 36)
		d.bouton(T("guidePDF"), idwPDF, boutonNormal, x+12+demi+8, 284, demi, 36)
		l3 := (w - 24 - 16) / 3
		for i, l := range liensTelechargement {
			d.bouton(l.nom, idwLien+i, boutonNormal, x+12+(i%3)*(l3+8), 366+(i/3)*38, l3, 32)
		}
		b := d.bouton(T("cestParti"), idwGo, boutonPrincipal, x, 488, w, 36)
		pSetFocusW.Call(b)
	})
	glob["bienvenue"] = "1"
	ecrireReglagesGlobaux()
}

// ---------- guide en images ----------

const nbPagesGuide = 8

const (
	idgPrec = iota + 10
	idgSuiv
	idgPDF2
	idgBienv
)

func dlgGuide() {
	d := &dialogue{titre: T("guideT"), largeur: 520, hauteur: 520}
	page := 0
	var btPrec, btSuiv uintptr
	d.peindre = func(dc uintptr) {
		arrondi(dc, rect(16, 38, 488, 412), cCarte, cCarteBord, 1, 10)
		arrondi(dc, rect(30, 52, 34, 34), cActif, cActif, 1, 34)
		ecrire(dc, strconv.Itoa(page+1), rect(30, 52, 34, 34), fGros, rgb(255, 255, 255), dtCenter|dtVCenter|dtSingleLine)
		ecrire(dc, T("g"+strconv.Itoa(page+1)+"t"), rect(74, 52, 420, 34), fTitre, cTexte, dtSingleLine|dtVCenter|dtEndEllipsis)
		dessinerPageGuide(dc, page, 32, 98, 456, 236)
		ecrire(dc, T("g"+strconv.Itoa(page+1)+"x"), rect(32, 342, 456, 84), fNormal, cTexte, dtWordBreak)
		// Points de pagination façon DS.
		for i := 0; i < nbPagesGuide; i++ {
			c := cCarteBord
			if i == page {
				c = cActif
			}
			arrondi(dc, rect(260-nbPagesGuide*9+i*18, 432, 10, 10), c, c, 1, 10)
		}
	}
	maj := func() {
		pEnableWindow.Call(btPrec, boolPtr(page > 0))
		if page == nbPagesGuide-1 {
			pSetWindowTextW.Call(btSuiv, u16s(T("terminer")))
		} else {
			pSetWindowTextW.Call(btSuiv, u16s(T("suivant")+"  ›"))
		}
		redessinerDlg(d)
	}
	d.commande = func(id, code int, ctl uintptr) {
		if code != bnClicked {
			return
		}
		switch id {
		case idgPrec:
			if page > 0 {
				page--
				son("page")
			}
		case idgSuiv:
			if page == nbPagesGuide-1 {
				d.fermer(1)
				return
			}
			page++
			son("page")
		case idgPDF2:
			ouvrirGuidePDF()
		case idgBienv:
			d.fermer(0)
			return
		}
		maj()
	}
	d.ouvrir(func() {
		btPrec = d.bouton("‹  "+T("precedent"), idgPrec, boutonNormal, 16, 466, 110, 40)
		d.bouton(T("guidePDF"), idgPDF2, boutonNormal, 200, 466, 120, 40)
		btSuiv = d.bouton("", idgSuiv, boutonPrincipal, 394, 466, 110, 40)
		maj()
		pSetFocusW.Call(btSuiv)
	})
}

// Illustrations dessinées (dans la langue de l'interface, au thème courant).
func dessinerPageGuide(dc uintptr, page, x, y, w, h int) {
	fausseCarte := func(cx, cy, cw, ch int, titre, texte string, active bool) {
		r := rect(cx, cy, cw, ch)
		if active {
			arrondi(dc, RECT{r.Left - px(2), r.Top - px(2), r.Right + px(2), r.Bottom + px(2)}, cActifClair, cActifClair, 1, 12)
			arrondi(dc, r, cCarte, cActif, 2, 10)
		} else {
			arrondi(dc, r, cCarte, cCarteBord, 1, 10)
		}
		ecrire(dc, titre, rect(cx+10, cy+5, cw-20, 16), fMini, cDiscret, dtSingleLine|dtVCenter|dtEndEllipsis)
		ecrire(dc, texte, rect(cx+10, cy+22, cw-20, 24), fNormal, cTexte, dtSingleLine|dtVCenter|dtEndEllipsis)
	}
	fleche := func(x1, y1, x2, y2 int) {
		pen, _, _ := pCreatePen.Call(0, uintptr(px(3)), cRose)
		vp, _, _ := pSelectObject.Call(dc, pen)
		pMoveToEx.Call(dc, uintptr(px(x1)), uintptr(px(y1)), 0)
		pLineTo.Call(dc, uintptr(px(x2)), uintptr(px(y2)))
		// pointe
		dx, dy := x2-x1, y2-y1
		n := abs(dx) + abs(dy)
		if n == 0 {
			n = 1
		}
		ux, uy := dx*10/n, dy*10/n
		pMoveToEx.Call(dc, uintptr(px(x2)), uintptr(px(y2)), 0)
		pLineTo.Call(dc, uintptr(px(x2-ux-uy)), uintptr(px(y2-uy+ux)))
		pMoveToEx.Call(dc, uintptr(px(x2)), uintptr(px(y2)), 0)
		pLineTo.Call(dc, uintptr(px(x2-ux+uy)), uintptr(px(y2-uy-ux)))
		pSelectObject.Call(dc, vp)
		pDeleteObject.Call(pen)
	}
	miniFen := func(fx, fy, fw, fh int, texte string, devant bool) {
		bord := cCarteBord
		if devant {
			bord = cActif
		}
		arrondi(dc, rect(fx, fy, fw, fh), cCarte, bord, 1, 4)
		remplir(dc, rect(fx+1, fy+1, fw-2, 8), cBarre)
		if texte != "" {
			ecrire(dc, texte, rect(fx, fy+9, fw, fh/2-4), fMini, cTexte, dtCenter|dtVCenter|dtSingleLine)
		}
	}
	cx := x + w/2
	switch page {
	case 0: // émulateur et écran
		fausseCarte(x+20, y+40, 196, 52, T("emu"), "melonDS  ▾", true)
		fausseCarte(x+w-216, y+40, 196, 52, T("ecran"), T("auto")+"  ▾", false)
		for i, n := range []string{"melonDS", "DeSmuME", "mGBA", "VisualBoyAdvance", "Azahar"} {
			c := cTexte
			if i == 0 {
				c = cActifTexte
			}
			ecrire(dc, n, rect(x+40, y+104+i*24, 180, 22), fNormal, c, dtSingleLine|dtVCenter)
		}
		fleche(x+250, y+150, x+226, y+112)
	case 1: // jeu
		fausseCarte(x+20, y+130, w-40, 56, T("rom"), "Pokémon Platine", true)
		arrondi(dc, rect(cx-60, y+10, 120, 70), cBouton, cCarteBord, 1, 8)
		ecrire(dc, ".nds", rect(cx-60, y+10, 120, 70), fGros, cActifTexte, dtCenter|dtVCenter|dtSingleLine)
		fleche(cx, y+86, cx, y+126)
	case 2: // fenêtres et lignes
		for i := 0; i < 15; i++ {
			l, c := i/5, i%5
			fx := x + 30 + c*76
			if l%2 == 1 {
				fx += 38
			}
			miniFen(fx, y+20+l*62, 76, 110, strconv.Itoa(i+1), l == 2)
		}
	case 3: // horloges
		fausseCarte(x+20, y+10, 200, 52, T("date"), "18/12/2026", false)
		fausseCarte(x+w-220, y+10, 200, 52, T("heure"), "20:00:00", true)
		for i := 0; i < 5; i++ {
			miniFen(x+20+i*86, y+110, 80, 90, "20:0"+strconv.Itoa(i), false)
		}
		fleche(x+w-120, y+66, x+60, y+106)
	case 4: // sauvegardes
		arrondi(dc, rect(x+30, y+20, 120, 60), cBouton, cCarteBord, 1, 8)
		ecrire(dc, ".sav", rect(x+30, y+20, 120, 60), fGros, cActifTexte, dtCenter|dtVCenter|dtSingleLine)
		fleche(x+90, y+86, x+90, y+124)
		fausseCarte(x+20, y+128, w-40, 52, T("sav"), "Platine_Shiny.sav", true)
		for i := 0; i < 4; i++ {
			miniFen(x+w-250+i*56, y+20, 50, 60, "", false)
		}
	case 5: // lancer
		r := rect(x+40, y+30, w-80, 70)
		arrondi(dc, r, cBouton, cActif, 2, 12)
		ecrire(dc, espace(T("lancer")), r, fGros, cActifTexte, dtCenter|dtVCenter|dtSingleLine)
		arrondi(dc, rect(x+40, y+140, w-80, 14), cCarte, cCarteBord, 1, 8)
		arrondi(dc, rect(x+40, y+140, (w-80)*8/20, 14), cActif, cActif, 1, 8)
		ecrire(dc, T("fenetreN", 8, 20, "18/12/2026", "20:07:00")+"  ·  "+T("reste", "0:24"), rect(x+20, y+164, w-40, 24), fPetit, cTexte, dtCenter|dtSingleLine|dtVCenter|dtEndEllipsis)
		ecrire(dc, "Enter → "+T("lancer")+"   ·   Esc → "+T("arreter"), rect(x+20, y+196, w-40, 24), fPetit, cDiscret, dtCenter|dtSingleLine|dtVCenter)
	case 6: // après le lancement
		fausseCarte(x+20, y+20, w-40, 100, T("sessionT", 19, 20), "", true)
		arrondi(dc, rect(x+36, y+64, (w-88)/2, 40), cBouton, cCarteBord, 1, 8)
		ecrire(dc, T("ordreBtn"), rect(x+36, y+64, (w-88)/2, 40), fNormal, cTexte, dtCenter|dtVCenter|dtSingleLine)
		arrondi(dc, rect(x+44+(w-88)/2, y+64, (w-88)/2, 40), cBouton, cActif, 2, 8)
		ecrire(dc, T("relancerCourt"), rect(x+44+(w-88)/2, y+64, (w-88)/2, 40), fNormal, cActifTexte, dtCenter|dtVCenter|dtSingleLine)
		miniFen(cx-40, y+140, 80, 90, "7", true)
		ecrire(dc, "20:06 → 20:31", rect(cx+50, y+160, 160, 30), fNormal, cRose, dtSingleLine|dtVCenter)
	case 7: // bot de pêche
		fausseCarte(x+20, y+20, w-40, 52, T("bot"), "☑  "+T("botPeche"), true)
		arrondi(dc, rect(cx-70, y+100, 140, 110), cBouton, cCarteBord, 1, 10)
		arrondi(dc, rect(cx-18, y+112, 36, 46), cCarte, cRose, 2, 10)
		ecrire(dc, "!", rect(cx-18, y+112, 36, 46), fGros, cRose, dtCenter|dtVCenter|dtSingleLine)
		ecrire(dc, "A", rect(cx-70, y+166, 140, 40), fGros, cActifTexte, dtCenter|dtVCenter|dtSingleLine)
	}
}

var (
	pMoveToEx = gdi32.NewProc("MoveToEx")
	pLineTo   = gdi32.NewProc("LineTo")
)

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
