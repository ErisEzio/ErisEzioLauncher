package main

// Interface Win32 inspirée du menu de la Nintendo DS : fond quadrillé, barres
// grises en haut et en bas, cartes à bords arrondis, carte active à la couleur préférée.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func init() { runtime.LockOSThread() } // la fenêtre vit sur le fil principal

var (
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW   = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pPostMessageW       = user32.NewProc("PostMessageW")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pIsWindowEnabled    = user32.NewProc("IsWindowEnabled")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadImageW         = user32.NewProc("LoadImageW")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pGetDpiForSystem    = user32.NewProc("GetDpiForSystem")
	pGetDpiForWindow    = user32.NewProc("GetDpiForWindow")
	pAdjustRectForDpi   = user32.NewProc("AdjustWindowRectExForDpi")
	pDestroyIcon        = user32.NewProc("DestroyIcon")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pFillRect           = user32.NewProc("FillRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pDrawIconEx         = user32.NewProc("DrawIconEx")
	pSetTimer           = user32.NewProc("SetTimer")
	pMonitorFromPoint   = user32.NewProc("MonitorFromPoint")
	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pCreatePen          = gdi32.NewProc("CreatePen")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pRoundRect          = gdi32.NewProc("RoundRect")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pCreateCompatDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp    = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt             = gdi32.NewProc("BitBlt")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pInitCommonCtrlsEx  = comctl32.NewProc("InitCommonControlsEx")
	pGetOpenFileNameW   = comdlg32.NewProc("GetOpenFileNameW")
	pDragAcceptFiles    = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW     = shell32.NewProc("DragQueryFileW")
	pDragFinish         = shell32.NewProc("DragFinish")
)

const (
	wsChild         = 0x40000000
	wsVisible       = 0x10000000
	wsTabStop       = 0x00010000
	wsCaption       = 0x00C00000
	wsSysMenu       = 0x00080000
	wsMinimizeBox   = 0x00020000
	wsClipChildren  = 0x02000000
	wsVScroll       = 0x00200000
	wsExClient      = 0x00000200
	wsExAccept      = 0x00000010
	esNumber        = 0x2000
	esAutoHScroll   = 0x0080
	esCenter        = 0x0001
	cbsDropList     = 0x0003
	bsOwnerDraw     = 0x000B
	dtsTimeFormat   = 0x0009
	wmDestroy       = 0x0002
	wmPaint         = 0x000F
	wmEraseBkgnd    = 0x0014
	wmSetFont       = 0x0030
	wmDrawItem      = 0x002B
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmCtlColorStat  = 0x0138
	wmCtlColorEdit  = 0x0133
	wmDropFiles     = 0x0233
	wmApp           = 0x8000
	cbAddString     = 0x0143
	cbGetCurSel     = 0x0147
	cbSetCurSel     = 0x014E
	cbGetCount      = 0x0146
	cbnSelChange    = 1
	bnClicked       = 0
	dtmGetSystemTim = 0x1001
	dtmSetSystemTim = 0x1002
	dtmSetFormatW   = 0x1032
	dtCenter        = 0x0001
	dtVCenter       = 0x0004
	dtSingleLine    = 0x0020
	dtEndEllipsis   = 0x8000
	dtNoPrefix      = 0x0800
	odsSelected     = 0x0001
	odsDisabled     = 0x0004
	odsFocus        = 0x0010

	idCombo     = 101
	idLancer    = 102
	idRom       = 103
	idRomX      = 104
	idGba       = 105
	idGbaX      = 106
	idSav       = 107
	idSavX      = 108
	idEcran     = 109
	idLangue    = 110
	idUnite     = 111
	idEcart     = 112
	idTaille    = 113
	idTailleDS  = 114
	idMoinsN    = 120
	idPlusN     = 121
	idMoinsL    = 122
	idPlusL     = 123
	idMoinsE    = 124
	idPlusE     = 125
	idBiblio    = 126
	idOptions   = 127
	idAide      = 128
	idGrille    = 129
	idOrdre     = 130
	idRelancer  = 131
	idDecal     = 132
	idBot       = 133
	idN         = 134
	idL         = 135
	msgFini     = wmApp + 1
	msgMaj      = wmApp + 2
	msgDemarre  = wmApp + 3
	msgRelance  = wmApp + 4
	resIcone    = 2 // groupe d'icônes intégré (après le manifeste)
	timerFondu  = 2
)

// Couleurs (format Windows 0x00BBGGRR), recalculées par appliquerTheme().
func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

var (
	cFond       = rgb(255, 255, 255)
	cGrille     = rgb(232, 232, 232)
	cBarre      = rgb(222, 224, 228)
	cBarreBord  = rgb(160, 164, 170)
	cCarte      = rgb(255, 255, 255)
	cCarteBord  = rgb(170, 170, 170)
	cActif      = rgb(60, 110, 180)
	cActifClair = rgb(168, 200, 232)
	cTexte      = rgb(48, 48, 48)
	cDiscret    = rgb(128, 128, 128)
	cRose       = rgb(206, 60, 96)
	cBleu       = rgb(48, 96, 192)
	cBouton     = rgb(244, 246, 250)
	cBoutonBas  = rgb(214, 226, 242)
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgW struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
	private uint32
}

type paintStruct struct {
	hdc        uintptr
	fErase     int32
	rcPaint    RECT
	fRestore   int32
	fIncUpdate int32
	reserved   [32]byte
}

type drawItem struct {
	CtlType    uint32
	CtlID      uint32
	itemID     uint32
	itemAction uint32
	itemState  uint32
	hwndItem   uintptr
	hDC        uintptr
	rcItem     RECT
	itemData   uintptr
}

type systemTime struct {
	Year, Month, DayOfWeek, Day, Hour, Minute, Second, Ms uint16
}

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

// ---------- état ----------

var (
	hInst, hwndMain                       uintptr
	echelle                               = 1.0 // DPI de l'écran × taille du texte choisie
	dpiEchelle                            = 1.0 // DPI de l'écran seul
	fNormal, fPetit, fTitre, fGros, fMini uintptr
	icone44                               uintptr
	cbEmu, edN, edL                       uintptr
	btMoinsN, btPlusN, btMoinsL, btPlusL  uintptr
	dtDate, dtHeure                       uintptr
	btRom, btRomX, btGba, btGbaX          uintptr
	btSav, btSavX, btLancer               uintptr
	ckDecal, cbEcran, cbLangue            uintptr
	ckBot, btGrille                       uintptr
	btBiblio, btOptions, btAide           uintptr
	btOrdre, btRelancer                   uintptr
	cbTaille                              uintptr
	cbTailleDS                            uintptr // taille des écrans DS/3DS (Auto, × 1.0 à × 4.0)
	edEcart, cbUnite, btMoinsE, btPlusE   uintptr
	listeEcrans                           []MONITORINFO
	cheminRom, cheminGba                  string
	cartes                                []carte
	casesMain                             []caseCoche
	hauteurClient                         int
	largeurClient                         = 440
	enCours                               bool
	verrou                                sync.Mutex
	etatTexte                             = ""
	progI, progN                          int
	erreurSession                         string
	sessionCourante                       *sessionSauvee
	sessionOuvertes                       int
	alphaFondu                            = 0
	dernierFocus                          uintptr
	bornesNombres                         = map[uintptr][2]int{}
)

const largeurColonne = 440

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func px(v int) int32       { return int32(float64(v)*echelle + 0.5) }

func envoyer(h uintptr, m uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(m), w, l)
	return r
}

func texteDe(h uintptr) string {
	buf := make([]uint16, 512)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func controle(classe, txt string, style, exStyle uint32, id int, police uintptr) uintptr {
	h, _, _ := pCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(u16(classe))),
		uintptr(unsafe.Pointer(u16(txt))), uintptr(style|wsChild|wsVisible),
		0, 0, 10, 10, hwndMain, uintptr(id), hInst, 0)
	if police != 0 {
		envoyer(h, wmSetFont, police, 1)
	}
	themerControle(h, classe)
	return h
}

func boutonMain(txt string, id, genre int) uintptr {
	b := controle("BUTTON", txt, bsOwnerDraw|wsTabStop, 0, id, fNormal)
	genresBoutons[b] = genre
	return b
}

func police(taille, gras int, nom string) uintptr {
	h, _, _ := pCreateFontW.Call(uintptr(-px(taille)), 0, 0, 0, uintptr(gras), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16(nom))))
	return h
}

func boite(titre, txt string, icone uint32) {
	pMessageBoxW.Call(hwndMain, uintptr(unsafe.Pointer(u16(txt))), uintptr(unsafe.Pointer(u16(titre))), uintptr(icone))
}

func place(h uintptr, x, y, w, ht int) {
	pMoveWindow.Call(h, uintptr(px(x)), uintptr(px(y)), uintptr(px(w)), uintptr(px(ht)), 1)
}

