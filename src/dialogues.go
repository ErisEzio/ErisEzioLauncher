package main

// Petites fenêtres (options, sauvegardes, bibliothèque, grille, guide…) : même style que la
// fenêtre principale, modales, pilotables au clavier et à la souris.

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"
)

type measureItem struct {
	CtlType, CtlID, itemID, itemWidth, itemHeight uint32
	itemData                                      uintptr
}

type dialogue struct {
	hwnd             uintptr
	largeur, hauteur int // taille logique de la zone cliente
	titre            string
	barre            string
	cartes           []carte
	cases            []caseCoche
	peindre          func(dc uintptr)
	commande         func(id, code int, ctl uintptr)
	souris           func(msg uint32, x, y int)
	dessin           func(d *drawItem) bool
	mesure           func(m *measureItem)
	minuterie        func(id uintptr)
	fini             bool
	resultat         int
}

var (
	dialogues      = map[uintptr]*dialogue{}
	dlgEnCreation  *dialogue
	classeDlgPrete bool
	pileDlg        []uintptr // petites fenêtres ouvertes, la plus récente en dernier
	verrouPile     sync.Mutex
)

// Fenêtre propriétaire des boîtes de dialogue : la dernière petite fenêtre ouverte, sinon la principale.
func pFenetreActive() uintptr {
	verrouPile.Lock()
	defer verrouPile.Unlock()
	if n := len(pileDlg); n > 0 {
		return pileDlg[n-1]
	}
	return hwndMain
}

const (
	wmClose      = 0x0010
	wmMeasure    = 0x002C
	wmLButDown   = 0x0201
	wmLButUp     = 0x0202
	wmMouseMove  = 0x0200
	wmLButDbl    = 0x0203
	wmCtlColorLB = 0x0134
	wmCtlColorBt = 0x0135
	wmKeyDown    = 0x0100
	wmNcCreate   = 0x0081
	wmActivate   = 0x0006
	wmMove       = 0x0003
)

var (
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pSetCapture          = user32.NewProc("SetCapture")
	pReleaseCapture      = user32.NewProc("ReleaseCapture")
	pKillTimer           = user32.NewProc("KillTimer")
	pGetNextDlgTabItem   = user32.NewProc("GetNextDlgTabItem")
	pGetClassNameW       = user32.NewProc("GetClassNameW")
	pSetLayeredAttr      = user32.NewProc("SetLayeredWindowAttributes")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pScreenToClient      = user32.NewProc("ScreenToClient")
	pSetForegroundWindow2 = user32.NewProc("SetForegroundWindow")
)

func classeDe(h uintptr) string {
	buf := make([]uint16, 64)
	pGetClassNameW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 64)
	return syscall.UTF16ToString(buf)
}

func lparamXY(l uintptr) (int, int) {
	x := int(int16(l & 0xFFFF))
	y := int(int16((l >> 16) & 0xFFFF))
	return int(float64(x)/echelle + 0.5), int(float64(y)/echelle + 0.5)
}

var procDialogue = syscall.NewCallback(func(h, m, w, l uintptr) (res uintptr) {
	defer intercepter(fmt.Sprintf("fenêtre 0x%X", m), func(msg string) {
		boite("Eris Ezio's Launcher", msg+"\n\n"+T("detailLog"), 0x10)
		res = 0
	})
	d := dialogues[h]
	if d == nil && dlgEnCreation != nil {
		d = dlgEnCreation
		d.hwnd = h
		dialogues[h] = d
	}
	if d == nil {
		r, _, _ := pDefWindowProcW.Call(h, m, w, l)
		return r
	}
	switch uint32(m) {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		W, H := px(d.largeur), px(d.hauteur)
		mem, _, _ := pCreateCompatDC.Call(dc)
		bmp, _, _ := pCreateCompatBmp.Call(dc, uintptr(W), uintptr(H))
		ancien, _, _ := pSelectObject.Call(mem, bmp)
		peindreFond(mem, d.largeur, d.hauteur, d.barre)
		peindreCartes(mem, d.cartes)
		peindreCases(mem, d.cases)
		if d.peindre != nil {
			d.peindre(mem)
		}
		pBitBlt.Call(dc, 0, 0, uintptr(W), uintptr(H), mem, 0, 0, 0x00CC0020)
		pSelectObject.Call(mem, ancien)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmCtlColorStat, wmCtlColorEdit, wmCtlColorLB, wmCtlColorBt:
		pSetTextColor.Call(w, cTexte)
		pSetBkColor.Call(w, cCarte)
		return brosseCarte
	case wmDrawItem:
		di := (*drawItem)(unsafe.Pointer(l))
		if d.dessin != nil && d.dessin(di) {
			return 1
		}
		if di.CtlType == 4 { // ODT_BUTTON
			peindreBoutonGen(di)
		}
		return 1
	case wmMeasure:
		mi := (*measureItem)(unsafe.Pointer(l))
		if d.mesure != nil {
			d.mesure(mi)
		} else {
			mi.itemHeight = uint32(px(24))
		}
		return 1
	case wmCommand:
		id, code := int(w&0xFFFF), int((w>>16)&0xFFFF)
		if code == 0 && id != 0 && id < 100 {
			son("selection")
		}
		if d.commande != nil {
			d.commande(id, code, l)
		}
		redessinerDlg(d)
		return 0
	case wmLButDown, wmLButUp, wmMouseMove, wmLButDbl:
		x, y := lparamXY(l)
		if uint32(m) == wmLButDown && clicCase(d.cases, x, y) {
			return 0
		}
		if d.souris != nil {
			d.souris(uint32(m), x, y)
		}
		return 0
	case wmTimer:
		if d.minuterie != nil {
			d.minuterie(w)
		}
		return 0
	case wmClose:
		d.fini = true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, m, w, l)
	return r
})

