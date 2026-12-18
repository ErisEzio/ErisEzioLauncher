package main

// Dessin façon menu Nintendo DS, commun à la fenêtre principale et aux petites fenêtres.

import (
	"syscall"
	"unsafe"
)

var (
	pStretchDIBits = gdi32.NewProc("StretchDIBits")
	pGetFocus      = user32.NewProc("GetFocus")
	pIsChild       = user32.NewProc("IsChild")
)

// Une carte dessinée sur le fond quadrillé.
type carte struct {
	x, y, w, h int // coordonnées logiques (96 ppp)
	titre      string
	couleur    uintptr
	active     bool
	texte      string // contenu affiché (nom de fichier…), vide = aucun
	texteVide  string
	jeu        *infoJeu  // icône du jeu à afficher (carte ROM)
	ctrls      []uintptr // contrôles posés sur la carte (carte « active » quand l'un a le focus)
	entete     bool
	droite     int // place réservée à droite pour des boutons (texte de la carte)
}

// Case à cocher : petite case Windows + libellé dessiné (lisible en thème sombre, cliquable).
type caseCoche struct {
	h       uintptr
	x, y, w int
	texte   string
}

func remplir(dc uintptr, r RECT, c uintptr) {
	b, _, _ := pCreateSolidBrush.Call(c)
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
	pDeleteObject.Call(b)
}

func rect(x, y, w, h int) RECT { return RECT{px(x), px(y), px(x + w), px(y + h)} }

func arrondi(dc uintptr, r RECT, fond, bord uintptr, epais int, rayon int) {
	pen, _, _ := pCreatePen.Call(0, uintptr(px(epais)), bord)
	br, _, _ := pCreateSolidBrush.Call(fond)
	vp, _, _ := pSelectObject.Call(dc, pen)
	vb, _, _ := pSelectObject.Call(dc, br)
	pRoundRect.Call(dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(px(rayon)), uintptr(px(rayon)))
	pSelectObject.Call(dc, vp)
	pSelectObject.Call(dc, vb)
	pDeleteObject.Call(pen)
	pDeleteObject.Call(br)
}

func ecrire(dc uintptr, s string, r RECT, f, couleur uintptr, flags uint32) {
	pSelectObject.Call(dc, f)
	pSetTextColor.Call(dc, couleur)
	pDrawTextW.Call(dc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(flags|dtNoPrefix))
}

const dtWordBreak = 0x0010

// Fond quadrillé + barre du haut (texte à gauche) sur une surface de taille logique w x h.
func peindreFond(dc uintptr, w, h int, barre string) {
	W, H := px(w), px(h)
	remplir(dc, RECT{0, 0, W, H}, cFond)
	pSetBkMode.Call(dc, 1)
	pas := px(8)
	if pas < 4 {
		pas = 4
	}
	for x := int32(0); x < W; x += pas {
		remplir(dc, RECT{x, 0, x + 1, H}, cGrille)
	}
	for y := int32(0); y < H; y += pas {
		remplir(dc, RECT{0, y, W, y + 1}, cGrille)
	}
	remplir(dc, RECT{0, 0, W, px(26)}, cBarre)
	remplir(dc, RECT{0, px(26), W, px(26) + 1}, cBarreBord)
	ecrire(dc, barre, rect(10, 0, w-20, 26), fPetit, cTexte, dtVCenter|dtSingleLine|dtEndEllipsis)
}

func focusDans(c carte) bool {
	f, _, _ := pGetFocus.Call()
	if f == 0 {
		return false
	}
	for _, h := range c.ctrls {
		if h == f {
			return true
		}
		if r, _, _ := pIsChild.Call(h, f); r != 0 { // liste déroulante d'une combobox…
			return true
		}
	}
	return false
}

func peindreCartes(dc uintptr, cartes []carte) {
	for _, c := range cartes {
		r := rect(c.x, c.y, c.w, c.h)
		if c.active || focusDans(c) {
			arrondi(dc, RECT{r.Left - px(2), r.Top - px(2), r.Right + px(2), r.Bottom + px(2)}, cActifClair, cActifClair, 1, 12)
			arrondi(dc, r, cCarte, cActif, 2, 10)
		} else {
			arrondi(dc, r, cCarte, cCarteBord, 1, 10)
		}
		if c.entete {
			continue
		}
		if c.titre != "" {
			ecrire(dc, c.titre, rect(c.x+12, c.y+6, c.w-24, 18), fMini, c.couleur, dtSingleLine|dtVCenter|dtEndEllipsis)
		}
		if c.texteVide != "" || c.texte != "" { // carte « fichier »
			t, coul := c.texte, cTexte
			if t == "" {
				t, coul = c.texteVide, cDiscret
			}
			x := c.x + 12
			if c.jeu != nil && c.texte != "" {
				dessinerIcone(dc, c.jeu, x, c.y+25, 28)
				x += 36
			}
			ecrire(dc, t, rect(x, c.y+26, c.x+c.w-12-c.droite-x, 26), fNormal, coul, dtSingleLine|dtVCenter|dtEndEllipsis)
		}
	}
}

