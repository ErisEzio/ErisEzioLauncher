package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Paramètres d'une session de lancement.
type session struct {
	emuCle               string
	runAsDate, emulateur string
	n, parLigne          int
	depart               time.Time
	rom, romGBA          string
	tailleW, tailleH     int32
	pasForce             int32
	ecran                string  // nom système de l'écran choisi ("" = le plus grand)
	ecart                int     // écart d'horloge entre deux fenêtres…
	unite                string  // …dans cette unité : s, min, h, j, mois, an
	facteur              float64 // taille des écrans DS/3DS (× 1.0 à × 4.0), 0 = taille de l'émulateur
	grilleOpt            optGrille
	plan                 *planSav
}

// Horloge de la fenêtre i (0 = départ).
func horloge(depart time.Time, i, ecart int, unite string) time.Time {
	k := i * ecart
	switch unite {
	case "s":
		return depart.Add(time.Duration(k) * time.Second)
	case "h":
		return depart.Add(time.Duration(k) * time.Hour)
	case "j":
		return depart.AddDate(0, 0, k)
	case "mois":
		return depart.AddDate(0, k, 0)
	case "an":
		return depart.AddDate(k, 0, 0)
	}
	return depart.Add(time.Duration(k) * time.Minute)
}

// Format court d'une horloge selon l'unité de l'écart.
func formatHorloge(t time.Time, unite string) string {
	switch unite {
	case "s":
		return t.Format("15:04:05")
	case "j", "mois", "an":
		return t.Format("02/01/2006")
	}
	return t.Format("15:04")
}

