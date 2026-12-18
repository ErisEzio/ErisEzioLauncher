package main

// Sauvegardes : bibliothèque par jeu (Documents\Eris Ezio's Launcher\Sauvegardes\<jeu>),
// copie automatique avant chaque lancement, et choix d'une sauvegarde pour toutes les
// fenêtres ou pour des fenêtres précises.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Extensions reconnues comme sauvegardes lors d'un glisser-déposer.
func estSauvegarde(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".sav", ".dsv", ".srm":
		return true
	}
	return false
}

// Fichier de sauvegarde que l'émulateur lit pour cette ROM : même dossier, même nom, en .sav.
// (DeSmuME : dossier Battery de l'émulateur, en .dsv.)
func cibleSauvegarde(rom, exeEmu string) string { return cibleSauvegardeProfil(rom, exeEmu, emu) }

func cibleSauvegardeProfil(rom, exeEmu string, p profilEmu) string {
	base := strings.TrimSuffix(rom, filepath.Ext(rom))
	if p.sauvegarde == "desmume" {
		return filepath.Join(filepath.Dir(exeEmu), "Battery", filepath.Base(base)+".dsv")
	}
	return base + ".sav"
}

func nomDossierJeu(rom string) string {
	n := strings.TrimSuffix(filepath.Base(rom), filepath.Ext(rom))
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '_'
		}
		return r
	}, n)
}

func dossierSauvegardesJeu(rom string) string {
	return filepath.Join(dossierDocuments(), "Sauvegardes", nomDossierJeu(rom))
}

// Sauvegardes rangées dans la bibliothèque du jeu (les plus récentes d'abord).
func listerSauvegardes(rom string) []string {
	if rom == "" {
		return nil
	}
	d := dossierSauvegardesJeu(rom)
	entrees, _ := os.ReadDir(d)
	type f struct {
		p string
		t time.Time
	}
	var l []f
	for _, e := range entrees {
		if e.IsDir() || !estSauvegarde(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		l = append(l, f{filepath.Join(d, e.Name()), info.ModTime()})
	}
	sort.Slice(l, func(a, b int) bool { return l[a].t.After(l[b].t) })
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = x.p
	}
	return out
}

// Copie une sauvegarde dans la bibliothèque du jeu (sauf si elle y est déjà).
func ajouterSauvegarde(src, rom string) (string, error) {
	if rom == "" {
		return "", errors.New(T("savRom"))
	}
	d := dossierSauvegardesJeu(rom)
	if strings.EqualFold(filepath.Clean(filepath.Dir(src)), filepath.Clean(d)) {
		return src, nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", errors.New(T("savLire", err.Error()))
	}
	if err := os.MkdirAll(d, 0755); err != nil {
		return "", err
	}
	nom := filepath.Base(src)
	dst := filepath.Join(d, nom)
	for k := 2; existe(dst); k++ {
		if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, data) {
			return dst, nil // déjà rangée
		}
		ext := filepath.Ext(nom)
		dst = filepath.Join(d, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(nom, ext), k, ext))
	}
	if err := os.WriteFile(dst, data, 0644); err != nil {
		return "", err
	}
	return dst, nil
}

// Copie automatique de la sauvegarde actuelle du jeu avant un lancement
// (dossier « Copies auto » du jeu, les 15 plus récentes sont gardées).
func copieAutoSauvegarde(rom, exeEmu string) string {
	if rom == "" || emu.sauvegarde == "" {
		return ""
	}
	cible := cibleSauvegarde(rom, exeEmu)
	data, err := os.ReadFile(cible)
	if err != nil || len(data) == 0 {
		return ""
	}
	d := filepath.Join(dossierSauvegardesJeu(rom), "Copies auto")
	if os.MkdirAll(d, 0755) != nil {
		return ""
	}
	l, _ := filepath.Glob(filepath.Join(d, "*"+filepath.Ext(cible)))
	sort.Strings(l)
	if len(l) > 0 { // pas de doublon si rien n'a changé depuis la dernière copie
		if old, err := os.ReadFile(l[len(l)-1]); err == nil && bytes.Equal(old, data) {
			return ""
		}
	}
	dst := filepath.Join(d, time.Now().Format("2006-01-02 15h04m05")+filepath.Ext(cible))
	if os.WriteFile(dst, data, 0644) != nil {
		return ""
	}
	l = append(l, dst)
	for len(l) > 15 {
		_ = os.Remove(l[0])
		l = l[1:]
	}
	return dst
}

// ---------- attributions : quelle sauvegarde pour quelles fenêtres ----------

type attribution struct {
	fenetres []int // numéros (1 = première fenêtre) ; nil = toutes les fenêtres
	sav      string
}

// Choix pour le prochain lancement (utilisé une seule fois, pour ne jamais réécraser la progression).
var attributions []attribution

// Lit « 1-3, 7, 10 » -> [1 2 3 7 10]. "" ou « toutes » -> nil.
func lireFenetres(s string, n int) ([]int, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || s == "*" || s == strings.ToLower(T("toutes")) {
		return nil, true
	}
	vu := map[int]bool{}
	var out []int
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		a, b, plage := strings.Cut(part, "-")
		x, err1 := strconv.Atoi(strings.TrimSpace(a))
		y := x
		var err2 error
		if plage {
			y, err2 = strconv.Atoi(strings.TrimSpace(b))
		}
		if err1 != nil || err2 != nil || x < 1 || y < x || y > maxFenetres {
			return nil, false
		}
		for k := x; k <= y; k++ {
			if !vu[k] && (n <= 0 || k <= n) {
				vu[k] = true
				out = append(out, k)
			}
		}
	}
	sort.Ints(out)
	return out, len(out) > 0
}