func montrer(h uintptr, oui bool) {
	v := uintptr(0)
	if oui {
		v = 5
	}
	pShowWindow.Call(h, v)
}

func redessiner() { pInvalidateRect.Call(hwndMain, 0, 0) }

func definirEtat(s string) {
	verrou.Lock()
	etatTexte = s
	verrou.Unlock()
	redessiner()
}

// ---------- disposition ----------

type bloc struct {
	h      int
	colonne int // 0 = réglages, 1 = jeu, sauvegarde, lancement (2e colonne si la fenêtre est trop haute)
	poser  func(x, y, w int)
}

func disposer() {
	cartes = cartes[:0]
	casesMain = casesMain[:0]
	var blocs []bloc

	// En-tête (active, comme la cartouche insérée sur la DS).
	blocs = append(blocs, bloc{70, 0, func(x, y, w int) {
		cartes = append(cartes, carte{x: x, y: y, w: w, h: 70, active: true, entete: true})
	}})

	sessionVisible := sessionCourante != nil && sessionOuvertes > 0 && !enCours
	montrer(btOrdre, sessionVisible)
	montrer(btRelancer, sessionVisible)
	if sessionVisible {
		blocs = append(blocs, bloc{96, 1, func(x, y, w int) {
			c := carte{x: x, y: y, w: w, h: 96, titre: T("sessionT", sessionOuvertes, len(sessionCourante.Fenetres)), couleur: cActifTexte,
				ctrls: []uintptr{btOrdre, btRelancer}}
			cartes = append(cartes, c)
			demi := (w - 24 - 8) / 2
			place(btOrdre, x+12, y+48, demi, 36)
			place(btRelancer, x+12+demi+8, y+48, demi, 36)
		}})
	}

	blocs = append(blocs, bloc{62, 0, func(x, y, w int) {
		demi := (w - 8) / 2
		cartes = append(cartes, carte{x: x, y: y, w: demi, h: 62, titre: T("emu"), couleur: cDiscret, ctrls: []uintptr{cbEmu}},
			carte{x: x + demi + 8, y: y, w: demi, h: 62, titre: T("ecran"), couleur: cDiscret, ctrls: []uintptr{cbEcran}})
		place(cbEmu, x+12, y+26, demi-24, 300)
		place(cbEcran, x+demi+20, y+26, demi-24, 300)
	}})

	nombreAvecBoutons := func(ed, moins, plus uintptr, x, y, w int) {
		place(ed, x+12, y+26, w-24-60, 26)
		place(moins, x+w-12-56, y+25, 26, 28)
		place(plus, x+w-12-28, y+25, 26, 28)
	}
	blocs = append(blocs, bloc{62, 0, func(x, y, w int) {
		demi := (w - 8) / 2
		cartes = append(cartes, carte{x: x, y: y, w: demi, h: 62, titre: T("fen"), couleur: cDiscret, ctrls: []uintptr{edN, btMoinsN, btPlusN}},
			carte{x: x + demi + 8, y: y, w: demi, h: 62, titre: T("parligne"), couleur: cDiscret, ctrls: []uintptr{edL, btMoinsL, btPlusL}})
		nombreAvecBoutons(edN, btMoinsN, btPlusN, x, y, demi)
		nombreAvecBoutons(edL, btMoinsL, btPlusL, x+demi+8, y, demi)
	}})

	blocs = append(blocs, bloc{62, 0, func(x, y, w int) {
		demi := (w - 8) / 2
		cartes = append(cartes, carte{x: x, y: y, w: demi, h: 62, titre: T("date"), couleur: cRose, ctrls: []uintptr{dtDate}},
			carte{x: x + demi + 8, y: y, w: demi, h: 62, titre: T("heure"), couleur: cBleu, ctrls: []uintptr{dtHeure}})
		place(dtDate, x+12, y+26, demi-24, 26)
		place(dtHeure, x+demi+20, y+26, demi-24, 26)
	}})

	blocs = append(blocs, bloc{62, 0, func(x, y, w int) {
		demi := (w - 8) / 2
		cartes = append(cartes, carte{x: x, y: y, w: w, h: 62, titre: T("ecart"), couleur: cDiscret, ctrls: []uintptr{edEcart, btMoinsE, btPlusE, cbUnite}})
		nombreAvecBoutons(edEcart, btMoinsE, btPlusE, x, y, demi+4)
		place(cbUnite, x+demi+20, y+26, demi-24, 300)
	}})

	blocs = append(blocs, bloc{50, 0, func(x, y, w int) {
		cartes = append(cartes, carte{x: x, y: y, w: w, h: 50, titre: T("dispo"), couleur: cDiscret, ctrls: []uintptr{ckDecal, btGrille}})
		place(ckDecal, x+12, y+24, 18, 18)
		casesMain = append(casesMain, caseCoche{h: ckDecal, x: x + 12, y: y + 22, w: w - 24 - 100, texte: T("decal")})
		place(btGrille, x+w-12-92, y+12, 92, 30)
	}})

	mgba := emu.cleIni == "mGBA"
	ecransDS := emu.totalW > 0
	montrer(cbTaille, mgba)
	montrer(cbTailleDS, ecransDS)
	if mgba || ecransDS {
		blocs = append(blocs, bloc{62, 0, func(x, y, w int) {
			demi := (w - 8) / 2
			cartes = append(cartes, carte{x: x, y: y, w: w, h: 62, titre: T("taille"), couleur: cDiscret, ctrls: []uintptr{cbTaille, cbTailleDS}})
			if mgba {
				place(cbTaille, x+12, y+26, demi-24, 300)
			} else {
				place(cbTailleDS, x+12, y+26, w-24, 300)
			}
		}})
	}

	montrer(ckBot, emu.bot)
	if emu.bot {
		blocs = append(blocs, bloc{50, 0, func(x, y, w int) {
			cartes = append(cartes, carte{x: x, y: y, w: w, h: 50, titre: T("bot"), couleur: cDiscret, ctrls: []uintptr{ckBot}})
			place(ckBot, x+12, y+24, 18, 18)
			casesMain = append(casesMain, caseCoche{h: ckBot, x: x + 12, y: y + 22, w: w - 24, texte: T("botPeche")})
		}})
	}

	boutons := func(b1, b2 uintptr, x, y, w int) {
		place(b1, x+w-12-62, y+25, 28, 28)
		place(b2, x+w-12-28, y+25, 28, 28)
	}
	blocs = append(blocs, bloc{62, 1, func(x, y, w int) {
		var jeu *infoJeu
		titre := ""
		if cheminRom != "" {
			jeu = infoRom(cheminRom)
			titre = jeu.titre
		}
		cartes = append(cartes, carte{x: x, y: y, w: w, h: 62, titre: T("rom"), couleur: cDiscret,
			texte: titre, texteVide: T("romVide"), jeu: jeu, droite: 104, ctrls: []uintptr{btBiblio, btRom, btRomX}})
		place(btBiblio, x+w-12-96, y+25, 28, 28)
		boutons(btRom, btRomX, x, y, w)
	}})

	for _, h := range []uintptr{btGba, btGbaX} {
		montrer(h, emu.gba)
	}
	if emu.gba {
		blocs = append(blocs, bloc{62, 1, func(x, y, w int) {
			cartes = append(cartes, carte{x: x, y: y, w: w, h: 62, titre: T("gba"), couleur: cDiscret,
				texte: nomFichier(cheminGba), texteVide: T("gbaVide"), droite: 70, ctrls: []uintptr{btGba, btGbaX}})
			boutons(btGba, btGbaX, x, y, w)
		}})
	}

	blocs = append(blocs, bloc{62, 1, func(x, y, w int) {
		vide := T("savVide")
		switch {
		case emu.sauvegarde == "":
			vide = T("savNon", emu.nom)
		case emu.sauvegarde == "desmume":
			vide = T("savDsm")
		}
		cartes = append(cartes, carte{x: x, y: y, w: w, h: 62, titre: T("sav"), couleur: cDiscret,
			texte: texteAttributions(), texteVide: vide, droite: 70, ctrls: []uintptr{btSav, btSavX}})
		boutons(btSav, btSavX, x, y, w)
		pEnableWindow.Call(btSav, boolPtr(emu.sauvegarde != "" && !enCours))
		pEnableWindow.Call(btSavX, boolPtr(emu.sauvegarde != "" && !enCours))
	}})

	blocs = append(blocs, bloc{58, 1, func(x, y, w int) { place(btLancer, x, y, w, 58) }})

	// Une ou deux colonnes selon la place sur l'écran.
	total := 38
	for _, b := range blocs {
		total += b.h + 10
	}
	total += 4 + 30
	deux := float64(px(total)) > float64(ecranDe(hwndMain).Bottom-ecranDe(hwndMain).Top)*0.93
	x0, w := 16, largeurColonne-32
	y := [2]int{38, 38}
	if deux {
		largeurClient = 2*largeurColonne - 16
	} else {
		largeurClient = largeurColonne
	}
	for _, b := range blocs {
		col := 0
		if deux {
			col = b.colonne
		}
		b.poser(x0+col*(largeurColonne-16), y[col], w)
		y[col] += b.h + 10
	}
	bas := y[0]
	if y[1] > bas {
		bas = y[1]
	}
	place(cbLangue, largeurClient-16-2*30-110, 2, 104, 300)
	place(btOptions, largeurClient-16-2*30, 2, 28, 22)
	place(btAide, largeurClient-16-30, 2, 28, 22)

	hauteurClient = bas + 4 + 30 // barre du bas
	r := RECT{0, 0, px(largeurClient), px(hauteurClient)}
	if pAdjustRectForDpi.Find() == nil {
		pAdjustRectForDpi.Call(uintptr(unsafe.Pointer(&r)), wsCaption|wsSysMenu|wsMinimizeBox, 0, 0, uintptr(dpiCourant()))
	} else {
		pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), wsCaption|wsSysMenu|wsMinimizeBox, 0, 0)
	}
	pSetWindowPos.Call(hwndMain, 0, 0, 0, uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		swpNoMove|swpNoZOrderFlag|swpNoActivate)
	redessiner()
}

