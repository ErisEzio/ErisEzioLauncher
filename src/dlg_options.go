package main

// Fenêtre Options : apparence, lancement, mises à jour, réglages.

import (
	"path/filepath"
	"unsafe"
)

const (
	idoTheme = iota + 10
	idoCouleur
	idoZoom
	idoPseudo
	idoSons
	idoAnim
	idoPriorite
	idoIntel
	idoSansBarre
	idoDemSav
	idoMaj
	idoAlerte
	idoVerifier
	idoDossier
	idoRestaurer
	idoDefaut
	idoOK
	idoAnnuler
)

var zooms = []int{100, 115, 130, 150}
var priorites = []string{"normale", "plus", "haute"}

func dlgOptions() {
	d := &dialogue{titre: T("options"), largeur: 540, hauteur: 578}
	x, w := 16, 508
	demi := (w - 8) / 2
	var cbTheme, cbCoul, cbZoom, ckAnim, cbPrio, ckIntel, ckSans, ckMaj, ckAlerte uintptr
	d.cartes = []carte{
		{x: x, y: 38, w: demi, h: 62, titre: T("oTheme"), couleur: cDiscret},
		{x: x + demi + 8, y: 38, w: demi, h: 62, titre: T("oCouleur"), couleur: cDiscret},
		{x: x, y: 110, w: demi, h: 62, titre: T("oZoom"), couleur: cDiscret},
		{x: x + demi + 8, y: 110, w: demi, h: 62, titre: T("oAnimT"), couleur: cDiscret},
		{x: x, y: 182, w: w, h: 62, titre: T("oPriorite"), couleur: cDiscret},
		{x: x, y: 254, w: w, h: 76, titre: T("oLancement"), couleur: cDiscret},
		{x: x, y: 340, w: w, h: 76, titre: T("oMaj"), couleur: cDiscret},
		{x: x, y: 426, w: w, h: 74, titre: T("oReglages"), couleur: cDiscret},
	}
	for i := range d.cartes {
		d.cartes[i].ctrls = nil
	}
	d.dessin = func(di *drawItem) bool {
		if di.CtlType != 3 || di.CtlID != idoCouleur { // ODT_COMBOBOX
			return false
		}
		r := di.rcItem
		fond := cCarte
		if di.itemState&odsSelected != 0 {
			fond = cActifClair
		}
		remplir(di.hDC, r, fond)
		i := int(int32(di.itemID)) - 1
		c := rgb(60, 110, 180)
		if i >= 0 && i < len(couleursDS) {
			c = rgb(couleursDS[i].r, couleursDS[i].g, couleursDS[i].b)
		}
		if int32(di.itemID) >= 0 {
			h := r.Bottom - r.Top
			arrondi(di.hDC, RECT{r.Left + px(4), r.Top + h/2 - px(7), r.Left + px(18), r.Top + h/2 + px(7)}, c, cCarteBord, 1, 4)
			pSetBkMode.Call(di.hDC, 1)
			ecrire(di.hDC, T("coul_"+itoa(int(int32(di.itemID)))), RECT{r.Left + px(24), r.Top, r.Right, r.Bottom}, fNormal, cTexte, dtSingleLine|dtVCenter)
		}
		return true
	}
	d.commande = func(id, code int, ctl uintptr) {
		if code != bnClicked {
			return
		}
		switch id {
		case idoOK:
			o := opts
			o.theme = []string{"clair", "sombre", "auto"}[maxi(0, selection(cbTheme))]
			o.couleur = selection(cbCoul) - 1
			o.zoom = zooms[maxi(0, selection(cbZoom))]
			o.animations = coche(ckAnim)
			o.priorite = priorites[maxi(0, selection(cbPrio))]
			o.intelligent, o.sansBarre = coche(ckIntel), coche(ckSans)
			o.majAuto, o.alerteEmu = coche(ckMaj), coche(ckAlerte)
			appliquerOptions(o)
			d.fermer(1)
		case idoAnnuler:
			d.fermer(0)
		case idoVerifier:
			definirEtat(T("majVerif"))
			verifierMaj(true)
		case idoDossier:
			copierReglages()
			ouvrir(dossierCopiesReglages())
		case idoRestaurer:
			p := ouvrirFichierDans(T("restaurerT"), T("fReglages")+"\x00*.ini\x00\x00", dossierCopiesReglages())
			if p != "" && confirmer(T("restaurerT"), T("restaurerQ", filepath.Base(filepath.Dir(p)))) {
				n := restaurerReglages(filepath.Dir(p))
				d.fermer(0)
				rechargerTout()
				definirEtat(T("restaure", n))
			}
		case idoDefaut:
			if confirmer(T("defautT"), T("defautQ", emu.nom)) {
				reglagesParDefaut()
				d.fermer(0)
				rechargerTout()
				definirEtat(T("defautFait"))
			}
		}
	}
	d.ouvrir(func() {
		cbTheme = d.liste(idoTheme, []string{T("tClair"), T("tSombre"), T("tAuto")},
			map[string]int{"clair": 0, "sombre": 1, "auto": 2}[opts.theme], x+12, 64, demi-24)
		cbCoul = d.ctl("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll|0x0010|0x0200 /* OWNERDRAWFIXED|HASSTRINGS */, 0, idoCouleur, x+demi+20, 64, demi-24, 340)
		for i := 0; i <= len(couleursDS); i++ {
			envoyer(cbCoul, cbAddString, 0, u16s(T("coul_"+itoa(i))))
		}
		envoyer(cbCoul, cbSetCurSel, uintptr(opts.couleur+1), 0)
		iz := 0
		var noms []string
		for i, z := range zooms {
			noms = append(noms, itoa(z)+" %")
			if z == opts.zoom {
				iz = i
			}
		}
		cbZoom = d.liste(idoZoom, noms, iz, x+12, 136, demi-24)
		ckAnim = d.caseC(T("oAnimCase"), idoAnim, opts.animations, x+demi+20, 138, demi-24)
		ip := 0
		for i, p := range priorites {
			if p == opts.priorite {
				ip = i
			}
		}
		cbPrio = d.liste(idoPriorite, []string{T("pNormale"), T("pPlus"), T("pHaute")}, ip, x+12, 208, w-24)
		ckIntel = d.caseC(T("oIntel"), idoIntel, opts.intelligent, x+12, 276, w-24)
		ckSans = d.caseC(T("oSansBarre"), idoSansBarre, opts.sansBarre, x+12, 300, w-24)
		ckMaj = d.caseC(T("oMajAuto"), idoMaj, opts.majAuto, x+12, 362, w-24-160)
		ckAlerte = d.caseC(T("oAlerte"), idoAlerte, opts.alerteEmu, x+12, 386, w-24-160)
		d.bouton(T("oVerifier"), idoVerifier, boutonNormal, x+w-12-150, 366, 150, 34)
		lb := (w - 24 - 16) / 3
		d.bouton(T("oDossier"), idoDossier, boutonNormal, x+12, 452, lb, 34)
		d.bouton(T("oRestaurer"), idoRestaurer, boutonNormal, x+12+lb+8, 452, lb, 34)
		d.bouton(T("oDefaut"), idoDefaut, boutonNormal, x+12+2*(lb+8), 452, lb, 34)
		ok := d.bouton(T("ok"), idoOK, boutonPrincipal, x, 518, demi, 40)
		d.bouton(T("annuler"), idoAnnuler, boutonNormal, x+demi+8, 518, demi, 40)
		pSetFocusW.Call(ok)
	})
}

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// Applique de nouvelles options à toute l'interface.
func appliquerOptions(o optionsGlobales) {
	opts = o
	ecrireReglagesGlobaux()
	appliquerTheme()
	echelle = dpiEchelle * float64(opts.zoom) / 100
	appliquerEchelle()
	retheme()
	disposer()
	pRedrawWindow.Call(hwndMain, 0, 0, 0x1|0x4|0x80|0x100) // INVALIDATE|ERASE|ALLCHILDREN|UPDATENOW
}

// Recharge tous les réglages (après une restauration ou une remise à zéro).
func rechargerTout() {
	chargerOptions()
	if k := glob["dernier"]; k != "" {
		if _, ok := profils[k]; ok {
			variante = k
			emu = profils[k]
		}
	}
	appliquerOptions(opts)
	chargerChamps()
	disposer()
}

// Sélecteur de fichier qui s'ouvre dans un dossier donné.
func ouvrirFichierDans(titre, filtre, dossier string) string {
	dossierInitial = dossier
	defer func() { dossierInitial = "" }()
	return ouvrirFichier(titre, filtre)
}

var dossierInitial string

var _ = unsafe.Pointer(nil)