func peindreCases(dc uintptr, cases []caseCoche) {
	for _, c := range cases {
		coul := cTexte
		if v, _, _ := pIsWindowEnabled.Call(c.h); v == 0 {
			coul = cDiscret
		}
		ecrire(dc, c.texte, rect(c.x+24, c.y, c.w-24, 22), fNormal, coul, dtSingleLine|dtVCenter|dtEndEllipsis)
	}
}

// Clic sur le libellé d'une case : on coche / décoche comme un clic sur la case.
func clicCase(cases []caseCoche, x, y int) bool {
	for _, c := range cases {
		if x >= c.x+20 && x < c.x+c.w && y >= c.y && y < c.y+22 {
			if v, _, _ := pIsWindowEnabled.Call(c.h); v != 0 {
				envoyer(c.h, 0x00F5 /* BM_CLICK */, 0, 0)
				pSetFocusW.Call(c.h)
			}
			return true
		}
	}
	return false
}

var pSetFocusW = user32.NewProc("SetFocus")

// Icône d'un jeu (ou pastille avec le type de console s'il n'y en a pas).
func dessinerIcone(dc uintptr, j *infoJeu, x, y, taille int) {
	if j == nil {
		return
	}
	if j.pixels == nil {
		r := rect(x, y, taille, taille)
		arrondi(dc, r, cActif, cActif, 1, 8)
		t := j.type_
		if t == "" {
			t = "♪"
		}
		ecrire(dc, t, r, fMini, rgb(255, 255, 255), dtCenter|dtVCenter|dtSingleLine)
		return
	}
	// Transparence : on mélange avec la couleur de la carte.
	px32 := make([]uint32, len(j.pixels))
	fond := uint32(cCarte&0xFF)<<16 | uint32(cCarte>>8&0xFF)<<8 | uint32(cCarte>>16&0xFF)
	for i, c := range j.pixels {
		if c == transparent {
			c = fond
		}
		px32[i] = c
	}
	type bih struct {
		size                       uint32
		w, h                       int32
		planes, bits               uint16
		comp, sizeImg              uint32
		xppm, yppm, clrUsed, clrIm int32
	}
	b := bih{size: 40, w: int32(j.w), h: -int32(j.h), planes: 1, bits: 32}
	pSetStretchBltMode.Call(dc, 3) // COLORONCOLOR : pixels nets
	pStretchDIBits.Call(dc, uintptr(px(x)), uintptr(px(y)), uintptr(px(taille)), uintptr(px(taille)),
		0, 0, uintptr(j.w), uintptr(j.h), uintptr(unsafe.Pointer(&px32[0])), uintptr(unsafe.Pointer(&b)), 0, 0x00CC0020)
}

var pSetStretchBltMode = gdi32.NewProc("SetStretchBltMode")

// ---------- boutons dessinés ----------

const (
	boutonNormal = iota
	boutonPrincipal
	boutonIcone
	boutonIconeCarte // pictogramme sur une carte (bibliothèque)
)

var genresBoutons = map[uintptr]int{}

var fIcone uintptr // Segoe MDL2 Assets (pictogrammes de Windows 10/11)

func peindreBoutonGen(d *drawItem) {
	dc, r := d.hDC, d.rcItem
	genre := genresBoutons[d.hwndItem]
	if genre == boutonIcone {
		remplir(dc, r, cBarre)
	} else {
		remplir(dc, r, cCarte)
	}
	appuye := d.itemState&odsSelected != 0
	inactif := d.itemState&odsDisabled != 0
	focus := d.itemState&odsFocus != 0
	fond, bord, texte := cBouton, cCarteBord, cTexte
	if genre == boutonPrincipal {
		bord, texte = cActif, cActifTexte
	}
	if focus {
		bord = cActif
	}
	if appuye {
		fond = cBoutonBas
	}
	if inactif {
		fond, bord, texte = cCarte, cCarteBord, cDiscret
	}
	pSetBkMode.Call(dc, 1)
	epais := 1
	if focus || genre == boutonPrincipal {
		epais = 2
	}
	if genre != boutonIcone || focus || appuye {
		arrondi(dc, RECT{r.Left + px(1), r.Top + px(1), r.Right - px(1), r.Bottom - px(1)}, fond, bord, epais, 8)
	}
	f := fNormal
	if genre == boutonIcone || genre == boutonIconeCarte {
		f = fIcone
	}
	ecrire(dc, texteDe(d.hwndItem), r, f, texte, dtCenter|dtVCenter|dtSingleLine)
}

var pGetParentW = user32.NewProc("GetParent")

func u16s(s string) uintptr { return uintptr(unsafe.Pointer(u16(s))) }

var _ = syscall.UTF16ToString