func dpiCourant() int32 { return int32(dpiEchelle*96 + 0.5) }

// (Re)crée polices et icône à l'échelle de l'écran courant et les applique aux contrôles.
func appliquerEchelle() {
	anciennes := []uintptr{fNormal, fPetit, fMini, fTitre, fGros, fIcone}
	fNormal = police(15, 400, policeUI(false))
	fPetit = police(13, 400, policeUI(false))
	fMini = police(11, 700, policeUI(false))
	fTitre = police(20, 600, policeUI(true))
	fGros = police(20, 700, policeUI(false))
	fIcone = police(15, 400, "Segoe MDL2 Assets")
	if cbLangue != 0 {
		envoyer(cbLangue, wmSetFont, fPetit, 1)
	}
	for _, h := range []uintptr{cbEmu, cbEcran, edEcart, cbUnite, edN, edL, dtDate, dtHeure, btRom, btRomX, btGba, btGbaX,
		btSav, btSavX, ckDecal, ckBot, cbTaille, cbTailleDS, btMoinsN, btPlusN, btMoinsL, btPlusL, btMoinsE, btPlusE,
		btGrille, btOrdre, btRelancer} {
		if h != 0 {
			envoyer(h, wmSetFont, fNormal, 1)
		}
	}
	for _, h := range []uintptr{btBiblio, btOptions, btAide} { // pictogrammes
		if h != 0 {
			envoyer(h, wmSetFont, fIcone, 1)
		}
	}
	if btLancer != 0 {
		envoyer(btLancer, wmSetFont, fGros, 1)
	}
	for _, f := range anciennes {
		if f != 0 {
			pDeleteObject.Call(f)
		}
	}
	if icone44 != 0 {
		pDestroyIcon.Call(icone44)
	}
	icone44, _, _ = pLoadImageW.Call(hInst, resIcone, 1, uintptr(px(44)), uintptr(px(44)), 0)
}

// Thème appliqué à tous les contrôles de la fenêtre principale.
func retheme() {
	barreTitreTheme(hwndMain)
	for _, h := range []uintptr{cbEmu, cbEcran, cbUnite, cbTaille, cbTailleDS, cbLangue} {
		themerControle(h, "COMBOBOX")
	}
	for _, h := range []uintptr{edEcart, edN, edL, ckDecal, ckBot, dtDate, dtHeure} {
		themerControle(h, "")
	}
	pInvalidateRect.Call(hwndMain, 0, 1)
}

func boolPtr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

func nomFichier(p string) string {
	if p == "" {
		return ""
	}
	return filepath.Base(p)
}

// ---------- dessin ----------

func peindre(dc uintptr) {
	peindreFond(dc, largeurClient, hauteurClient, "")
	peindreCartes(dc, cartes)
	peindreCases(dc, casesMain)
	for _, c := range cartes {
		if !c.entete {
			continue
		}
		if icone44 != 0 {
			pDrawIconEx.Call(dc, uintptr(px(c.x+12)), uintptr(px(c.y+13)), icone44, uintptr(px(44)), uintptr(px(44)), 0, 0, 3)
		}
		ecrire(dc, "Eris Ezio's Launcher", rect(c.x+68, c.y+12, c.w-80, 26), fTitre, cTexte, dtSingleLine|dtVCenter)
		ecrire(dc, "Version "+version+"  ·  "+emu.nom+"  ·  RunAsDate", rect(c.x+68, c.y+38, c.w-80, 20), fPetit, cDiscret, dtSingleLine|dtVCenter|dtEndEllipsis)
	}

	// Barre du bas : état et progression.
	W := px(largeurClient)
	yb := hauteurClient - 30
	remplir(dc, rect(0, yb, largeurClient, 30), cBarre)
	remplir(dc, RECT{0, px(yb), W, px(yb) + 1}, cBarreBord)
	verrou.Lock()
	etat, i, n := etatTexte, progI, progN
	verrou.Unlock()
	larg := largeurClient - 20
	if n > 0 && enCours {
		larg = largeurClient - 150
		arrondi(dc, rect(largeurClient-130, yb+10, 120, 10), cCarte, cCarteBord, 1, 6)
		if i > 0 {
			arrondi(dc, rect(largeurClient-130, yb+10, 120*i/n, 10), cActif, cActif, 1, 6)
		}
	}
	ecrire(dc, etat, rect(10, yb, larg, 30), fPetit, cTexte, dtSingleLine|dtVCenter|dtEndEllipsis)
}

func peindreFenetre(h uintptr) {
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	W, H := px(largeurClient), px(hauteurClient)
	mem, _, _ := pCreateCompatDC.Call(dc)
	bmp, _, _ := pCreateCompatBmp.Call(dc, uintptr(W), uintptr(H))
	ancien, _, _ := pSelectObject.Call(mem, bmp)
	peindre(mem)
	pBitBlt.Call(dc, 0, 0, uintptr(W), uintptr(H), mem, 0, 0, 0x00CC0020)
	pSelectObject.Call(mem, ancien)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
}

var relanceEnCours bool

// Gros bouton « LANCER », dessiné comme une carte de la DS.
func peindreBouton(d *drawItem) {
	dc, r := d.hDC, d.rcItem
	remplir(dc, r, cFond)
	appuye := d.itemState&odsSelected != 0
	inactif := d.itemState&odsDisabled != 0
	focus := d.itemState&odsFocus != 0
	fond, bord := cBouton, cActif
	if appuye {
		fond = cBoutonBas
	}
	if inactif {
		fond, bord = cCarte, cCarteBord
	}
	pSetBkMode.Call(dc, 1)
	titre := espace(T("lancer"))
	n, _, dep := depuisChamps()
	ec, un := ecartChamps()
	sous := T("resume", n, formatHorloge(dep, un), formatHorloge(horloge(dep, n-1, ec, un), un))
	couleur := cActifTexte
	if enCours {
		titre, sous, couleur, bord = espace(T("arreter")), T("arreterSous"), cRose, cRose
		if arret.Load() {
			titre, sous = espace(T("arretEnCours")), T("arretSous")
		}
		if relanceEnCours {
			titre, sous, couleur, bord = espace(T("relanceEnCours")), T("patiente"), cActifTexte, cActif
		}
	}
	if focus {
		arrondi(dc, RECT{r.Left - px(1), r.Top - px(1), r.Right + px(1), r.Bottom + px(1)}, cActifClair, cActifClair, 1, 14)
	}
	arrondi(dc, RECT{r.Left + px(1), r.Top + px(1), r.Right - px(1), r.Bottom - px(1)}, fond, bord, 2, 12)
	if inactif {
		couleur = cDiscret
	}
	h := r.Bottom - r.Top
	ecrire(dc, titre, RECT{r.Left, r.Top + h/8, r.Right, r.Top + h*5/8}, fGros, couleur, dtCenter|dtVCenter|dtSingleLine)
	ecrire(dc, sous, RECT{r.Left, r.Top + h*9/16, r.Right, r.Bottom - h/10}, fPetit, cDiscret, dtCenter|dtVCenter|dtSingleLine)
}

// ---------- fichiers, champs et réglages ----------

