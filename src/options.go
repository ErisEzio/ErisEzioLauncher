package main

// Réglages globaux du launcher (communs à tous les émulateurs), dans ErisEzioLanceur.ini.

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type optionsGlobales struct {
	theme       string // "clair", "sombre", "auto"
	couleur     int    // -1 = bleu Eris Ezio, 0 à 15 = couleurs de la DS
	zoom        int    // taille du texte et de l'interface : 100, 115, 130, 150
	sons        bool
	animations  bool
	pseudo      string
	intelligent bool   // attendre que chaque émulateur soit prêt
	priorite    string // "normale", "plus", "haute"
	sansBarre   bool   // retirer la barre de titre des émulateurs (expérimental)
	demanderSav bool   // fenêtre « quelle sauvegarde ? » au lancement
	majAuto     bool   // mises à jour du launcher au démarrage
	alerteEmu   bool   // nouvelles versions des émulateurs
}

func optionsParDefaut() optionsGlobales {
	return optionsGlobales{theme: "clair", couleur: -1, zoom: 100, sons: true, animations: true,
		pseudo: "Eris Ezio", intelligent: true, priorite: "plus", demanderSav: true, majAuto: true, alerteEmu: true}
}

var (
	opts = optionsParDefaut()
	glob = map[string]string{} // contenu brut de ErisEzioLanceur.ini
)

func dossierExe() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// Réglages communs : dernier émulateur, langue, options, position de la fenêtre…
func lireReglagesGlobaux() map[string]string {
	m := map[string]string{}
	if data, err := os.ReadFile(cheminChoix()); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok {
				m[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
	}
	return m
}

func chargerOptions() {
	glob = lireReglagesGlobaux()
	o := optionsParDefaut()
	b := func(cle string, def bool) bool {
		switch glob[cle] {
		case "1":
			return true
		case "0":
			return false
		}
		return def
	}
	if v := glob["theme"]; v == "clair" || v == "sombre" || v == "auto" {
		o.theme = v
	}
	if v, err := strconv.Atoi(glob["couleur"]); err == nil && v >= -1 && v < len(couleursDS) {
		o.couleur = v
	}
	if v, err := strconv.Atoi(glob["zoom"]); err == nil && (v == 100 || v == 115 || v == 130 || v == 150) {
		o.zoom = v
	}
	o.sons = b("sons", o.sons)
	o.animations = b("animations", o.animations)
	if v, ok := glob["pseudo"]; ok {
		o.pseudo = v
	}
	o.intelligent = b("lancementIntelligent", o.intelligent)
	if v := glob["priorite"]; v == "normale" || v == "plus" || v == "haute" {
		o.priorite = v
	}
	o.sansBarre = b("sansBarre", o.sansBarre)
	o.demanderSav = b("demanderSauvegarde", o.demanderSav)
	o.majAuto = b("majAuto", o.majAuto)
	o.alerteEmu = b("alerteEmulateurs", o.alerteEmu)
	opts = o
}

func bstr(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

// Écrit ErisEzioLanceur.ini (options + clés diverses déjà présentes dans glob).
func ecrireReglagesGlobaux() {
	glob["dernier"] = variante
	glob["langue"] = langue
	glob["theme"] = opts.theme
	glob["couleur"] = strconv.Itoa(opts.couleur)
	glob["zoom"] = strconv.Itoa(opts.zoom)
	glob["sons"] = bstr(opts.sons)
	glob["animations"] = bstr(opts.animations)
	glob["pseudo"] = opts.pseudo
	glob["lancementIntelligent"] = bstr(opts.intelligent)
	glob["priorite"] = opts.priorite
	glob["sansBarre"] = bstr(opts.sansBarre)
	glob["demanderSauvegarde"] = bstr(opts.demanderSav)
	glob["majAuto"] = bstr(opts.majAuto)
	glob["alerteEmulateurs"] = bstr(opts.alerteEmu)
	cles := make([]string, 0, len(glob))
	for k := range glob {
		cles = append(cles, k)
	}
	sort.Strings(cles)
	var b strings.Builder
	b.WriteString("[Eris Ezio's Launcher]\r\n")
	for _, k := range cles {
		b.WriteString(k + "=" + glob[k] + "\r\n")
	}
	_ = os.WriteFile(cheminChoix(), []byte(b.String()), 0644)
}

// ---------- copies automatiques des réglages ----------

var (
	pSHGetFolderPathW2 = shell32.NewProc("SHGetFolderPathW")
	pRedrawWindow      = user32.NewProc("RedrawWindow")
)

// Dossier « Documents\Eris Ezio's Launcher » (copies des réglages, bibliothèque de sauvegardes).
func dossierDocuments() string {
	buf := make([]uint16, 520)
	base := ""
	if r, _, _ := pSHGetFolderPathW2.Call(0, 0x05 /* CSIDL_PERSONAL */, 0, 0, uintptr(ptr16(buf))); r == 0 {
		base = utf16Chaine(buf)
	}
	if base == "" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, "Documents")
	}
	return filepath.Join(base, "Eris Ezio's Launcher")
}

