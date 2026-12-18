package main

// Mises à jour du launcher (GitHub Releases) et alertes de nouvelles versions des émulateurs.
// Une seule vérification par jour, au démarrage, sans rien garder en tâche de fond.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const depotLauncher = "ErisEzio/ErisEzioLauncher"

var depotsEmu = map[string]string{
	"melonds": "melonDS-emu/melonDS",
	"desmume": "TASEmulators/desmume",
	"vba":     "visualboyadvance-m/visualboyadvance-m",
	"mgba":    "mgba-emu/mgba",
	"azahar":  "azahar-emu/azahar",
}

type releaseGH struct {
	Tag    string `json:"tag_name"`
	Nom    string `json:"name"`
	Notes  string `json:"body"`
	Page   string `json:"html_url"`
	Assets []struct {
		Nom    string `json:"name"`
		URL    string `json:"browser_download_url"`
		Taille int64  `json:"size"`
	} `json:"assets"`
}

var clientHTTP = &http.Client{Timeout: 10 * time.Second}

func derniereRelease(depot string) (*releaseGH, error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+depot+"/releases/latest", nil)
	req.Header.Set("User-Agent", "ErisEzioLauncher/"+version)
	req.Header.Set("Accept", "application/vnd.github+json")
	r, err := clientHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub : %s", r.Status)
	}
	var rel releaseGH
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

var reChiffres = regexp.MustCompile(`\d+`)

func nombresVersion(s string) []int {
	var out []int
	for _, m := range reChiffres.FindAllString(s, 4) {
		v, _ := strconv.Atoi(m)
		out = append(out, v)
	}
	return out
}