func filtreRom() string {
	switch variante {
	case "melonds", "desmume":
		return "ROM Nintendo DS\x00*.nds;*.srl;*.dsi;*.zip;*.7z\x00" + T("fTous") + "\x00*.*\x00\x00"
	case "azahar":
		return "ROM Nintendo 3DS\x00*.3ds;*.cci;*.cxi;*.cia;*.3dsx;*.app;*.elf\x00" + T("fTous") + "\x00*.*\x00\x00"
	}
	return "ROM Game Boy\x00*.gba;*.gbc;*.gb;*.zip;*.7z\x00" + T("fTous") + "\x00*.*\x00\x00"
}

func ouvrirFichier(titre, filtre string) string {
	buf := make([]uint16, 1024)
	// Le filtre contient des séparateurs \x00 : conversion manuelle (UTF16FromString les refuse).
	f := append(utf16.Encode([]rune(filtre)), 0, 0)
	ofn := openFileName{
		hwndOwner:   pFenetreActive(),
		lpstrFilter: &f[0],
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  u16(titre),
		Flags:       0x00001000 | 0x00000800 | 0x00080000,
	}
	if dossierInitial != "" {
		ofn.lpstrInitialDir = u16(dossierInitial)
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}


func lireDTP(h uintptr) systemTime {
	var st systemTime
	envoyer(h, dtmGetSystemTim, 0, uintptr(unsafe.Pointer(&st)))
	return st
}

func ecrireDTP(h uintptr, t time.Time) {
	st := systemTime{Year: uint16(t.Year()), Month: uint16(t.Month()), Day: uint16(t.Day()),
		Hour: uint16(t.Hour()), Minute: uint16(t.Minute()), Second: uint16(t.Second())}
	envoyer(h, dtmSetSystemTim, 0, uintptr(unsafe.Pointer(&st)))
}

func nombre(h uintptr, def int) int {
	v, err := strconv.Atoi(strings.TrimSpace(texteDe(h)))
	if err != nil || v < 1 {
		return def
	}
	if v > maxFenetres {
		return maxFenetres
	}
	return v
}

// − / + (boutons, flèches gauche / droite) sur un champ numérique.
func ajuster(h uintptr, pas int) {
	b, ok := bornesNombres[h]
	if !ok {
		b = [2]int{1, 999}
	}
	v, err := strconv.Atoi(strings.TrimSpace(texteDe(h)))
	if err != nil {
		v = b[0]
	}
	v += pas
	if v < b[0] {
		v = b[0]
	}
	if v > b[1] {
		v = b[1]
	}
	pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(u16(strconv.Itoa(v)))))
	son("selection")
}

func depuisChamps() (n, l int, depart time.Time) {
	n = nombre(edN, 20)
	l = nombre(edL, 5)
	d, h := lireDTP(dtDate), lireDTP(dtHeure)
	if d.Year == 0 {
		return n, l, time.Now()
	}
	depart = time.Date(int(d.Year), time.Month(d.Month), int(d.Day), int(h.Hour), int(h.Minute), int(h.Second), 0, time.UTC)
	return
}

func cocher(h uintptr, oui bool) { envoyer(h, 0x00F1, boolPtr(oui), 0) } // BM_SETCHECK

func chargerChamps() {
	ini := lireIni()
	n, l := 20, 5
	if v, err := strconv.Atoi(ini["fenetres"]); err == nil && v >= 1 && v <= maxFenetres {
		n = v
	}
	if v, err := strconv.Atoi(ini["parLigne"]); err == nil && v >= 1 && v <= maxFenetres {
		l = v
	}
	pSetWindowTextW.Call(edN, uintptr(unsafe.Pointer(u16(strconv.Itoa(n)))))
	pSetWindowTextW.Call(edL, uintptr(unsafe.Pointer(u16(strconv.Itoa(l)))))

	t := time.Now()
	var j, m, a, hh, mm, ss int
	if _, err := fmt.Sscanf(ini["date"], "%d/%d/%d", &j, &m, &a); err == nil {
		t = time.Date(a, time.Month(m), j, t.Hour(), t.Minute(), 0, 0, time.Local)
	}
	if c, _ := fmt.Sscanf(ini["heure"], "%d:%d:%d", &hh, &mm, &ss); c >= 2 {
		t = time.Date(t.Year(), t.Month(), t.Day(), hh, mm, ss, 0, time.Local)
	}
	ecrireDTP(dtDate, t)
	ecrireDTP(dtHeure, t)

	switch ini["decalage"] {
	case "1":
		cocher(ckDecal, true)
	case "":
		cocher(ckDecal, variante == "melonds") // réglage historique de melonDS
	default:
		cocher(ckDecal, false)
	}
	cocher(ckBot, ini["botPeche"] == "1")

	remplirEcrans(ini["ecran"])
	ec := 1
	if v, err := strconv.Atoi(ini["ecart"]); err == nil && v >= 1 && v <= 999 {
		ec = v
	}
	pSetWindowTextW.Call(edEcart, uintptr(unsafe.Pointer(u16(strconv.Itoa(ec)))))
	remplirUnites(ini["uniteEcart"])

	if emu.cleIni == "mGBA" {
		envoyer(cbTaille, cbSetCurSel, uintptr(tailleMgba(ini)-1), 0)
	}
	f, err := strconv.ParseFloat(ini["tailleEcrans"], 64)
	if err != nil {
		f = 0 // Auto
	}
	remplirTaillesDS(f)
	cheminRom, cheminGba = ini["rom"], ini["romGBA"]
	attributions = nil
	if cheminRom != "" && !existe(cheminRom) {
		cheminRom = ""
	}
	if cheminGba != "" && !existe(cheminGba) {
		cheminGba = ""
	}
	for i, k := range ordreProfils {
		if k == variante {
			envoyer(cbEmu, cbSetCurSel, uintptr(i), 0)
		}
	}
}

func sauverChamps() map[string]string {
	ini := lireIni()
	n, l, dep := depuisChamps()
	ini["fenetres"] = strconv.Itoa(n)
	ini["parLigne"] = strconv.Itoa(l)
	ini["date"] = dep.Format("02/01/2006")
	ini["heure"] = dep.Format("15:04:05")
	ini["rom"] = cheminRom
	ini["decalage"] = bstr(decalageCoche())
	if emu.bot {
		ini["botPeche"] = bstr(botCoche())
	}
	if emu.gba {
		ini["romGBA"] = cheminGba
	}
	if emu.cleIni == "mGBA" {
		if i := int(envoyer(cbTaille, cbGetCurSel, 0, 0)); i >= 0 && i < 8 {
			ini["tailleMgba"] = strconv.Itoa(i + 1)
		}
	}
	if emu.totalW > 0 {
		ini["tailleEcrans"] = "auto"
		if f := facteurDS(); f > 0 {
			ini["tailleEcrans"] = strconv.FormatFloat(f, 'f', 1, 64)
		}
	}
	ini["ecran"] = ecranChoisi()
	ec, un := ecartChamps()
	ini["ecart"], ini["uniteEcart"] = strconv.Itoa(ec), un
	ecrireIni(ini)
	return ini
}

// Remplit la liste des écrans et sélectionne celui demandé (nom système, "" = automatique).
func remplirEcrans(choix string) {
	listeEcrans = listerEcrans()
	envoyer(cbEcran, 0x014B, 0, 0) // CB_RESETCONTENT
	envoyer(cbEcran, cbAddString, 0, uintptr(unsafe.Pointer(u16(T("auto")))))
	sel := 0
	for i, m := range listeEcrans {
		txt := fmt.Sprintf("%d · %d×%d", i+1, m.RcMonitor.Right-m.RcMonitor.Left, m.RcMonitor.Bottom-m.RcMonitor.Top)
		if m.DwFlags&1 != 0 {
			txt += " ★"
		}
		envoyer(cbEcran, cbAddString, 0, uintptr(unsafe.Pointer(u16(txt))))
		if choix != "" && m.nomEcran() == choix {
			sel = i + 1
		}
	}
	envoyer(cbEcran, cbSetCurSel, uintptr(sel), 0)
}

// Nom système de l'écran choisi ("" = automatique).
func ecranChoisi() string {
	i := int(envoyer(cbEcran, cbGetCurSel, 0, 0))
	if i >= 1 && i-1 < len(listeEcrans) {
		return listeEcrans[i-1].nomEcran()
	}
	return ""
}

// Change la langue de toute l'interface, sans redémarrer.
func changerLangue(l string) {
	langue = l
	ecrireReglagesGlobaux()
	appliquerEchelle() // polices (le japonais a sa propre police)
	envoyer(dtDate, dtmSetFormatW, 0, uintptr(unsafe.Pointer(u16(formatDate()))))
	remplirEcrans(ecranChoisi())
	_, un := ecartChamps()
	remplirUnites(un)
	remplirTaillesDS(facteurDS())
	pSetWindowTextW.Call(btGrille, u16s(T("grilleBtn")))
	pSetWindowTextW.Call(btOrdre, u16s(T("ordreBtn")))
	pSetWindowTextW.Call(btRelancer, u16s(T("relancerCourt")))
	if !enCours {
		definirEtat(T("pret"))
	}
	disposer()
	pInvalidateRect.Call(btLancer, 0, 0)
}