func dureeTexte(d time.Duration) string {
	s := int(d.Seconds() + 0.5)
	if s < 0 {
		s = 0
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// Prépare la session à partir du .ini de l'émulateur courant (réglages avancés).
func reglagesAvances(ini map[string]string, s *session) {
	if _, ok := ini["pasVertical"]; !ok {
		ini["pasVertical"] = "0"
	}
	if _, ok := ini["retoucheBordures"]; !ok {
		ini["retoucheBordures"] = "0"
	}
	if _, ok := ini["delaiLancement"]; !ok {
		ini["delaiLancement"] = "2"
	}
	retoucheBordures = ini["retoucheBordures"] == "1"
	delaiLancement = 2 * time.Second
	if v, err := strconv.ParseFloat(strings.ReplaceAll(ini["delaiLancement"], ",", "."), 64); err == nil && v >= 0 && v <= 60 {
		delaiLancement = time.Duration(v * float64(time.Second))
	}
	s.tailleW, s.tailleH = emu.clientW, emu.clientH
	if emu.cleIni == "mGBA" {
		// Taille choisie dans le launcher (x1 à x8) : écran GBA 240 x 160, Game Boy 160 x 144,
		// plus la barre de menus de mGBA (38 px).
		k := int32(tailleMgba(ini))
		bw, bh := int32(240), int32(160)
		if e := strings.ToLower(filepath.Ext(s.rom)); e == ".gb" || e == ".gbc" {
			bw, bh = 160, 144
		}
		s.tailleW, s.tailleH = bw*k, bh*k+38
		ini["tailleFenetre"] = fmt.Sprintf("%dx%d", s.tailleW, s.tailleH)
	} else if emu.clientW > 0 {
		// Taille par défaut (non personnalisée) : on suit le type de ROM.
		if v, ok := ini["tailleFenetre"]; !ok || v == "320x326" || v == "480x358" {
			ini["tailleFenetre"] = fmt.Sprintf("%dx%d", s.tailleW, s.tailleH)
		}
		var a, b int32
		if _, err := fmt.Sscanf(strings.ToLower(ini["tailleFenetre"]), "%dx%d", &a, &b); err == nil && a > 0 && b > 0 {
			s.tailleW, s.tailleH = a, b
		}
	}
	p, _ := strconv.Atoi(ini["pasVertical"])
	s.pasForce = int32(p)
}

// Arguments passés à RunAsDate pour une fenêtre.
func argsLancement(emulateur, rom, romGBA string, p profilEmu, bot []string, t time.Time) []string {
	args := []string{"/movetime", t.Format(`02\01\2006`), t.Format("15:04:05"), emulateur}
	args = append(args, bot...)
	if rom != "" {
		if romGBA != "" && p.gbaArg != "" {
			args = append(args, p.gbaArg+romGBA)
		}
		args = append(args, rom)
		if romGBA != "" && p.gbaArg == "" {
			args = append(args, romGBA)
		}
	}
	return args
}

func demarrerRunAsDate(runAsDate, emulateur string, args []string) error {
	cmd := exec.Command(runAsDate, args...)
	cmd.Dir = filepath.Dir(emulateur)
	if err := cmd.Start(); err != nil {
		var en syscall.Errno
		if errors.As(err, &en) && en == errorElevationRequired {
			return errors.New(T("radAdmin"))
		}
		return errors.New(T("radLance", err.Error()))
	}
	go cmd.Wait()
	return nil
}

// ---------- préparation d'une fenêtre : priorité, barre de titre, attente ----------

var (
	pSetPriorityClass       = kernel32.NewProc("SetPriorityClass")
	pWaitForInputIdle       = user32.NewProc("WaitForInputIdle")
	pGetWindowLongPtrW      = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW      = user32.NewProc("SetWindowLongPtrW")
	pGlobalMemoryStatusEx   = kernel32.NewProc("GlobalMemoryStatusEx")
	pK32GetProcessMemoryInf = kernel32.NewProc("K32GetProcessMemoryInfo")
)

const gwlStyle = ^uintptr(15) // GWL_STYLE (-16)

func ouvrirProcessus(h uintptr, acces uintptr) uintptr {
	pid := pidFenetre(h)
	if pid == 0 {
		return 0
	}
	hp, _, _ := pOpenProcess.Call(acces, 0, uintptr(pid))
	return hp
}

// Priorité de l'émulateur : normale, au-dessus de la normale, haute.
func appliquerPriorite(h uintptr, p string) {
	classe := uintptr(0)
	switch p {
	case "plus":
		classe = 0x8000 // ABOVE_NORMAL_PRIORITY_CLASS
	case "haute":
		classe = 0x80 // HIGH_PRIORITY_CLASS
	default:
		return
	}
	if hp := ouvrirProcessus(h, 0x0200 /* PROCESS_SET_INFORMATION */); hp != 0 {
		pSetPriorityClass.Call(hp, classe)
		pCloseHandle.Call(hp)
	}
}

// Retire la barre de titre et le cadre de la fenêtre de l'émulateur (option expérimentale).
func retirerBarreTitre(h uintptr) {
	st, _, _ := pGetWindowLongPtrW.Call(h, gwlStyle)
	nouveau := st &^ (0x00C00000 | 0x00040000) // WS_CAPTION | WS_THICKFRAME
	if nouveau == st {
		return
	}
	pSetWindowLongPtrW.Call(h, gwlStyle, nouveau)
	pSetWindowPos.Call(h, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrderFlag|swpNoActivate|0x0020 /* SWP_FRAMECHANGED */)
}

func preparerFenetre(h uintptr, sansBarre bool, priorite string) {
	appliquerPriorite(h, priorite)
	if sansBarre {
		retirerBarreTitre(h)
	}
}

// Lancement intelligent : attend que l'émulateur réponde, puis que sa fenêtre ne bouge plus.
func attendrePret(h uintptr) {
	if hp := ouvrirProcessus(h, 0x0400|0x00100000 /* QUERY_INFORMATION|SYNCHRONIZE */); hp != 0 {
		pWaitForInputIdle.Call(hp, 5000)
		pCloseHandle.Call(hp)
	}
	var avant RECT
	stable := time.Now()
	for fin := time.Now().Add(4 * time.Second); time.Now().Before(fin) && !arret.Load(); {
		r := rectClient(h)
		if r != avant {
			avant, stable = r, time.Now()
		} else if time.Since(stable) >= 600*time.Millisecond {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
}

type memStatus struct {
	dwLength                                               uint32
	dwMemoryLoad                                           uint32
	total, dispo, totalPage, dispoPage, totalVirt, dispoVirt, ext uint64
}

func memoireDispo() uint64 {
	var m memStatus
	m.dwLength = uint32(unsafe.Sizeof(m))
	if r, _, _ := pGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0
	}
	return m.dispo
}

// Mémoire utilisée par l'émulateur d'une fenêtre (octets, 0 = inconnue).
func memoireProcessus(h uintptr) uint64 {
	hp := ouvrirProcessus(h, processQueryLimitedInfo|0x0010 /* PROCESS_VM_READ */)
	if hp == 0 {
		return 0
	}
	defer pCloseHandle.Call(hp)
	var c struct {
		cb                                                                   uint32
		pageFaults                                                           uint32
		peakWS, ws, quotaPeakPaged, quotaPaged, quotaPeakNP, quotaNP, pf, pk uintptr
	}
	c.cb = uint32(unsafe.Sizeof(c))
	if r, _, _ := pK32GetProcessMemoryInf.Call(hp, uintptr(unsafe.Pointer(&c)), uintptr(c.cb)); r == 0 {
		return 0
	}
	return uint64(c.ws)
}

// Estimation de la mémoire d'une fenêtre, avant tout lancement (Mo).
func memoireEstimee(cle string) uint64 {
	switch cle {
	case "melonds":
		return 180
	case "desmume":
		return 120
	case "azahar":
		return 700
	case "mgba":
		return 80
	}
	return 60
}

// Demande de confirmation (fournie par l'interface).
var confirmer = func(titre, texte string) bool { return true }

// ---------- rangement ----------

// Remet chaque fenêtre à sa taille et à sa place, colle les zones d'affichage voisines
// et impose l'ordre d'empilement. Renvoie le nombre de fenêtres rangées.
func rangerFenetres(fen []uintptr, g grille, tw, th int32, sansBarre bool) int {
	ok := 0
	for i, h := range fen {
		if h == 0 {
			continue
		}
		if v, _, _ := pIsWindow.Call(h); v == 0 {
			continue
		}
		if sansBarre {
			retirerBarreTitre(h)
		}
		redimensionner(h, tw, th)
		x, y := g.position(i)
		placer(h, x, y)
		if col := i % g.Cols; col > 0 && fen[i-1] != 0 {
			if v, _, _ := pIsWindow.Call(fen[i-1]); v != 0 {
				var dx int32
				if g.Inverse {
					dx = rectClient(fen[i-1]).Left - rectClient(h).Right
				} else {
					dx = rectClient(fen[i-1]).Right - rectClient(h).Left
				}
				if dx != 0 {
					placer(h, rectVisible(h).Left+dx, y)
				}
			}
		}
		ok++
	}
	ordonnerPlans(fen)
	return ok
}

// Lance les fenêtres et les range. etat() reçoit les messages, avance(i, n) la progression.
func lancerSession(s session, etat func(string), avance func(int, int)) error {
	nomMelon = filepath.Base(s.emulateur)
	ecran := choisirEcran(s.ecran)
	zone := zoneGrille(ecran.RcWork, s.grilleOpt)

	connues := map[uintptr]bool{}
	for _, h := range fenetresMelon() {
		connues[h] = true // on ne touche pas aux émulateurs déjà ouverts
	}

	fen := make([]uintptr, s.n)
	var g grille
	grillePrete := false
	sauve := &sessionSauvee{Emu: s.emuCle, Exe: s.emulateur, RunAsDate: s.runAsDate, Rom: s.rom, RomGBA: s.romGBA,
		ArgsBot: append([]string(nil), argsBot...), Bot: botActif, BotClavier: botMgbaClavier,
		SansBarre: opts.sansBarre, Priorite: opts.priorite, Date: time.Now(), Fenetres: make([]fenSauvee, s.n)}
	if s.plan == nil {
		s.plan = &planSav{}
	}
	defer s.plan.fin()

	ouvertes := 0
	t0 := time.Now()
	memoireVue := false
	var botArgs []string
	if botActif {
		botArgs = argsBot
	}
	for i := 0; i < s.n; i++ {
		if arret.Load() {
			break
		}
		t := horloge(s.depart, i, s.ecart, s.unite)
		msg := T("fenetreN", i+1, s.n, t.Format("02/01/2006"), t.Format("15:04:05"))
		if i > 0 {
			moy := time.Since(t0) / time.Duration(i)
			msg += "  ·  " + T("reste", dureeTexte(moy*time.Duration(s.n-i)))
		}
		etat(msg)
		avance(i, s.n)

		savFen, err := s.plan.avant(i + 1)
		if err != nil {
			return err
		}
		args := argsLancement(s.emulateur, s.rom, s.romGBA, emu, botArgs, t)
		journal("Fenêtre %d/%d : RunAsDate %q", i+1, s.n, args)
		if err := demarrerRunAsDate(s.runAsDate, s.emulateur, args); err != nil {
			return err
		}

		h := attendreNouvelleFenetre(connues)
		if h == 0 {
			journal("Fenêtre %d/%d : aucune fenêtre %s détectée en 30 s", i+1, s.n, nomMelon)
			continue
		}
		journal("Fenêtre %d/%d : détectée", i+1, s.n)
		son("fenetre")
		connues[h] = true
		fen[i] = h
		sauve.Fenetres[i] = fenSauvee{Hwnd: uint64(h), Pid: pidFenetre(h), Horloge: t, Lancee: time.Now(), Sav: savFen}
		ouvertes++
		preparerFenetre(h, opts.sansBarre, opts.priorite)
		if opts.intelligent {
			attendrePret(h)
		} else {
			time.Sleep(700 * time.Millisecond) // laisse l'émulateur finir d'afficher sa fenêtre
		}
		redimensionner(h, s.tailleW, s.tailleH)

		if !grillePrete && s.facteur > 0 && emu.totalW > 0 {
			// Taille choisie, à l'échelle de l'émulateur (× 2 = « 2x » de melonDS) : la 1re fenêtre
			// est amenée sur l'écran choisi et passée devant pour mesurer ses barres en pixels réels.
			placer(h, zone.Left, zone.Top)
			auPremierPlan(h)
			time.Sleep(300 * time.Millisecond)
			barres := hauteurBarres(h)
			if barres < 0 {
				barres = 0
			}
			k := echelleEcran(h)
			s.tailleW = int32(emu.totalW*s.facteur*k + 0.5)
			s.tailleH = barres + int32(emu.totalH*s.facteur*k+0.5)
			journal("Taille × %.1f : zone d'affichage %dx%d (barres %d px, échelle Windows %.2f)", s.facteur, s.tailleW, s.tailleH, barres, k)
			redimensionner(h, s.tailleW, s.tailleH)
			time.Sleep(300 * time.Millisecond)
		}

		if !grillePrete {
			r := rectVisible(h)
			w0, h0 := r.Right-r.Left, r.Bottom-r.Top
			if w0 < 50 || h0 < 50 {
				w0, h0 = 512, 880
			}
			pas := s.pasForce
			if pas == 0 && emu.pasMesure {
				pas = pasEcranHaut(h, r)
				journal("Décalage entre lignes mesuré : %d px (fenêtre %dx%d)", pas, w0, h0)
			} else if pas == 0 && emu.totalH > 0 {
				// melonDS / Azahar : la 1re fenêtre est placée et passée devant, puis mesurée au pixel.
				placer(h, zone.Left, zone.Top)
				auPremierPlan(h)
				time.Sleep(300 * time.Millisecond)
				r = rectVisible(h)
				w0, h0 = r.Right-r.Left, r.Bottom-r.Top
				pas = mesurerPas(h)
			}
			g = calculerGrille(s.n, s.parLigne, w0, h0, zone, pas, s.grilleOpt, emu.decalage)
			grillePrete = true
			sauve.TailleW, sauve.TailleH = s.tailleW, s.tailleH
			memoriserMesure(s.emuCle, w0, h0, g.PasY)
		}

		// Mémoire : après la 1re fenêtre, on vérifie que les suivantes tiendront.
		if !memoireVue && s.n > 1 {
			memoireVue = true
			if ws, dispo := memoireProcessus(h), memoireDispo(); ws > 0 && dispo > 0 {
				besoin := ws * uint64(s.n-1-i)
				journal("Mémoire : %d Mo par fenêtre, %d Mo encore nécessaires, %d Mo disponibles", ws>>20, besoin>>20, dispo>>20)
				if besoin > dispo*9/10 && !confirmer(T("memoireT"), T("memoireSuite", ws>>20, s.n, besoin>>20, dispo>>20)) {
					arret.Store(true)
				}
			}
		}

		x, y := g.position(i)
		placer(h, x, y)
		ordonnerPlans(fen[:i+1])
		sauve.Grille = g
		ecrireSessionSauvee(sauve)
		if i < s.n-1 {
			attente := delaiLancement
			if opts.intelligent {
				attente = 400 * time.Millisecond
			}
			for fin := time.Now().Add(attente); time.Now().Before(fin) && !arret.Load(); {
				time.Sleep(100 * time.Millisecond)
			}
		}
	}
	avance(s.n, s.n)

	if !grillePrete {
		if arret.Load() {
			etat(T("arretAucune"))
			return nil
		}
		return errors.New(T("aucuneDetectee", emu.nom))
	}

	// Dernière passe : tout remettre en place et coller les zones d'affichage.
	etat(T("rangement"))
	time.Sleep(1500 * time.Millisecond)
	s.plan.fin() // le dernier émulateur a lu sa sauvegarde : celle du jeu revient
	ok := rangerFenetres(fen, g, s.tailleW, s.tailleH, opts.sansBarre)
	if s.facteur > 0 && emu.totalW > 0 && corrigerBarres(fen, &s.tailleW, &s.tailleH) {
		ok = rangerFenetres(fen, g, s.tailleW, s.tailleH, opts.sansBarre)
		if s.facteur > 0 && emu.totalW > 0 && corrigerBarres(fen, &s.tailleW, &s.tailleH) {
			ok = rangerFenetres(fen, g, s.tailleW, s.tailleH, opts.sansBarre)
		}
		sauve.TailleW, sauve.TailleH = s.tailleW, s.tailleH
		ecrireSessionSauvee(sauve)
	}
	if botActif && botMgbaClavier && !arret.Load() {
		etat(T("botChargement"))
		time.Sleep(1500 * time.Millisecond) // le temps que les jeux démarrent
		chargerScriptMgbaClavier(fen)
	}
	if botActif {
		masquerFenetresBot()
	}
	ecrireSessionSauvee(sauve)
	lignes := (s.n + g.Cols - 1) / g.Cols
	fin := horloge(s.depart, s.n-1, s.ecart, s.unite)
	arrete := arret.Load()

	// Les émulateurs reprennent parfois leur propre taille ou passent devant en démarrant
	// le jeu (ex. melonDS repasse en « 2x ») : on remet tout en ordre à 2, 5 et 9 s.
	for k, d := range []time.Duration{2 * time.Second, 3 * time.Second, 4 * time.Second, 5 * time.Second} {
		etat(T("verification", k+1, 4))
		time.Sleep(d)
		ok = rangerFenetres(fen, g, s.tailleW, s.tailleH, opts.sansBarre)
		if botActif {
			masquerFenetresBot()
		}
	}
	journal("Vérifications de taille, de place et d'ordre terminées")
	if arrete {
		etat(T("arretN", ouvertes, s.n) + "  " + T("peutFermer"))
		return nil
	}
	_ = lignes
	etat(T("termine2", ok, s.n, formatHorloge(s.depart, s.unite), formatHorloge(fin, s.unite)))
	son("fini")
	return nil
}

// Barres noires autour des écrans DS / 3DS (taille × 1.0 à × 4.0) : l'émulateur garde les
// proportions des écrans, donc une zone d'affichage un peu trop haute (ou trop large) donne des
// bandes noires en haut et en bas (ou sur les côtés). On les mesure sur une fenêtre passée devant,
// puis on retire exactement leur hauteur à toutes les fenêtres. Renvoie true si la taille a changé.
func corrigerBarres(fen []uintptr, tw, th *int32) bool {
	var h uintptr
	for i := len(fen) - 1; i >= 0; i-- {
		if fen[i] != 0 {
			if v, _, _ := pIsWindow.Call(fen[i]); v != 0 {
				h = fen[i]
				break
			}
		}
	}
	if h == 0 {
		return false
	}
	auPremierPlan(h)
	time.Sleep(250 * time.Millisecond)
	defer ordonnerPlans(fen)
	barres := hauteurBarres(h)
	if barres < 0 {
		return false
	}
	c := rectClient(h)
	haut, bas, gauche, droite := bandesNoires(RECT{c.Left, c.Top + barres, c.Right, c.Bottom})
	W, H := c.Right-c.Left, c.Bottom-c.Top-barres
	change := false
	// Bandes symétriques et raisonnables (un écran tout noir, pendant le démarrage, est ignoré).
	if haut >= 2 && bas >= 2 && abs32(haut-bas) <= 3 && haut+bas < H/4 {
		*th -= haut + bas
		change = true
	}
	if gauche >= 2 && droite >= 2 && abs32(gauche-droite) <= 3 && gauche+droite < W/4 {
		*tw -= gauche + droite
		change = true
	}
	if change {
		journal("Bandes noires corrigées : haut %d, bas %d, gauche %d, droite %d px -> zone d'affichage %dx%d", haut, bas, gauche, droite, *tw, *th)
	}
	return change
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// Épaisseur des bandes noires (noir pur) en haut, en bas, à gauche et à droite d'une zone de l'écran.
func bandesNoires(z RECT) (haut, bas, gauche, droite int32) {
	dc, _, _ := pGetDCm.Call(0)
	if dc == 0 {
		return
	}
	defer pReleaseDCm.Call(0, dc)
	noir := func(x, y int32) bool {
		p, _, _ := pGetPixelm.Call(dc, uintptr(x), uintptr(y))
		return p&0xFFFFFF == 0
	}
	W, H := z.Right-z.Left, z.Bottom-z.Top
	if W < 40 || H < 40 {
		return
	}
	ligneNoire := func(y int32) bool {
		for k := int32(1); k <= 7; k++ {
			if !noir(z.Left+W*k/8, y) {
				return false
			}
		}
		return true
	}
	colonneNoire := func(x int32) bool {
		for k := int32(1); k <= 7; k++ {
			if !noir(x, z.Top+H*k/8) {
				return false
			}
		}
		return true
	}
	for haut < H/3 && ligneNoire(z.Top+haut) {
		haut++
	}
	for bas < H/3 && ligneNoire(z.Bottom-1-bas) {
		bas++
	}
	for gauche < W/3 && colonneNoire(z.Left+gauche) {
		gauche++
	}
	for droite < W/3 && colonneNoire(z.Right-1-droite) {
		droite++
	}
	return
}

// Garde la dernière taille mesurée (pour l'aperçu de la grille), écrite par le fil de l'interface.
var (
	mesureEnAttente [2]string
	verrouMesure    sync.Mutex
)

func memoriserMesure(cle string, w, h, pas int32) {
	verrouMesure.Lock()
	mesureEnAttente = [2]string{"mesure_" + cle, fmt.Sprintf("%dx%dx%d", w, h, pas)}
	verrouMesure.Unlock()
}

func appliquerMesure() {
	verrouMesure.Lock()
	m := mesureEnAttente
	mesureEnAttente = [2]string{}
	verrouMesure.Unlock()
	if m[0] != "" {
		glob[m[0]] = m[1]
		ecrireReglagesGlobaux()
	}
}

// Décalage vertical qui laisse tout l'écran du haut visible, mesuré sur la fenêtre :
// hauteur visible jusqu'au bas de la zone d'affichage, moins l'écran du bas
// (largeur x 192/256). Tient compte de la barre d'outils de DeSmuME.
func pasEcranHaut(h uintptr, vis RECT) int32 {
	c := rectClient(h)
	largeur := c.Right - c.Left
	if largeur < 50 {
		return 0
	}
	ecranBas := int32(float64(largeur)*192/256 + 0.5)
	pas := c.Bottom - vis.Top - ecranBas
	if pas < 50 || pas >= vis.Bottom-vis.Top {
		return 0 // mesure incohérente : on garde le calcul habituel
	}
	return pas
}

// Facteur de taille des fenêtres mGBA choisi dans le launcher (1 à 8, 2 par défaut).
func tailleMgba(ini map[string]string) int {
	if k, err := strconv.Atoi(ini["tailleMgba"]); err == nil && k >= 1 && k <= 8 {
		return k
	}
	return 2
}

// ---------- session enregistrée : relancer une fenêtre, remettre en ordre ----------

type fenSauvee struct {
	Hwnd    uint64    `json:"hwnd"`
	Pid     uint32    `json:"pid"`
	Horloge time.Time `json:"horloge"` // horloge de la fenêtre au moment de son lancement
	Lancee  time.Time `json:"lancee"`  // heure réelle du lancement
	Sav     string    `json:"sav"`     // sauvegarde utilisée ("" = celle du jeu)
}

type sessionSauvee struct {
	Emu, Exe, RunAsDate, Rom, RomGBA string
	ArgsBot                          []string
	Bot, BotClavier                  bool
	TailleW, TailleH                 int32
	Grille                           grille
	SansBarre                        bool
	Priorite                         string
	Date                             time.Time
	Fenetres                         []fenSauvee
}

func cheminSessionSauvee() string { return filepath.Join(dossierExe(), "ErisEzioSession.json") }

func ecrireSessionSauvee(s *sessionSauvee) {
	if data, err := json.MarshalIndent(s, "", "  "); err == nil {
		_ = os.WriteFile(cheminSessionSauvee(), data, 0644)
	}
}

func lireSessionSauvee() *sessionSauvee {
	data, err := os.ReadFile(cheminSessionSauvee())
	if err != nil {
		return nil
	}
	var s sessionSauvee
	if json.Unmarshal(data, &s) != nil || len(s.Fenetres) == 0 || s.Grille.Cols == 0 {
		return nil
	}
	if _, ok := profils[s.Emu]; !ok {
		return nil
	}
	return &s
}

// La fenêtre enregistrée est-elle toujours ouverte (même fenêtre, même processus) ?
func (f fenSauvee) vivante() bool {
	h := uintptr(f.Hwnd)
	if h == 0 {
		return false
	}
	if v, _, _ := pIsWindow.Call(h); v == 0 {
		return false
	}
	return pidFenetre(h) == f.Pid
}

func (s *sessionSauvee) vivantes() (fen []uintptr, n int) {
	fen = make([]uintptr, len(s.Fenetres))
	for i, f := range s.Fenetres {
		if f.vivante() {
			fen[i] = uintptr(f.Hwnd)
			n++
		}
	}
	return
}

// Remet les fenêtres de la session à leur taille, leur place et leur ordre, sans relancer.
func remettreEnOrdre(s *sessionSauvee) int {
	fen, _ := s.vivantes()
	ok := rangerFenetres(fen, s.Grille, s.TailleW, s.TailleH, s.SansBarre)
	if s.Bot {
		masquerFenetresBotDe(profils[s.Emu].cleIni)
	}
	return ok
}

// Ferme une fenêtre d'émulateur (comme la croix) et attend jusqu'à 6 s.
func fermerFenetre(h uintptr) bool {
	pPostMessageW.Call(h, 0x0010 /* WM_CLOSE */, 0, 0)
	for fin := time.Now().Add(6 * time.Second); time.Now().Before(fin); {
		if v, _, _ := pIsWindow.Call(h); v == 0 {
			return true
		}
		time.Sleep(150 * time.Millisecond)
	}
	return false
}

// Relance la fenêtre k (0 = première) à sa place, avec son horloge avancée du temps
// écoulé depuis son lancement. La fenêtre doit être fermée.
func relancerFenetre(s *sessionSauvee, k int, etat func(string)) error {
	p := profils[s.Emu]
	f := &s.Fenetres[k]
	if f.vivante() {
		return errors.New(T("encoreOuverte", k+1))
	}
	if f.Horloge.IsZero() {
		return errors.New(T("jamaisOuverte", k+1))
	}
	nomMelon = filepath.Base(s.Exe)
	t := f.Horloge.Add(time.Since(f.Lancee))
	etat(T("relanceN", k+1, t.Format("02/01/2006"), t.Format("15:04:05")))
	journal("Relance de la fenêtre %d : horloge %s", k+1, t.Format("02/01/2006 15:04:05"))

	connues := map[uintptr]bool{}
	for _, h := range fenetresMelon() {
		connues[h] = true
	}
	var remettre func()
	if f.Sav != "" && s.Rom != "" && p.sauvegarde != "" {
		r, err := installerTemporaireProfil(f.Sav, s.Rom, s.Exe, p)
		if err != nil {
			return err
		}
		remettre = r
	}
	defer func() {
		if remettre != nil {
			remettre()
		}
	}()
	var bot []string
	if s.Bot {
		bot = s.ArgsBot
	}
	if err := demarrerRunAsDate(s.RunAsDate, s.Exe, argsLancement(s.Exe, s.Rom, s.RomGBA, p, bot, t)); err != nil {
		return err
	}
	h := attendreNouvelleFenetre(connues)
	if h == 0 {
		return errors.New(T("aucuneDetectee", p.nom))
	}
	preparerFenetre(h, s.SansBarre, s.Priorite)
	attendrePret(h)
	*f = fenSauvee{Hwnd: uint64(h), Pid: pidFenetre(h), Horloge: t, Lancee: time.Now(), Sav: f.Sav}
	ecrireSessionSauvee(s)
	time.Sleep(time.Second)
	if remettre != nil {
		remettre()
		remettre = nil
	}
	remettreEnOrdre(s)
	if s.Bot && s.BotClavier {
		etat(T("botChargement"))
		time.Sleep(1500 * time.Millisecond)
		chargerScriptMgbaClavier([]uintptr{h})
	}
	for _, d := range []time.Duration{2 * time.Second, 3 * time.Second} {
		etat(T("verification", 1, 1))
		time.Sleep(d)
		remettreEnOrdre(s)
	}
	etat(T("relanceFaite", k+1, t.Format("15:04:05")))
	son("fini")
	return nil
}
