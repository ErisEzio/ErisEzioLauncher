package main

// Thème clair / sombre et couleur préférée façon Nintendo DS.

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	advapi32        = syscall.NewLazyDLL("advapi32.dll")
	uxtheme         = syscall.NewLazyDLL("uxtheme.dll")
	pRegGetValueW   = advapi32.NewProc("RegGetValueW")
	pSetWindowTheme = uxtheme.NewProc("SetWindowTheme")
)

func ptr16(b []uint16) unsafe.Pointer { return unsafe.Pointer(&b[0]) }
func utf16Chaine(b []uint16) string   { return syscall.UTF16ToString(b) }
func aujourdhui() string              { return time.Now().Format("2006-01-02") }

// Les 16 couleurs du profil de la Nintendo DS.
var couleursDS = []struct{ r, g, b uint32 }{
	{97, 130, 154}, {186, 73, 0}, {251, 0, 24}, {251, 138, 251},
	{251, 146, 0}, {243, 227, 0}, {170, 251, 0}, {0, 251, 0},
	{0, 162, 56}, {73, 219, 138}, {48, 186, 243}, {0, 89, 243},
	{0, 0, 146}, {138, 0, 211}, {211, 0, 235}, {251, 0, 146},
}

func melanger(a, b uintptr, t float64) uintptr {
	c := func(sh uint) uint32 {
		x, y := float64((a>>sh)&0xFF), float64((b>>sh)&0xFF)
		return uint32(x + (y-x)*t + 0.5)
	}
	return uintptr(c(0) | c(8)<<8 | c(16)<<16)
}

func luminance(c uintptr) float64 {
	return (0.299*float64(c&0xFF) + 0.587*float64((c>>8)&0xFF) + 0.114*float64((c>>16)&0xFF)) / 255
}

var sombre bool

// Thème sombre de Windows pour les applications (Paramètres > Personnalisation > Couleurs).
func windowsEnSombre() bool {
	var v, taille uint32 = 1, 4
	cle := u16(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	nom := u16("AppsUseLightTheme")
	r, _, _ := pRegGetValueW.Call(0x80000001, uintptr(unsafe.Pointer(cle)), uintptr(unsafe.Pointer(nom)),
		0x00000010 /* RRF_RT_REG_DWORD */, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&taille)))
	return r == 0 && v == 0
}

var cActifTexte uintptr

// Recalcule toutes les couleurs de l'interface selon le thème et la couleur préférée.
func appliquerTheme() {
	sombre = opts.theme == "sombre" || (opts.theme == "auto" && windowsEnSombre())
	accent := rgb(60, 110, 180)
	if opts.couleur >= 0 && opts.couleur < len(couleursDS) {
		c := couleursDS[opts.couleur]
		accent = rgb(c.r, c.g, c.b)
	}
	if sombre {
		cFond = rgb(28, 29, 32)
		cGrille = rgb(38, 40, 44)
		cBarre = rgb(44, 46, 51)
		cBarreBord = rgb(70, 73, 80)
		cCarte = rgb(40, 42, 46)
		cCarteBord = rgb(78, 81, 88)
		cTexte = rgb(232, 232, 236)
		cDiscret = rgb(150, 152, 160)
		cBouton = rgb(46, 48, 53)
		cRose = rgb(240, 96, 130)
		cBleu = rgb(110, 160, 240)
	} else {
		cFond = rgb(255, 255, 255)
		cGrille = rgb(232, 232, 232)
		cBarre = rgb(222, 224, 228)
		cBarreBord = rgb(160, 164, 170)
		cCarte = rgb(255, 255, 255)
		cCarteBord = rgb(170, 170, 170)
		cTexte = rgb(48, 48, 48)
		cDiscret = rgb(128, 128, 128)
		cBouton = rgb(244, 246, 250)
		cRose = rgb(206, 60, 96)
		cBleu = rgb(48, 96, 192)
	}
	cActif = accent
	cActifTexte = accent
	if !sombre && luminance(accent) > 0.62 {
		cActifTexte = melanger(accent, rgb(0, 0, 0), 0.4) // jaune, vert clair… : lisibles sur fond blanc
	}
	if sombre && luminance(accent) < 0.25 {
		cActifTexte = melanger(accent, rgb(255, 255, 255), 0.45) // bleu foncé : lisible sur fond sombre
	}
	cActifClair = melanger(accent, cFond, 0.55)
	cBoutonBas = melanger(accent, cBouton, 0.78)
	if brosseCarte != 0 {
		pDeleteObject.Call(brosseCarte)
	}
	brosseCarte, _, _ = pCreateSolidBrush.Call(cCarte)
}

// Barre de titre sombre (Windows 10 20H1+ / 11).
func barreTitreTheme(h uintptr) {
	v := uint32(0)
	if sombre {
		v = 1
	}
	pDwmSetWindowAttribute.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4)
}

// Thème sombre des contrôles Windows (cases, listes, barres de défilement).
func themerControle(h uintptr, classe string) {
	if pSetWindowTheme.Find() != nil || h == 0 {
		return
	}
	nom := "Explorer"
	if sombre {
		nom = "DarkMode_Explorer"
		if classe == "COMBOBOX" {
			nom = "DarkMode_CFD"
		}
	}
	pSetWindowTheme.Call(h, uintptr(unsafe.Pointer(u16(nom))), 0)
}