var unites = []string{"s", "min", "h", "j", "mois", "an"}

// Tailles des écrans DS/3DS : Auto (on ne touche pas à la fenêtre), puis × 1.0 à × 4.0
// par pas de 0.1, à la même échelle que l'émulateur (× 2 = « 2x » dans melonDS).
func tailleDS(i int) float64 { return 1.0 + float64(i)*0.1 }

const nbTaillesDS = 31

func remplirTaillesDS(choix float64) {
	envoyer(cbTailleDS, 0x014B, 0, 0) // CB_RESETCONTENT
	envoyer(cbTailleDS, cbAddString, 0, uintptr(unsafe.Pointer(u16(T("tailleAuto")))))
	sel := 0
	for i := 0; i < nbTaillesDS; i++ {
		f := tailleDS(i)
		envoyer(cbTailleDS, cbAddString, 0, uintptr(unsafe.Pointer(u16(fmt.Sprintf("× %.1f", f)))))
		if d := f - choix; choix > 0 && d > -0.05 && d < 0.05 {
			sel = i + 1
		}
	}
	envoyer(cbTailleDS, cbSetCurSel, uintptr(sel), 0)
}

// 0 = Auto (taille de l'émulateur).
func facteurDS() float64 {
	if cbTailleDS == 0 {
		return 0
	}
	if i := int(envoyer(cbTailleDS, cbGetCurSel, 0, 0)); i >= 1 && i <= nbTaillesDS {
		return tailleDS(i - 1)
	}
	return 0
}

// Remplit la liste des unités (dans la langue courante) et sélectionne celle demandée.
func remplirUnites(choix string) {
	envoyer(cbUnite, 0x014B, 0, 0) // CB_RESETCONTENT
	sel := 1                       // minutes par défaut
	for i, u := range unites {
		envoyer(cbUnite, cbAddString, 0, uintptr(unsafe.Pointer(u16(T("u_"+u)))))
		if u == choix {
			sel = i
		}
	}
	envoyer(cbUnite, cbSetCurSel, uintptr(sel), 0)
}

// Écart d'horloge choisi : valeur et unité.
func ecartChamps() (int, string) {
	v := 1
	if edEcart != 0 {
		if n, err := strconv.Atoi(strings.TrimSpace(texteDe(edEcart))); err == nil && n >= 1 {
			v = n
		}
	}
	u := "min"
	if cbUnite != 0 {
		if i := int(envoyer(cbUnite, cbGetCurSel, 0, 0)); i >= 0 && i < len(unites) {
			u = unites[i]
		}
	}
	return v, u
}

func decalageCoche() bool { return envoyer(ckDecal, 0x00F0, 0, 0) == 1 } // BM_GETCHECK
func botCoche() bool      { return envoyer(ckBot, 0x00F0, 0, 0) == 1 }

func changerEmulateur(k string) {
	variante = k
	emu = profils[k]
	ecrireReglagesGlobaux()
	chargerChamps()
	definirEtat(T("pret"))
	disposer()
}

func fichierChoisi() {
	sauverChamps()
	disposer()
}

func fichierDepose(p string) {
	if strings.HasSuffix(strings.ToLower(p), ".lnk") {
		p = resoudreRaccourci(p)
	}
	if !existe(p) || enCours {
		return
	}
	ext := strings.ToLower(filepath.Ext(p))
	switch {
	case estSauvegarde(p):
		if emu.sauvegarde == "" {
			definirEtat(T("savIgnoree", emu.nom))
			return
		}
		dst, err := ajouterSauvegarde(p, cheminRom)
		if err != nil {
			definirEtat(err.Error())
			son("erreur")
			return
		}
		attributions = []attribution{{sav: dst}}
		definirEtat(T("savPrete"))
	case emu.gba && (ext == ".gba" || ext == ".gb" || ext == ".gbc"):
		cheminGba = p
		definirEtat(T("gbaOk"))
	default:
		cheminRom = p
		attributions = nil
		noterJeu(p, variante)
		definirEtat(T("romOk"))
	}
	son("selection")
	fichierChoisi()
}

// ---------- session déjà ouverte ----------

// Relit la session enregistrée et compte les fenêtres encore ouvertes (sans minuterie :
// appelé au démarrage, quand la fenêtre redevient active et après un lancement).
func rafraichirSession() {
	if enCours {
		return
	}
	s := lireSessionSauvee()
	n := 0
	if s != nil {
		_, n = s.vivantes()
	}
	avant := sessionCourante != nil && sessionOuvertes > 0
	changement := (s != nil && n > 0) != avant || n != sessionOuvertes
	sessionCourante, sessionOuvertes = s, n
	if changement {
		disposer()
	}
}

// ---------- lancement ----------

func activer(oui bool) {
	for _, h := range []uintptr{cbEmu, cbEcran, cbLangue, edEcart, btMoinsE, btPlusE, cbUnite, edN, btMoinsN, btPlusN,
		edL, btMoinsL, btPlusL, dtDate, dtHeure, ckDecal, ckBot, cbTaille, cbTailleDS, btRom, btRomX, btGba, btGbaX,
		btSav, btSavX, btGrille, btBiblio, btOptions, btOrdre, btRelancer} {
		pEnableWindow.Call(h, boolPtr(oui))
	}
	if oui && emu.sauvegarde == "" {
		pEnableWindow.Call(btSav, 0)
		pEnableWindow.Call(btSavX, 0)
	}
}

func lancer() {
	if enCours { // le bouton sert alors à arrêter
		if !arret.Load() && !relanceEnCours {
			arret.Store(true)
			definirEtat(T("arretDemande"))
			pInvalidateRect.Call(btLancer, 0, 0)
		}
		return
	}
	arret.Store(false)
	ini := sauverChamps()
	runAsDate := trouverRunAsDate(ini)
	if runAsDate == "" {
		son("erreur")
		boite(T("radIntrouvT"), T("radIntrouv"), 0x30)
		return
	}
	exeEmu := trouverEmulateur(ini)
	if exeEmu == "" {
		son("erreur")
		boite(T("emuIntrouvT", emu.nom), T("emuIntrouv", emu.nom), 0x30)
		return
	}
	ini["RunAsDate"] = runAsDate
	ini[emu.cleIni] = exeEmu
	n, _, _ := depuisChamps()

	// Mémoire : estimation avant de lancer (vérifiée à nouveau après la 1re fenêtre).
	if dispo := memoireDispo(); dispo > 0 {
		besoin := uint64(n) * memoireEstimee(variante) << 20
		if besoin > dispo*9/10 && !confirmer(T("memoireT"), T("memoireAvant", n, besoin>>20, dispo>>20)) {
			return
		}
	}

	// Sauvegarde déposée : installée au lancement, après une copie automatique de celle du jeu.
	if c := copieAutoSauvegarde(cheminRom, exeEmu); c != "" {
		journal("Copie automatique de la sauvegarde : %s", c)
	}
	plan, err := preparerPlanSav(cheminRom, exeEmu, n)
	if err != nil {
		son("erreur")
		boite(T("savT"), err.Error(), 0x30)
		return
	}
	attributions = nil // usage unique, pour ne jamais réécraser la progression

	emu.decalage = decalageCoche()

	// Bot de pêche (DeSmuME, mGBA) : script Lua chargé avec la ROM.
	botActif = false
	argsBot = nil
	if emu.bot {
		preparer := preparerBotDesmume
		if emu.cleIni == "mGBA" {
			preparer = preparerBotMgba
		}
		script, err := preparer(exeEmu, cheminRom, botCoche())
		if err != nil {
			boite(T("bot"), err.Error(), 0x30)
			return
		}
		botActif = script != ""
		if botActif {
			journal("Bot de pêche : %s", script)
		}
	}

	var s session
	s.emuCle = variante
	s.rom = cheminRom
	reglagesAvances(ini, &s)
	ecrireIni(ini)
	s.runAsDate, s.emulateur = runAsDate, exeEmu
	s.n, s.parLigne, s.depart = depuisChamps()
	s.rom = cheminRom
	if emu.gba && cheminRom != "" {
		s.romGBA = cheminGba
	}
	s.ecran = ecranChoisi()
	s.ecart, s.unite = ecartChamps()
	if emu.totalW > 0 {
		s.facteur = facteurDS()
	}
	s.grilleOpt = lireOptGrille(ini)
	s.plan = plan
	noterJeu(cheminRom, variante)
	copierReglages()

	enCours = true
	sessionCourante = nil
	activer(false)
	disposer()
	son("lancer")
	journal("LANCER v%s  émulateur=%s  exe=%s  runAsDate=%s  fenêtres=%d  parLigne=%d  écran=%q  rom=%q  gba=%q  intelligent=%v  priorité=%s  sansBarre=%v",
		version, emu.nom, s.emulateur, s.runAsDate, s.n, s.parLigne, s.ecran, s.rom, s.romGBA, opts.intelligent, opts.priorite, opts.sansBarre)
	go func() {
		defer intercepter("lancement", func(msg string) {
			erreurSession = msg + "\n\n" + T("detailLog")
			pPostMessageW.Call(hwndMain, msgFini, 0, 0)
		})
		err := lancerSession(s, definirEtat, func(i, n int) {
			verrou.Lock()
			progI, progN = i, n
			verrou.Unlock()
			redessiner()
		})
		erreurSession = ""
		if err != nil {
			erreurSession = err.Error()
			journal("ÉCHEC : %s", err.Error())
		} else {
			journal("FIN normale")
		}
		pPostMessageW.Call(hwndMain, msgFini, 0, 0)
	}()
}