func dossierCopiesReglages() string { return filepath.Join(dossierDocuments(), "Réglages") }

// Fichiers de réglages du launcher (à côté de l'exe).
func fichiersReglages() []string {
	l, _ := filepath.Glob(filepath.Join(dossierExe(), "*.ini"))
	return l
}

// Copie tous les .ini dans Documents : « Dernière copie » toujours à jour,
// plus une copie datée par jour (les 10 plus récentes sont gardées).
func copierReglages() {
	src := fichiersReglages()
	if len(src) == 0 {
		return
	}
	racine := dossierCopiesReglages()
	dernier := filepath.Join(racine, "Dernière copie")
	jour := filepath.Join(racine, aujourdhui())
	for _, d := range []string{dernier, jour} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return
		}
		for _, f := range src {
			if data, err := os.ReadFile(f); err == nil {
				_ = os.WriteFile(filepath.Join(d, filepath.Base(f)), data, 0644)
			}
		}
	}
	// Ménage : on garde les 10 copies datées les plus récentes.
	entrees, _ := os.ReadDir(racine)
	var dates []string
	for _, e := range entrees {
		if e.IsDir() && len(e.Name()) == 10 && e.Name()[4] == '-' {
			dates = append(dates, e.Name())
		}
	}
	sort.Strings(dates)
	for len(dates) > 10 {
		_ = os.RemoveAll(filepath.Join(racine, dates[0]))
		dates = dates[1:]
	}
}

// Restaure les .ini d'un dossier de copie à côté de l'exe.
func restaurerReglages(dossier string) int {
	l, _ := filepath.Glob(filepath.Join(dossier, "*.ini"))
	n := 0
	for _, f := range l {
		if data, err := os.ReadFile(f); err == nil {
			if os.WriteFile(filepath.Join(dossierExe(), filepath.Base(f)), data, 0644) == nil {
				n++
			}
		}
	}
	return n
}

// Réglages par défaut : options globales remises à zéro, réglages de l'émulateur courant
// effacés (les chemins de RunAsDate et de l'émulateur sont gardés).
func reglagesParDefaut() {
	copierReglages() // filet de sécurité
	l := langue
	opts = optionsParDefaut()
	langue = l
	for _, k := range []string{"fenetreX", "fenetreY"} {
		delete(glob, k)
	}
	ecrireReglagesGlobaux()
	ini := lireIni()
	garde := map[string]string{}
	for _, k := range []string{emu.cleIni, "RunAsDate", "rom", "romGBA"} {
		if v, ok := ini[k]; ok {
			garde[k] = v
		}
	}
	ecrireIni(garde)
}

func osStat(p string) (os.FileInfo, error) { return os.Stat(p) }
func mkdirTout(p string) error             { return os.MkdirAll(p, 0755) }