func texteFenetres(l []int) string {
	if l == nil {
		return T("toutes")
	}
	var parts []string
	for i := 0; i < len(l); {
		j := i
		for j+1 < len(l) && l[j+1] == l[j]+1 {
			j++
		}
		if j > i {
			parts = append(parts, fmt.Sprintf("%d-%d", l[i], l[j]))
		} else {
			parts = append(parts, strconv.Itoa(l[i]))
		}
		i = j + 1
	}
	return strings.Join(parts, ", ")
}

// Texte de la carte « Sauvegarde ».
func nomSav(s string) string {
	if s == "" {
		return T("savDuJeu")
	}
	return filepath.Base(s)
}

func texteAttributions() string {
	switch len(attributions) {
	case 0:
		return ""
	case 1:
		a := attributions[0]
		if a.fenetres == nil {
			return nomSav(a.sav)
		}
		return nomSav(a.sav) + "  ·  " + T("fenAbr") + " " + texteFenetres(a.fenetres)
	}
	return T("nSavs", len(attributions))
}

// Sauvegarde voulue pour la fenêtre i (1 = première) ; "" = celle du jeu.
func savPourFenetre(attrs []attribution, i int) string {
	choix := ""
	for _, a := range attrs {
		if a.fenetres == nil {
			choix = a.sav
		}
	}
	for _, a := range attrs {
		for _, k := range a.fenetres {
			if k == i {
				choix = a.sav
			}
		}
	}
	return choix
}

// Lit une sauvegarde au format attendu par l'émulateur courant.
func donneesSauvegarde(sav string) ([]byte, error) { return donneesSauvegardeMode(sav, emu.sauvegarde) }

func donneesSauvegardeMode(sav, mode string) ([]byte, error) {
	donnees, err := os.ReadFile(sav)
	if err != nil {
		return nil, errors.New(T("savLire", err.Error()))
	}
	dsv := strings.EqualFold(filepath.Ext(sav), ".dsv")
	if mode == "desmume" && !dsv {
		return nil, errors.New(T("savDsmOnly"))
	}
	if dsv && mode != "desmume" {
		if i := bytes.Index(donnees, []byte("|<--Snip above here")); i > 0 {
			donnees = donnees[:i]
		}
	}
	return donnees, nil
}

// Plan de sauvegardes d'une session : avant chaque fenêtre, la bonne sauvegarde est
// mise en place ; à la fin, celle du jeu revient (sauf si une seule sauvegarde vaut
// pour toutes les fenêtres : elle reste installée).
type planSav struct {
	cible    string
	origine  []byte // contenu d'origine (nil = pas de fichier)
	actuel   string // sauvegarde actuellement en place ("" = origine)
	toutes   bool
	actif    bool
	contenus map[string][]byte
	attrs    []attribution
}

func preparerPlanSav(rom, exeEmu string, n int) (*planSav, error) {
	p := &planSav{contenus: map[string][]byte{}}
	if len(attributions) == 0 || rom == "" || emu.sauvegarde == "" {
		return p, nil
	}
	p.attrs = append([]attribution(nil), attributions...)
	p.cible = cibleSauvegarde(rom, exeEmu)
	if d, err := os.ReadFile(p.cible); err == nil {
		p.origine = d
	}
	for _, a := range attributions {
		if a.sav == "" {
			continue
		}
		d, err := donneesSauvegarde(a.sav)
		if err != nil {
			return nil, err
		}
		p.contenus[a.sav] = d
	}
	p.toutes = len(attributions) == 1 && attributions[0].fenetres == nil
	p.actif = true
	_ = os.MkdirAll(filepath.Dir(p.cible), 0755)
	return p, nil
}

// Met en place la sauvegarde de la fenêtre i (1 = première). Renvoie son chemin ("" = celle du jeu).
func (p *planSav) avant(i int) (string, error) {
	if !p.actif {
		return "", nil
	}
	voulue := savPourFenetre(p.attrs, i)
	if voulue == p.actuel {
		return voulue, nil
	}
	var err error
	if voulue == "" {
		err = p.restaurerOrigine()
	} else {
		err = os.WriteFile(p.cible, p.contenus[voulue], 0644)
	}
	if err != nil {
		return "", errors.New(T("savInst", err.Error()))
	}
	journal("Sauvegarde fenêtre %d : %s", i, map[bool]string{true: "celle du jeu", false: voulue}[voulue == ""])
	p.actuel = voulue
	return voulue, nil
}

func (p *planSav) restaurerOrigine() error {
	if p.origine == nil {
		err := os.Remove(p.cible)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.WriteFile(p.cible, p.origine, 0644)
}

// Fin de session : la sauvegarde du jeu revient, sauf choix « toutes les fenêtres ».
func (p *planSav) fin() {
	if !p.actif || p.toutes || p.actuel == "" {
		return
	}
	if err := p.restaurerOrigine(); err == nil {
		p.actuel = ""
		journal("Sauvegarde du jeu remise en place")
	}
}

// Installe une sauvegarde pour une seule fenêtre relancée, puis remet l'ancienne.
func installerTemporaireProfil(sav, rom, exeEmu string, p profilEmu) (func(), error) {
	cible := cibleSauvegardeProfil(rom, exeEmu, p)
	_ = os.MkdirAll(filepath.Dir(cible), 0755)
	d, err := donneesSauvegardeMode(sav, p.sauvegarde)
	if err != nil {
		return nil, err
	}
	ancien, errLire := os.ReadFile(cible)
	if err := os.WriteFile(cible, d, 0644); err != nil {
		return nil, errors.New(T("savInst", err.Error()))
	}
	return func() {
		if errLire == nil {
			_ = os.WriteFile(cible, ancien, 0644)
		} else {
			_ = os.Remove(cible)
		}
	}, nil
}