// a > b ?
func plusRecente(a, b []int) bool {
	for i := 0; i < len(a) || i < len(b); i++ {
		x, y := 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// Exécutable de la release (ErisEzioLauncher2.1.0.exe), "" s'il n'y en a pas.
var reExe = regexp.MustCompile(`(?i)^ErisEzioLauncher[\d.]*\.exe$`)

func exeDeRelease(r *releaseGH) (nom, url string) {
	for _, a := range r.Assets {
		if reExe.MatchString(a.Nom) {
			return a.Nom, a.URL
		}
	}
	return "", ""
}

// Résultat d'une vérification (transmis au fil de l'interface).
type infoMaj struct {
	launcher *releaseGH
	emus     []alerteEmu
	manuel   bool
	erreur   string
	vus      map[string]string // dernière version vue de chaque émulateur
}

type alerteEmu struct {
	cle, installee string
	rel            *releaseGH
}

var majEnAttente *infoMaj

// Vérifie (dans un fil séparé) ; poste msgMaj à la fenêtre quand c'est fini.
func verifierMaj(manuel bool) {
	copie := map[string]string{}
	for k, v := range glob {
		copie[k] = v
	}
	go func() {
		defer intercepter("mise à jour", nil)
		info := &infoMaj{manuel: manuel, vus: map[string]string{}}
		if manuel || opts.majAuto {
			if rel, err := derniereRelease(depotLauncher); err == nil {
				if plusRecente(nombresVersion(rel.Tag), nombresVersion(version)) {
					info.launcher = rel
				}
			} else {
				info.erreur = err.Error()
				journal("Mise à jour : %s", err.Error())
			}
		}
		if manuel || opts.alerteEmu {
			info.emus = verifierEmulateurs(info.vus, copie)
		}
		majEnAttente = info
		pPostMessageW.Call(hwndMain, msgMaj, 0, 0)
	}()
}

// Version d'un exécutable (ressource VERSIONINFO), nil si absente.
func versionFichier(p string) []int {
	ver := syscall.NewLazyDLL("version.dll")
	taille, _, _ := ver.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(u16(p))), 0)
	if taille == 0 {
		return nil
	}
	buf := make([]byte, taille)
	if r, _, _ := ver.NewProc("GetFileVersionInfoW").Call(uintptr(unsafe.Pointer(u16(p))), 0, taille, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return nil
	}
	var fi uintptr
	var l uint32
	if r, _, _ := ver.NewProc("VerQueryValueW").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(u16(`\`))),
		uintptr(unsafe.Pointer(&fi)), uintptr(unsafe.Pointer(&l))); r == 0 || l < 52 {
		return nil
	}
	f := (*[13]uint32)(unsafe.Pointer(fi))
	ms, ls := f[2], f[3]
	v := []int{int(ms >> 16), int(ms & 0xFFFF), int(ls >> 16), int(ls & 0xFFFF)}
	if v[0] == 0 && v[1] == 0 && v[2] == 0 {
		return nil
	}
	for len(v) > 1 && v[len(v)-1] == 0 {
		v = v[:len(v)-1]
	}
	return v
}

func texteVersion(v []int) string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = strconv.Itoa(x)
	}
	return strings.Join(s, ".")
}

// Émulateurs utilisés (chemin connu dans leur .ini) dont une version plus récente existe.
func verifierEmulateurs(vus, glob map[string]string) []alerteEmu {
	var out []alerteEmu
	for _, cle := range ordreProfils {
		p := profils[cle]
		ini := lireIniDe(p)
		exe := ini[p.cleIni]
		if exe == "" || !existe(exe) {
			continue
		}
		rel, err := derniereRelease(depotsEmu[cle])
		if err != nil || rel.Tag == "" {
			continue
		}
		if glob["emuIgnore_"+cle] == rel.Tag {
			continue
		}
		installee := versionFichier(exe)
		nouvelle := false
		if installee != nil {
			nouvelle = plusRecente(nombresVersion(rel.Tag), installee)
		} else {
			vu := glob["emuVu_"+cle]
			nouvelle = vu != "" && vu != rel.Tag
			if vu == "" {
				vus[cle] = rel.Tag // première fois : on retient la version actuelle
			}
		}
		if nouvelle {
			out = append(out, alerteEmu{cle: cle, installee: texteVersion(installee), rel: rel})
		}
	}
	return out
}

// Lit le .ini d'un autre émulateur que celui affiché.
func lireIniDe(p profilEmu) map[string]string {
	m := map[string]string{}
	data, err := os.ReadFile(filepath.Join(dossierExe(), p.ini))
	if err != nil {
		return m
	}
	for _, l := range strings.Split(string(data), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok {
			m[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return m
}

// Télécharge la nouvelle version à côté de l'actuelle, la lance et ferme celle-ci.
// La nouvelle version supprime l'ancienne et met à jour les raccourcis (--apres-maj).
func installerMaj(rel *releaseGH, etat func(string)) error {
	nom, url := exeDeRelease(rel)
	if url == "" {
		return errors.New(T("majPasExe"))
	}
	dst := filepath.Join(dossierExe(), nom)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "ErisEzioLauncher/"+version)
	c := &http.Client{Timeout: 5 * time.Minute}
	r, err := c.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s", r.Status)
	}
	tmp := dst + ".telechargement"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	total := r.ContentLength
	var lu int64
	buf := make([]byte, 64<<10)
	dernier := time.Now()
	for {
		n, e := r.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return err
			}
			lu += int64(n)
			if total > 0 && time.Since(dernier) > 200*time.Millisecond {
				etat(T("majTelecharge", lu*100/total))
				dernier = time.Now()
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			f.Close()
			return e
		}
	}
	f.Close()
	if total > 0 && lu != total {
		os.Remove(tmp)
		return errors.New(T("majIncomplet"))
	}
	_ = os.Remove(dst)
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	moi, _ := os.Executable()
	if strings.EqualFold(moi, dst) {
		return errors.New(T("majIncomplet"))
	}
	glob["notesMaj"] = strings.ReplaceAll(strings.ReplaceAll(rel.Notes, "\r", ""), "\n", "\\n")
	ecrireReglagesGlobaux()
	journal("Mise à jour : %s téléchargé, redémarrage", nom)
	cmd := exec.Command(dst, "--apres-maj", moi)
	cmd.Dir = dossierExe()
	return cmd.Start()
}

// Après une mise à jour : supprime l'ancien exe et repointe les raccourcis vers le nouveau.
func finirMaj(ancien string) {
	go func() {
		moi, _ := os.Executable()
		for k := 0; k < 40; k++ {
			if os.Remove(ancien) == nil || !existe(ancien) {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		repointerRaccourcis(ancien, moi)
		majInstallation(moi)
	}()
}

// Raccourcis du Bureau et du menu Démarrer qui visaient l'ancien exe (un seul PowerShell).
func repointerRaccourcis(ancien, nouveau string) {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	corps := "{ $s=$w.CreateShortcut($_.FullName); if($s.TargetPath -ieq " + q(ancien) + "){ $s.TargetPath=" + q(nouveau) +
		"; $s.WorkingDirectory=" + q(filepath.Dir(nouveau)) + "; $s.IconLocation=" + q(nouveau+",0") + "; $s.Save() } }"
	script := "$w=New-Object -ComObject WScript.Shell;" +
		"Get-ChildItem -LiteralPath " + q(bureau()) + " -Filter *.lnk -ErrorAction SilentlyContinue | ForEach-Object " + corps + ";" +
		"Get-ChildItem -LiteralPath " + q(filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`)) +
		" -Filter *.lnk -Recurse -ErrorAction SilentlyContinue | ForEach-Object " + corps
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = c.Run()
}

func creerRaccourci(lnk, cible string) {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	script := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + q(lnk) + ");$s.TargetPath=" + q(cible) +
		";$s.WorkingDirectory=" + q(filepath.Dir(cible)) + ";$s.IconLocation=" + q(cible+",0") + ";$s.Save()"
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = c.Run()
}

// Met à jour la version affichée dans « Applications installées » (si installé avec le Setup).
func majInstallation(exe string) {
	cle := u16(`Software\Microsoft\Windows\CurrentVersion\Uninstall\ErisEzioLauncher`)
	var h uintptr
	if r, _, _ := advapi32.NewProc("RegOpenKeyExW").Call(0x80000001, uintptr(unsafe.Pointer(cle)), 0, 0x20006 /* KEY_WRITE */, uintptr(unsafe.Pointer(&h))); r != 0 {
		return
	}
	defer advapi32.NewProc("RegCloseKey").Call(h)
	ecrire := func(nom, val string) {
		v, _ := syscall.UTF16FromString(val)
		advapi32.NewProc("RegSetValueExW").Call(h, uintptr(unsafe.Pointer(u16(nom))), 0, 1, uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
	}
	ecrire("DisplayVersion", version)
	ecrire("DisplayIcon", exe+",0")
}

var pShellExecuteW = shell32.NewProc("ShellExecuteW")

// Ouvre une page web, un fichier ou un dossier.
func ouvrir(cible string) {
	pShellExecuteW.Call(hwndMain, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(cible))), 0, 0, 1)
}