// Relance d'une fenêtre ou remise en ordre de la session enregistrée.
func actionSession(relancer bool) {
	s := lireSessionSauvee()
	if s == nil {
		rafraichirSession()
		return
	}
	k := -1
	choix := 2
	if relancer {
		choix = dlgRelancer(s, &k)
	}
	switch choix {
	case 0:
		return
	case 2:
		n := remettreEnOrdre(s)
		definirEtat(T("ordreFait", n))
		son("fini")
		return
	}
	f := s.Fenetres[k]
	if f.vivante() {
		if !confirmer(T("relancerT"), T("fermerQ", k+1)) {
			return
		}
	}
	enCours, relanceEnCours = true, true
	activer(false)
	disposer()
	pInvalidateRect.Call(btLancer, 0, 0)
	go func() {
		defer intercepter("relance", func(msg string) {
			erreurSession = msg + "\n\n" + T("detailLog")
			pPostMessageW.Call(hwndMain, msgFini, 0, 0)
		})
		erreurSession = ""
		if f.vivante() && !fermerFenetre(uintptr(f.Hwnd)) {
			erreurSession = T("fermerEchec", k+1)
		} else {
			retoucheBordures = lireIniDe(profils[s.Emu])["retoucheBordures"] == "1"
			if err := relancerFenetre(s, k, definirEtat); err != nil {
				erreurSession = err.Error()
				journal("Relance : %s", err.Error())
			}
		}
		pPostMessageW.Call(hwndMain, msgFini, 0, 0)
	}()
}

// ---------- clavier ----------

// Flèches haut / bas : option précédente / suivante. Gauche / droite : changer la valeur
// (listes, nombres, cases), comme dans les menus de la DS.
func navigationFleches(parent uintptr, m *msgW) bool {
	if m.message != wmKeyDown {
		return false
	}
	f, _, _ := pGetFocus.Call()
	if f == 0 {
		return false
	}
	if r, _, _ := pIsChild.Call(parent, f); r == 0 {
		return false
	}
	cl := classeDe(f)
	if cl == "ComboBox" && envoyer(f, 0x0157, 0, 0) != 0 { // liste ouverte
		return false
	}
	if cl == "ListBox" || cl == "SysDateTimePick32" { // listes et date / heure : flèches d'origine
		return false
	}
	if cl == "Edit" {
		if st, _, _ := pGetWindowLongPtrW.Call(f, gwlStyle); st&0x0004 != 0 { // multiligne
			return false
		}
	}
	switch m.wParam {
	case 0x26, 0x28: // haut, bas
		prec := uintptr(0)
		if m.wParam == 0x26 {
			prec = 1
		}
		if n, _, _ := pGetNextDlgTabItem.Call(parent, f, prec); n != 0 {
			pSetFocusW.Call(n)
			son("selection")
			pInvalidateRect.Call(parent, 0, 0)
		}
		return true
	case 0x25, 0x27: // gauche, droite
		dir := 1
		if m.wParam == 0x25 {
			dir = -1
		}
		switch cl {
		case "ComboBox":
			i := int(envoyer(f, cbGetCurSel, 0, 0)) + dir
			if i >= 0 && i < int(envoyer(f, cbGetCount, 0, 0)) {
				envoyer(f, cbSetCurSel, uintptr(i), 0)
				id, _, _ := pGetDlgCtrlID.Call(f)
				envoyer(parent, wmCommand, id|cbnSelChange<<16, f)
				son("selection")
			}
			return true
		case "Edit":
			if st, _, _ := pGetWindowLongPtrW.Call(f, gwlStyle); st&esNumber != 0 {
				ajuster(f, dir)
				return true
			}
		case "Button":
			if st, _, _ := pGetWindowLongPtrW.Call(f, gwlStyle); st&0xF == 0x3 { // case à cocher
				envoyer(f, 0x00F5, 0, 0)
				return true
			}
		}
	}
	return false
}

var pGetDlgCtrlID = user32.NewProc("GetDlgCtrlID")

// Entrée = Lancer (ou le bouton qui a le focus), Échap = Arrêter.
func clavierPrincipal(m *msgW) bool {
	if m.message != wmKeyDown {
		return false
	}
	f, _, _ := pGetFocus.Call()
	switch m.wParam {
	case 0x0D:
		if classeDe(f) == "ComboBox" && envoyer(f, 0x0157, 0, 0) != 0 {
			return false
		}
		if f != btLancer && classeDe(f) == "Button" {
			if st, _, _ := pGetWindowLongPtrW.Call(f, gwlStyle); st&0xF == bsOwnerDraw {
				envoyer(f, 0x00F5, 0, 0)
				return true
			}
		}
		if v, _, _ := pIsWindowEnabled.Call(btLancer); v != 0 {
			lancer()
		}
		return true
	case 0x1B:
		if classeDe(f) == "ComboBox" && envoyer(f, 0x0157, 0, 0) != 0 {
			return false
		}
		if enCours {
			lancer()
			return true
		}
	}
	return navigationFleches(hwndMain, m)
}

// ---------- procédure de fenêtre ----------