func redessinerDlg(d *dialogue) { pInvalidateRect.Call(d.hwnd, 0, 0) }

var focusDlg uintptr

func enregistrerClasseDialogue() {
	if classeDlgPrete {
		return
	}
	icone, _, _ := pLoadImageW.Call(hInst, resIcone, 1, 0, 0, 0x40)
	curseur, _, _ := pLoadCursorW.Call(0, 32512)
	wc := wndClassEx{lpfnWndProc: procDialogue, hInstance: hInst, hIcon: icone, hIconSm: icone,
		hCursor: curseur, lpszClassName: u16("ErisEzioDialogue"), style: 0x0008 /* CS_DBLCLKS */}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	classeDlgPrete = true
}

// Crée un contrôle dans la petite fenêtre (coordonnées logiques).
func (d *dialogue) ctl(classe, txt string, style, ex uint32, id int, x, y, w, h int) uintptr {
	hc, _, _ := pCreateWindowExW.Call(uintptr(ex), u16s(classe), u16s(txt), uintptr(style|wsChild|wsVisible),
		uintptr(px(x)), uintptr(px(y)), uintptr(px(w)), uintptr(px(h)), d.hwnd, uintptr(id), hInst, 0)
	envoyer(hc, wmSetFont, fNormal, 1)
	themerControle(hc, classe)
	return hc
}

func (d *dialogue) bouton(txt string, id, genre, x, y, w, h int) uintptr {
	b := d.ctl("BUTTON", txt, bsOwnerDraw|wsTabStop, 0, id, x, y, w, h)
	genresBoutons[b] = genre
	if genre == boutonIcone {
		envoyer(b, wmSetFont, fIcone, 1)
	}
	return b
}

func (d *dialogue) caseC(texte string, id int, coche bool, x, y, w int) uintptr {
	h := d.ctl("BUTTON", "", 0x0003|wsTabStop, 0, id, x, y+2, 18, 18)
	if coche {
		envoyer(h, 0x00F1, 1, 0)
	}
	d.cases = append(d.cases, caseCoche{h: h, x: x, y: y, w: w, texte: texte})
	return h
}

func coche(h uintptr) bool { return envoyer(h, 0x00F0, 0, 0) == 1 }

func (d *dialogue) liste(id int, items []string, sel int, x, y, w int) uintptr {
	h := d.ctl("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, id, x, y, w, 300)
	for _, s := range items {
		envoyer(h, cbAddString, 0, u16s(s))
	}
	envoyer(h, cbSetCurSel, uintptr(sel), 0)
	return h
}

func selection(h uintptr) int { return int(envoyer(h, cbGetCurSel, 0, 0)) }

func (d *dialogue) fermer(resultat int) {
	d.resultat = resultat
	d.fini = true
}

// Ouvre la petite fenêtre et attend qu'elle se ferme (la fenêtre principale est bloquée).
func (d *dialogue) ouvrir(construire func()) int {
	enregistrerClasseDialogue()
	if d.barre == "" {
		d.barre = d.titre
	}
	style := uintptr(wsCaption | wsSysMenu | wsClipChildren)
	r := RECT{0, 0, px(d.largeur), px(d.hauteur)}
	if pAdjustRectForDpi.Find() == nil {
		pAdjustRectForDpi.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0, uintptr(dpiCourant()))
	} else {
		pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	}
	ww, wh := r.Right-r.Left, r.Bottom-r.Top
	proprio := pFenetreActive()
	var ro RECT
	pGetWindowRect.Call(proprio, uintptr(unsafe.Pointer(&ro)))
	x, y := ro.Left+(ro.Right-ro.Left-ww)/2, ro.Top+(ro.Bottom-ro.Top-wh)/2
	ec := ecranDe(hwndMain)
	if x+ww > ec.Right {
		x = ec.Right - ww
	}
	if y+wh > ec.Bottom {
		y = ec.Bottom - wh
	}
	if x < ec.Left {
		x = ec.Left
	}
	if y < ec.Top {
		y = ec.Top
	}
	dlgEnCreation = d
	h, _, _ := pCreateWindowExW.Call(0x00000001 /* WS_EX_DLGMODALFRAME */, u16s("ErisEzioDialogue"), u16s(d.titre), style,
		uintptr(x), uintptr(y), uintptr(ww), uintptr(wh), proprio, 0, hInst, 0)
	dlgEnCreation = nil
	if h == 0 {
		return 0
	}
	d.hwnd = h
	dialogues[h] = d
	barreTitreTheme(h)
	if construire != nil {
		construire()
	}
	verrouPile.Lock()
	pileDlg = append(pileDlg, h)
	verrouPile.Unlock()
	actif, _, _ := pIsWindowEnabled.Call(proprio)
	pEnableWindow.Call(proprio, 0)
	pShowWindow.Call(h, 5)
	var m msgW
	for !d.fini {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			pPostQuitMessage.Call(0)
			break
		}
		if clavierDialogue(d, &m) {
			continue
		}
		if dd, _, _ := pIsDialogMessageW.Call(h, uintptr(unsafe.Pointer(&m))); dd == 0 {
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		// La carte du contrôle actif s'allume : on ne redessine que si le focus a changé.
		if f, _, _ := pGetFocus.Call(); f != focusDlg {
			focusDlg = f
			redessinerDlg(d)
		}
	}
	if actif != 0 {
		pEnableWindow.Call(proprio, 1)
	}
	verrouPile.Lock()
	for i, x := range pileDlg {
		if x == h {
			pileDlg = append(pileDlg[:i], pileDlg[i+1:]...)
			break
		}
	}
	verrouPile.Unlock()
	pDestroyWindow.Call(h)
	delete(dialogues, h)
	pSetForegroundWindow2.Call(proprio)
	redessiner()
	return d.resultat
}

// Échap ferme la petite fenêtre ; Entrée active le bouton qui a le focus.
func clavierDialogue(d *dialogue, m *msgW) bool {
	if m.message != wmKeyDown {
		return false
	}
	f, _, _ := pGetFocus.Call()
	switch m.wParam {
	case 0x1B: // Échap
		if classeDe(f) == "ComboBox" && envoyer(f, 0x0157 /* CB_GETDROPPEDSTATE */, 0, 0) != 0 {
			return false
		}
		d.fermer(0)
		return true
	case 0x0D: // Entrée
		if classeDe(f) == "Button" {
			envoyer(f, 0x00F5, 0, 0) // BM_CLICK
			return true
		}
	}
	return navigationFleches(d.hwnd, m)
}

// Zone de travail de l'écran d'une fenêtre.
func ecranDe(h uintptr) RECT {
	mon, _, _ := pMonFromWin.Call(h, 2)
	var mi MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return RECT{0, 0, 1920, 1080}
	}
	return mi.RcWork
}

// Fenêtre de texte (Quoi de neuf, mise à jour…) avec une rangée de boutons.
// Renvoie l'indice du bouton cliqué (1 = premier), 0 si fermée.
func dlgTexte(titre, entete, texte string, boutons []string) int {
	d := &dialogue{titre: titre, largeur: 460, hauteur: 420}
	d.cartes = []carte{{x: 16, y: 38, w: 428, h: 316, titre: entete, couleur: cActifTexte}}
	d.commande = func(id, code int, ctl uintptr) {
		if code == bnClicked && id >= 10 && id < 10+len(boutons) {
			d.fermer(id - 9)
		}
	}
	return d.ouvrir(func() {
		e := d.ctl("EDIT", "", 0x0004|0x0800|0x0040|wsVScroll /* MULTILINE|READONLY|AUTOVSCROLL */, 0, 0, 28, 64, 404, 278)
		pSetWindowTextW.Call(e, u16s(normaliserLignes(texte)))
		n := len(boutons)
		lb := (428 - 8*(n-1)) / n
		for i, b := range boutons {
			genre := boutonNormal
			if i == 0 {
				genre = boutonPrincipal
			}
			bt := d.bouton(b, 10+i, genre, 16+i*(lb+8), 366, lb, 40)
			if i == 0 {
				pSetFocusW.Call(bt)
			}
		}
	})
}

func normaliserLignes(s string) string {
	out := make([]rune, 0, len(s)+16)
	var prec rune
	for _, r := range s {
		if r == '\n' && prec != '\r' {
			out = append(out, '\r')
		}
		out = append(out, r)
		prec = r
	}
	return string(out)
}

const (
	lbAddString  = 0x0180
	lbResetCont  = 0x0184
	lbSetCurSel  = 0x0186
	lbGetCurSel  = 0x0188
	lbGetCount   = 0x018B
	lbnSelChange = 1
	lbnDblClk    = 2
)