var procFenetre = syscall.NewCallback(func(h, m, w, l uintptr) (res uintptr) {
	defer intercepter(fmt.Sprintf("message 0x%X", m), func(msg string) {
		boite("Eris Ezio's Launcher", msg+"\n\n"+T("detailLog"), 0x10)
		res = 0
	})
	switch uint32(m) {
	case wmEraseBkgnd:
		return 1
	case 0x02E0: // WM_DPICHANGED : la fenêtre change d'écran / d'échelle
		if d := int(w & 0xFFFF); d > 0 {
			dpiEchelle = float64(d) / 96
			echelle = dpiEchelle * float64(opts.zoom) / 100
		}
		r := (*RECT)(unsafe.Pointer(l))
		pSetWindowPos.Call(h, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
			swpNoZOrderFlag|swpNoActivate)
		appliquerEchelle()
		disposer()
		pInvalidateRect.Call(h, 0, 1)
		return 0
	case wmPaint:
		peindreFenetre(h)
		return 0
	case wmTimer:
		if w == timerFondu {
			alphaFondu += 40
			if alphaFondu >= 255 {
				pKillTimer.Call(h, timerFondu)
				st, _, _ := pGetWindowLongPtrW.Call(h, ^uintptr(19)) // GWL_EXSTYLE
				pSetWindowLongPtrW.Call(h, ^uintptr(19), st&^0x00080000)
				pInvalidateRect.Call(h, 0, 1)
			} else {
				pSetLayeredAttr.Call(h, 0, uintptr(alphaFondu), 2)
			}
		}
		return 0
	case wmActivate:
		if w&0xFFFF != 0 && !enCours {
			rafraichirSession()
		}
	case wmDrawItem:
		di := (*drawItem)(unsafe.Pointer(l))
		if di.hwndItem == btLancer {
			peindreBouton(di)
		} else {
			peindreBoutonGen(di)
		}
		return 1
	case wmCtlColorStat, wmCtlColorEdit, wmCtlColorLB, wmCtlColorBt:
		pSetTextColor.Call(w, cTexte)
		pSetBkColor.Call(w, cCarte)
		return brosseCarte
	case wmLButDown:
		x, y := lparamXY(l)
		clicCase(casesMain, x, y)
		return 0
	case wmCommand:
		id, code := int(w&0xFFFF), int((w>>16)&0xFFFF)
		if code == 0x0300 { // EN_CHANGE : met à jour le résumé du bouton
			pInvalidateRect.Call(btLancer, 0, 0)
		}
		commande(id, code)
		return 0
	case wmDropFiles:
		n, _, _ := pDragQueryFileW.Call(w, 0xFFFFFFFF, 0, 0)
		for i := uintptr(0); i < n && i < 3; i++ {
			buf := make([]uint16, 1024)
			pDragQueryFileW.Call(w, i, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			fichierDepose(syscall.UTF16ToString(buf))
		}
		pDragFinish.Call(w)
		return 0
	case msgFini:
		appliquerMesure()
		enCours = false
		relanceEnCours = false
		arret.Store(false)
		activer(true)
		pInvalidateRect.Call(btLancer, 0, 0)
		rafraichirSession()
		disposer()
		if erreurSession != "" {
			son("erreur")
			definirEtat(T("interrompu"))
			boite(T("interrompuT"), erreurSession, 0x10)
		}
		return 0
	case msgMaj:
		traiterMaj()
		return 0
	case msgDemarre:
		auDemarrage()
		return 0
	case wmDestroy:
		var r RECT
		pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
		glob["fenetreX"], glob["fenetreY"] = strconv.Itoa(int(r.Left)), strconv.Itoa(int(r.Top))
		ecrireReglagesGlobaux()
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, m, w, l)
	return r
})

func commande(id, code int) {
	clic := code == bnClicked
	switch {
	case id == idCombo && code == cbnSelChange:
		i := envoyer(cbEmu, cbGetCurSel, 0, 0)
		if int(i) >= 0 && int(i) < len(ordreProfils) && ordreProfils[i] != variante {
			sauverChamps()
			changerEmulateur(ordreProfils[i])
		}
	case (id == idTailleDS || id == idTaille || id == idEcran) && code == cbnSelChange:
		sauverChamps()
		pInvalidateRect.Call(btLancer, 0, 0)
	case id == idUnite && code == cbnSelChange:
		sauverChamps()
		pInvalidateRect.Call(btLancer, 0, 0)
	case id == idLangue && code == cbnSelChange:
		if i := int(envoyer(cbLangue, cbGetCurSel, 0, 0)); i >= 0 && i < len(langues) {
			changerLangue(langues[i])
		}
	case id == idEcran && code == 7: // CBN_DROPDOWN : liste à jour des écrans branchés
		remplirEcrans(ecranChoisi())
	case !clic:
	case id == idLancer:
		lancer()
	case id == idMoinsN, id == idPlusN:
		ajuster(edN, map[bool]int{true: -1, false: 1}[id == idMoinsN])
	case id == idMoinsL, id == idPlusL:
		ajuster(edL, map[bool]int{true: -1, false: 1}[id == idMoinsL])
	case id == idMoinsE, id == idPlusE:
		ajuster(edEcart, map[bool]int{true: -1, false: 1}[id == idMoinsE])
	case id == idDecal, id == idBot:
		son("selection")
		sauverChamps()
		redessiner()
	case id == idGrille:
		sauverChamps()
		dlgGrille()
	case id == idBiblio:
		if rom, e := dlgBibliotheque(); rom != "" {
			sauverChamps()
			if e != "" && e != variante {
				changerEmulateur(e)
			}
			cheminRom = rom
			attributions = nil
			noterJeu(rom, variante)
			definirEtat(T("romOk"))
			fichierChoisi()
		}
	case id == idOptions:
		sauverChamps()
		dlgOptions()
	case id == idAide:
		dlgGuide()
	case id == idOrdre:
		actionSession(false)
	case id == idRelancer:
		actionSession(true)
	case id == idRom:
		if p := ouvrirFichier(T("choisirRom"), filtreRom()); p != "" {
			cheminRom = p
			attributions = nil
			noterJeu(p, variante)
			fichierChoisi()
		}
	case id == idRomX:
		cheminRom = ""
		attributions = nil
		fichierChoisi()
	case id == idGba:
		if p := ouvrirFichier(T("choisirGba"), "ROM Game Boy Advance\x00*.gba\x00"+T("fTous")+"\x00*.*\x00\x00"); p != "" {
			cheminGba = p
			fichierChoisi()
		}
	case id == idGbaX:
		cheminGba = ""
		fichierChoisi()
	case id == idSav:
		if p := ouvrirFichier(T("choisirSav"), T("fSav")+"\x00*.sav;*.dsv;*.srm\x00"+T("fTous")+"\x00*.*\x00\x00"); p != "" {
			if dst, err := ajouterSauvegarde(p, cheminRom); err != nil {
				boite(T("savT"), err.Error(), 0x30)
			} else {
				attributions = []attribution{{sav: dst}}
				definirEtat(T("savPrete"))
			}
		}
		fichierChoisi()
	case id == idSavX:
		attributions = nil
		fichierChoisi()
	}
}

var brosseCarte uintptr

// Demande d'arrêt de l'ouverture des fenêtres (bouton ARRÊTER).
var arret atomic.Bool

// ---------- démarrage ----------

// Tâches lancées une fois la fenêtre affichée : bienvenue, nouveautés, copies des réglages,
// vérification des mises à jour.
func auDemarrage() {
	premiereFois := glob["bienvenue"] == "" && glob["dernier"] == "" // 1.x écrivait déjà « dernier »
	if premiereFois && len(fichiersReglages()) <= 1 && existe(filepath.Join(dossierCopiesReglages(), "Dernière copie", "ErisEzioLanceur.ini")) {
		if confirmer(T("restaurerT"), T("restaurerTrouve")) {
			n := restaurerReglages(filepath.Join(dossierCopiesReglages(), "Dernière copie"))
			rechargerTout()
			definirEtat(T("restaure", n))
			premiereFois = glob["bienvenue"] == ""
		}
	}
	ancienne := glob["derniereVersion"]
	if ancienne == "" && glob["dernier"] != "" && glob["bienvenue"] == "" {
		ancienne = "1.x" // mise à jour depuis une version 1
	}
	glob["bienvenue"] = "1"
	glob["derniereVersion"] = version
	ecrireReglagesGlobaux()
	if premiereFois {
		dlgBienvenue()
	} else if ancienne != "" && ancienne != version {
		notes := T("nouveautes200")
		if n := glob["notesMaj"]; n != "" && !strings.HasPrefix(version, "2.0.") {
			notes = strings.ReplaceAll(n, "\\n", "\n")
		}
		delete(glob, "notesMaj")
		ecrireReglagesGlobaux()
		dlgTexte(T("nouveautesT"), T("versionX", version), notes, []string{T("ok")})
	}
	copierReglages()
	if (opts.majAuto || opts.alerteEmu) && glob["derniereVerif"] != aujourdhui() {
		glob["derniereVerif"] = aujourdhui()
		ecrireReglagesGlobaux()
		verifierMaj(false)
	}
}

// Résultat de la vérification des mises à jour (fil de l'interface).
func traiterMaj() {
	info := majEnAttente
	majEnAttente = nil
	if info == nil {
		return
	}
	for k, v := range info.vus {
		glob["emuVu_"+k] = v
	}
	ecrireReglagesGlobaux()
	if r := info.launcher; r != nil && (info.manuel || glob["majIgnore"] != r.Tag) {
		notes := strings.TrimSpace(r.Notes)
		if notes == "" {
			notes = T("majPasDeNotes")
		}
		switch dlgTexte(T("majDispoT"), T("majDispo", r.Tag, version), notes, []string{T("majInstaller"), T("plusTard"), T("ignorer")}) {
		case 1:
			if _, url := exeDeRelease(r); url == "" {
				ouvrir(r.Page)
			} else {
				enCours, relanceEnCours = true, true
				activer(false)
				go func() {
					if err := installerMaj(r, definirEtat); err != nil {
						erreurSession = T("majEchec", err.Error())
						pPostMessageW.Call(hwndMain, msgFini, 0, 0)
						return
					}
					pPostMessageW.Call(hwndMain, 0x0010, 0, 0) // WM_CLOSE : la nouvelle version prend le relais
				}()
				return
			}
		case 3:
			glob["majIgnore"] = r.Tag
			ecrireReglagesGlobaux()
		}
	} else if info.manuel {
		if info.erreur != "" {
			definirEtat(T("majErreur"))
		} else {
			definirEtat(T("majAJour", version))
		}
	}
	for _, a := range info.emus {
		p := profils[a.cle]
		inst := a.installee
		if inst == "" {
			inst = "?"
		}
		switch dlgTexte(T("emuMajT", p.nom), T("emuMaj", p.nom, a.rel.Tag, inst), strings.TrimSpace(a.rel.Notes),
			[]string{T("telecharger"), T("plusTard"), T("ignorer")}) {
		case 1:
			ouvrir(a.rel.Page)
		case 3:
			glob["emuIgnore_"+a.cle] = a.rel.Tag
			ecrireReglagesGlobaux()
		}
	}
}

func main() {
	defer intercepter("démarrage", func(msg string) {
		boite("Eris Ezio's Launcher", msg+"\n\n"+T("detailLog"), 0x10)
	})
	journal("Démarrage v%s", version)
	for i, a := range os.Args {
		if a == "--apres-maj" && i+1 < len(os.Args) {
			finirMaj(os.Args[i+1])
		}
	}
	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(dpiAwarenessPerMonitorV2)
	} else {
		pSetProcessDPIAware.Call()
	}
	icc := [2]uint32{8, 0x0000FFFF}
	pInitCommonCtrlsEx.Call(uintptr(unsafe.Pointer(&icc[0])))
	hInst, _, _ = pGetModuleHandleW.Call(0)
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d > 0 {
			dpiEchelle = float64(d) / 96
		}
	}

	variante = "melonds"
	langue = langueSysteme()
	chargerOptions()
	if _, ok := profils[glob["dernier"]]; ok {
		variante = glob["dernier"]
	}
	for _, l := range langues {
		if l == glob["langue"] {
			langue = l
		}
	}
	echelle = dpiEchelle * float64(opts.zoom) / 100
	appliquerTheme()
	etatTexte = T("pret")
	emu = profils[variante]

	demanderFichier = func(nom string) string {
		p := ouvrirFichier(T("ouSeTrouve", nom), T("fProg")+"\x00*.exe;*.lnk\x00"+T("fTous")+"\x00*.*\x00\x00")
		if strings.HasSuffix(strings.ToLower(p), ".lnk") {
			p = resoudreRaccourci(p)
		}
		if !existe(p) {
			return ""
		}
		return p
	}
	confirmer = func(titre, texte string) bool {
		r, _, _ := pMessageBoxW.Call(pFenetreActive(), uintptr(unsafe.Pointer(u16(texte))), uintptr(unsafe.Pointer(u16(titre))), 0x24 /* YESNO|QUESTION */)
		return r == 6
	}

	iconeGrande, _, _ := pLoadImageW.Call(hInst, resIcone, 1, 0, 0, 0x40)
	curseur, _, _ := pLoadCursorW.Call(0, 32512)
	classe := u16("ErisEzioLauncher")
	wc := wndClassEx{lpfnWndProc: procFenetre, hInstance: hInst, hIcon: iconeGrande, hIconSm: iconeGrande,
		hCursor: curseur, lpszClassName: classe}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	sx, _, _ := pGetSystemMetrics.Call(0)
	sy, _, _ := pGetSystemMetrics.Call(1)
	x, y := int32(sx)/2-px(largeurClient)/2, int32(sy)/2-px(420)
	if y < 0 {
		y = 0
	}
	if fx, err1 := strconv.Atoi(glob["fenetreX"]); err1 == nil {
		if fy, err2 := strconv.Atoi(glob["fenetreY"]); err2 == nil {
			pt := uintptr(uint32(int32(fx)+40)) | uintptr(uint32(int32(fy)+20))<<32
			if mon, _, _ := pMonitorFromPoint.Call(pt, 0 /* MONITOR_DEFAULTTONULL */); mon != 0 {
				x, y = int32(fx), int32(fy)
			}
		}
	}
	exStyle := uintptr(wsExAccept)
	if opts.animations {
		exStyle |= 0x00080000 // WS_EX_LAYERED : fondu d'ouverture
	}
	hwndMain, _, _ = pCreateWindowExW.Call(exStyle, uintptr(unsafe.Pointer(classe)),
		uintptr(unsafe.Pointer(u16("Eris Ezio's Launcher"))),
		wsCaption|wsSysMenu|wsMinimizeBox|wsClipChildren,
		uintptr(x), uintptr(y), uintptr(px(largeurClient)), uintptr(px(700)), 0, 0, hInst, 0)
	pDragAcceptFiles.Call(hwndMain, 1)
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(hwndMain); d > 0 {
			dpiEchelle = float64(d) / 96
			echelle = dpiEchelle * float64(opts.zoom) / 100
		}
	}
	barreTitreTheme(hwndMain)
	appliquerEchelle()

	cbEmu = controle("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, idCombo, fNormal)
	for _, k := range ordreProfils {
		envoyer(cbEmu, cbAddString, 0, uintptr(unsafe.Pointer(u16(profils[k].nom))))
	}
	cbEcran = controle("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, idEcran, fNormal)
	edN = controle("EDIT", "20", esNumber|esAutoHScroll|wsTabStop, wsExClient, idN, fNormal)
	btMoinsN = boutonMain("−", idMoinsN, boutonNormal)
	btPlusN = boutonMain("+", idPlusN, boutonNormal)
	edL = controle("EDIT", "5", esNumber|esAutoHScroll|wsTabStop, wsExClient, idL, fNormal)
	btMoinsL = boutonMain("−", idMoinsL, boutonNormal)
	btPlusL = boutonMain("+", idPlusL, boutonNormal)
	bornesNombres[edN] = [2]int{1, maxFenetres}
	bornesNombres[edL] = [2]int{1, maxFenetres}
	dtDate = controle("SysDateTimePick32", "", wsTabStop, 0, 0, fNormal)
	envoyer(dtDate, dtmSetFormatW, 0, uintptr(unsafe.Pointer(u16(formatDate()))))
	dtHeure = controle("SysDateTimePick32", "", dtsTimeFormat|wsTabStop, 0, 0, fNormal)
	envoyer(dtHeure, dtmSetFormatW, 0, uintptr(unsafe.Pointer(u16("HH':'mm':'ss"))))
	edEcart = controle("EDIT", "1", esNumber|esAutoHScroll|wsTabStop, wsExClient, idEcart, fNormal)
	btMoinsE = boutonMain("−", idMoinsE, boutonNormal)
	btPlusE = boutonMain("+", idPlusE, boutonNormal)
	bornesNombres[edEcart] = [2]int{1, 999}
	cbUnite = controle("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, idUnite, fNormal)
	ckDecal = controle("BUTTON", "", 0x0003|wsTabStop, 0, idDecal, fNormal) // BS_AUTOCHECKBOX, libellé dessiné
	btGrille = boutonMain(T("grilleBtn"), idGrille, boutonNormal)
	cbTailleDS = controle("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, idTailleDS, fNormal)
	cbTaille = controle("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, idTaille, fNormal)
	for k := 1; k <= 8; k++ {
		envoyer(cbTaille, cbAddString, 0, uintptr(unsafe.Pointer(u16(fmt.Sprintf("x%d", k)))))
	}
	ckBot = controle("BUTTON", "", 0x0003|wsTabStop, 0, idBot, fNormal)
	btRom = boutonMain("…", idRom, boutonNormal)
	btRomX = boutonMain("×", idRomX, boutonNormal)
	btGba = boutonMain("…", idGba, boutonNormal)
	btGbaX = boutonMain("×", idGbaX, boutonNormal)
	btSav = boutonMain("…", idSav, boutonNormal)
	btSavX = boutonMain("×", idSavX, boutonNormal)
	btOrdre = boutonMain(T("ordreBtn"), idOrdre, boutonNormal)
	btRelancer = boutonMain(T("relancerCourt"), idRelancer, boutonPrincipal)
	btLancer = controle("BUTTON", "Lancer", bsOwnerDraw|wsTabStop, 0, idLancer, fGros)
	cbLangue = controle("COMBOBOX", "", cbsDropList|wsTabStop|wsVScroll, 0, idLangue, fPetit)
	for i, nom := range nomsLangues {
		envoyer(cbLangue, cbAddString, 0, uintptr(unsafe.Pointer(u16(nom))))
		if langues[i] == langue {
			envoyer(cbLangue, cbSetCurSel, uintptr(i), 0)
		}
	}
	btBiblio = boutonMain("\uE8F1", idBiblio, boutonIconeCarte)
	btOptions = boutonMain("\uE713", idOptions, boutonIcone)
	btAide = boutonMain("\uE897", idAide, boutonIcone)
	appliquerEchelle()

	chargerChamps()
	rafraichirSession()
	disposer()
	if opts.animations {
		pSetLayeredAttr.Call(hwndMain, 0, 0, 2)
		pShowWindow.Call(hwndMain, 5)
		pSetTimer.Call(hwndMain, timerFondu, 16, 0)
	} else {
		pShowWindow.Call(hwndMain, 5)
	}
	pSetFocusW.Call(btLancer)
	pPostMessageW.Call(hwndMain, msgDemarre, 0, 0)

	var m msgW
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if clavierPrincipal(&m) {
			continue
		}
		if d, _, _ := pIsDialogMessageW.Call(hwndMain, uintptr(unsafe.Pointer(&m))); d == 0 {
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		// La carte qui contient le contrôle actif s'allume (curseur façon DS).
		if f, _, _ := pGetFocus.Call(); f != dernierFocus {
			dernierFocus = f
			redessiner()
		}
	}
}
