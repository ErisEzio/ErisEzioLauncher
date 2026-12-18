// Installateur d'Eris Ezio's Launcher : installe pour l'utilisateur (sans droits administrateur),
// crée les raccourcis, ajoute la désinstallation dans « Applications installées ».
// Copié dans le dossier d'installation sous le nom Desinstaller.exe, il sert aussi à désinstaller.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const version = "2.0.1"

//go:embed payload/ErisEzioLauncher.exe
var launcherExe []byte

//go:embed payload/Guide_Launcher_Bot_Peche.pdf
var guidePDF []byte

func init() { runtime.LockOSThread() }

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW   = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pShowWindow         = user32.NewProc("ShowWindow")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pLoadImageW         = user32.NewProc("LoadImageW")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pGetDpiForSystem    = user32.NewProc("GetDpiForSystem")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pFillRect           = user32.NewProc("FillRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pDrawIconEx         = user32.NewProc("DrawIconEx")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pSetProcessDpiAware = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pSHGetFolderPathW   = shell32.NewProc("SHGetFolderPathW")
	pSHBrowseForFolderW = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDL   = shell32.NewProc("SHGetPathFromIDListW")
	pCoTaskMemFree      = ole32.NewProc("CoTaskMemFree")
	pCoInitialize       = ole32.NewProc("CoInitialize")
	pRegCreateKeyExW    = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValueExW     = advapi32.NewProc("RegSetValueExW")
	pRegCloseKey        = advapi32.NewProc("RegCloseKey")
	pRegDeleteTreeW     = advapi32.NewProc("RegDeleteTreeW")
	pRegGetValueW       = advapi32.NewProc("RegGetValueW")
)

const cleDesinst = `Software\Microsoft\Windows\CurrentVersion\Uninstall\ErisEzioLauncher`

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func u(s string) uintptr   { return uintptr(unsafe.Pointer(u16(s))) }

var echelle = 1.0

func px(v int) uintptr { return uintptr(int32(float64(v)*echelle + 0.5)) }

// ---------- textes (8 langues : fr, en, de, it, ru, ja, es, pt) ----------

var langue = 0

func langueSysteme() int {
	id, _, _ := kernel32.NewProc("GetUserDefaultUILanguage").Call()
	switch id & 0x3FF {
	case 0x0C:
		return 0
	case 0x07:
		return 2
	case 0x10:
		return 3
	case 0x19:
		return 4
	case 0x11:
		return 5
	case 0x0A:
		return 6
	case 0x16:
		return 7
	}
	return 1
}

var textes = map[string][8]string{
	"titre":     {"Installation", "Setup", "Installation", "Installazione", "Установка", "インストール", "Instalación", "Instalação"},
	"intro":     {"Le launcher s'installe pour toi seul, sans droits administrateur.", "The launcher is installed for you only, no administrator rights needed.", "Der Launcher wird nur für dich installiert, ohne Administratorrechte.", "Il launcher si installa solo per te, senza diritti di amministratore.", "Лаунчер устанавливается только для вас, без прав администратора.", "ランチャーはあなた専用に、管理者権限なしでインストールされます。", "El launcher se instala solo para ti, sin derechos de administrador.", "O launcher é instalado só para ti, sem direitos de administrador."},
	"dossier":   {"DOSSIER D'INSTALLATION", "INSTALL FOLDER", "INSTALLATIONSORDNER", "CARTELLA DI INSTALLAZIONE", "ПАПКА УСТАНОВКИ", "インストール先", "CARPETA DE INSTALACIÓN", "PASTA DE INSTALAÇÃO"},
	"bureau":    {"Raccourci sur le Bureau", "Desktop shortcut", "Verknüpfung auf dem Desktop", "Collegamento sul desktop", "Ярлык на рабочем столе", "デスクトップにショートカット", "Acceso directo en el escritorio", "Atalho no ambiente de trabalho"},
	"demarrer":  {"Raccourci dans le menu Démarrer", "Start menu shortcut", "Verknüpfung im Startmenü", "Collegamento nel menu Start", "Ярлык в меню «Пуск»", "スタートメニューにショートカット", "Acceso directo en el menú Inicio", "Atalho no menu Iniciar"},
	"importer":  {"Reprendre les réglages d'une ancienne version…", "Import settings from an older version…", "Einstellungen einer älteren Version übernehmen…", "Importa le impostazioni di una versione precedente…", "Перенести настройки старой версии…", "以前のバージョンの設定を引き継ぐ…", "Importar los ajustes de una versión anterior…", "Importar as definições de uma versão anterior…"},
	"lancer":    {"Lancer le launcher à la fin", "Start the launcher when done", "Launcher am Ende starten", "Avvia il launcher alla fine", "Запустить лаунчер после установки", "完了後にランチャーを起動", "Iniciar el launcher al terminar", "Iniciar o launcher no fim"},
	"installer": {"Installer", "Install", "Installieren", "Installa", "Установить", "インストール", "Instalar", "Instalar"},
	"annuler":   {"Annuler", "Cancel", "Abbrechen", "Annulla", "Отмена", "キャンセル", "Cancelar", "Cancelar"},
	"choisir":   {"Choisis le dossier", "Choose the folder", "Ordner wählen", "Scegli la cartella", "Выберите папку", "フォルダーを選択", "Elige la carpeta", "Escolhe a pasta"},
	"ancien":    {"Choisis le dossier de ton ancien launcher (celui qui contient ses fichiers .ini)", "Choose your old launcher folder (the one with its .ini files)", "Ordner des alten Launchers wählen (mit seinen .ini-Dateien)", "Scegli la cartella del vecchio launcher (quella con i file .ini)", "Выберите папку старого лаунчера (с файлами .ini)", "古いランチャーのフォルダー（.ini ファイルがある場所）を選択", "Elige la carpeta de tu antiguo launcher (la que tiene sus .ini)", "Escolhe a pasta do launcher antigo (a que tem os .ini)"},
	"fini":      {"Installation terminée !", "Installation complete!", "Installation abgeschlossen!", "Installazione completata!", "Установка завершена!", "インストールが完了しました！", "¡Instalación terminada!", "Instalação concluída!"},
	"importes":  {"%d fichier(s) de réglages repris.", "%d settings file(s) imported.", "%d Einstellungsdatei(en) übernommen.", "%d file di impostazioni importati.", "Перенесено файлов настроек: %d.", "%d 個の設定ファイルを引き継ぎました。", "%d archivo(s) de ajustes importados.", "%d ficheiro(s) de definições importados."},
	"erreur":    {"L'installation a échoué :\n%s\n\nSi le launcher est ouvert, ferme-le puis recommence.", "Installation failed:\n%s\n\nIf the launcher is open, close it and try again.", "Installation fehlgeschlagen:\n%s\n\nFalls der Launcher offen ist, schließen und erneut versuchen.", "Installazione non riuscita:\n%s\n\nSe il launcher è aperto, chiudilo e riprova.", "Ошибка установки:\n%s\n\nЕсли лаунчер открыт, закройте его и повторите.", "インストールに失敗しました：\n%s\n\nランチャーが開いている場合は閉じてからやり直してください。", "La instalación falló:\n%s\n\nSi el launcher está abierto, ciérralo y vuelve a intentarlo.", "A instalação falhou:\n%s\n\nSe o launcher estiver aberto, fecha-o e tenta de novo."},
	"desinstQ":  {"Désinstaller Eris Ezio's Launcher ?", "Uninstall Eris Ezio's Launcher?", "Eris Ezio's Launcher deinstallieren?", "Disinstallare Eris Ezio's Launcher?", "Удалить Eris Ezio's Launcher?", "Eris Ezio's Launcher をアンインストールしますか？", "¿Desinstalar Eris Ezio's Launcher?", "Desinstalar o Eris Ezio's Launcher?"},
	"reglagesQ": {"Supprimer aussi tes réglages ?\n\n(Une copie reste dans Documents\\Eris Ezio's Launcher.)", "Also delete your settings?\n\n(A copy stays in Documents\\Eris Ezio's Launcher.)", "Auch die Einstellungen löschen?\n\n(Eine Kopie bleibt in Dokumente\\Eris Ezio's Launcher.)", "Eliminare anche le impostazioni?\n\n(Una copia resta in Documenti\\Eris Ezio's Launcher.)", "Удалить и настройки?\n\n(Копия останется в Документы\\Eris Ezio's Launcher.)", "設定も削除しますか？\n\n（コピーはドキュメント\\Eris Ezio's Launcher に残ります）", "¿Borrar también tus ajustes?\n\n(Queda una copia en Documentos\\Eris Ezio's Launcher.)", "Apagar também as definições?\n\n(Fica uma cópia em Documentos\\Eris Ezio's Launcher.)"},
	"desinstOK": {"Eris Ezio's Launcher a été désinstallé.", "Eris Ezio's Launcher has been uninstalled.", "Eris Ezio's Launcher wurde deinstalliert.", "Eris Ezio's Launcher è stato disinstallato.", "Eris Ezio's Launcher удалён.", "Eris Ezio's Launcher をアンインストールしました。", "Eris Ezio's Launcher se ha desinstalado.", "O Eris Ezio's Launcher foi desinstalado."},
	"ouvert":    {"Ferme d'abord le launcher, puis recommence.", "Close the launcher first, then try again.", "Schließe zuerst den Launcher und versuche es erneut.", "Chiudi prima il launcher, poi riprova.", "Сначала закройте лаунчер и повторите.", "先にランチャーを閉じてからやり直してください。", "Cierra primero el launcher y vuelve a intentarlo.", "Fecha primeiro o launcher e tenta de novo."},
}

func T(k string, a ...any) string {
	s := textes[k][langue]
	if len(a) > 0 {
		return fmt.Sprintf(s, a...)
	}
	return s
}

// ---------- chemins ----------

func dossierSpecial(csidl uintptr) string {
	buf := make([]uint16, 520)
	if r, _, _ := pSHGetFolderPathW.Call(0, csidl, 0, 0, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return syscall.UTF16ToString(buf)
	}
	return ""
}

func dossierParDefaut() string {
	if p := lireReg("InstallLocation"); p != "" {
		return p
	}
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Eris Ezio's Launcher")
}

func lienBureau() string { return filepath.Join(dossierSpecial(0x10), "Eris Ezio's Launcher.lnk") }
func lienDemarrer() string {
	return filepath.Join(dossierSpecial(0x02), "Eris Ezio's Launcher.lnk") // CSIDL_PROGRAMS
}

func lireReg(nom string) string {
	buf := make([]uint16, 1024)
	taille := uint32(len(buf) * 2)
	if r, _, _ := pRegGetValueW.Call(0x80000001, u(cleDesinst), u(nom), 0x2 /* RRF_RT_REG_SZ */, 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&taille))); r != 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func ecrireReg(valeurs map[string]string, dword map[string]uint32) {
	var h uintptr
	if r, _, _ := pRegCreateKeyExW.Call(0x80000001, u(cleDesinst), 0, 0, 0, 0x20006, 0, uintptr(unsafe.Pointer(&h)), 0); r != 0 {
		return
	}
	defer pRegCloseKey.Call(h)
	for k, v := range valeurs {
		w, _ := syscall.UTF16FromString(v)
		pRegSetValueExW.Call(h, u(k), 0, 1, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)*2))
	}
	for k, v := range dword {
		x := v
		pRegSetValueExW.Call(h, u(k), 0, 4, uintptr(unsafe.Pointer(&x)), 4)
	}
}

func powershell(script string) {
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = c.Run()
}

func creerRaccourci(lnk, cible string) {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	_ = os.MkdirAll(filepath.Dir(lnk), 0755)
	powershell("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + q(lnk) + ");$s.TargetPath=" + q(cible) +
		";$s.WorkingDirectory=" + q(filepath.Dir(cible)) + ";$s.IconLocation=" + q(cible+",0") + ";$s.Save()")
}

// Choix d'un dossier (boîte de dialogue Windows).
func choisirDossier(titre string) string {
	type browseInfo struct {
		owner    uintptr
		root     uintptr
		display  *uint16
		titre    *uint16
		flags    uint32
		cb       uintptr
		lp       uintptr
		image    int32
	}
	buf := make([]uint16, 520)
	bi := browseInfo{owner: hwnd, display: &buf[0], titre: u16(titre), flags: 0x0001 | 0x0040 /* RETURNONLYFSDIRS|NEWDIALOGSTYLE */}
	pidl, _, _ := pSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	chemin := make([]uint16, 1024)
	pSHGetPathFromIDL.Call(pidl, uintptr(unsafe.Pointer(&chemin[0])))
	return syscall.UTF16ToString(chemin)
}

// ---------- installation ----------

func installer(dossier string, bureau, demarrer, importer bool) (string, error) {
	if err := os.MkdirAll(dossier, 0755); err != nil {
		return "", err
	}
	// Les autres versions installées sont remplacées.
	anciens, _ := filepath.Glob(filepath.Join(dossier, "ErisEzioLauncher*.exe"))
	exe := filepath.Join(dossier, "ErisEzioLauncher"+version+".exe")
	for _, a := range anciens {
		if !strings.EqualFold(a, exe) {
			if err := os.Remove(a); err != nil {
				return "", fmt.Errorf("%s", T("ouvert"))
			}
		}
	}
	if err := os.WriteFile(exe, launcherExe, 0755); err != nil {
		return "", fmt.Errorf("%s", T("ouvert"))
	}
	_ = os.WriteFile(filepath.Join(dossier, "Guide_Launcher_Bot_Peche.pdf"), guidePDF, 0644)
	moi, _ := os.Executable()
	desinst := filepath.Join(dossier, "Desinstaller.exe")
	if !strings.EqualFold(moi, desinst) {
		if data, err := os.ReadFile(moi); err == nil {
			_ = os.WriteFile(desinst, data, 0755)
		}
	}
	msg := ""
	if importer {
		if src := choisirDossier(T("ancien")); src != "" && !strings.EqualFold(filepath.Clean(src), filepath.Clean(dossier)) {
			n := 0
			fichiers, _ := filepath.Glob(filepath.Join(src, "*.ini"))
			for _, nom := range []string{"ErisEzioBibliotheque.json"} {
				fichiers = append(fichiers, filepath.Join(src, nom))
			}
			for _, f := range fichiers {
				if data, err := os.ReadFile(f); err == nil {
					if os.WriteFile(filepath.Join(dossier, filepath.Base(f)), data, 0644) == nil && strings.HasSuffix(f, ".ini") {
						n++
					}
				}
			}
			msg = "\n\n" + T("importes", n)
		}
	}
	if bureau {
		creerRaccourci(lienBureau(), exe)
	}
	if demarrer {
		creerRaccourci(lienDemarrer(), exe)
	}
	ecrireReg(map[string]string{
		"DisplayName":     "Eris Ezio's Launcher",
		"DisplayVersion":  version,
		"Publisher":       "Eris Ezio",
		"DisplayIcon":     exe + ",0",
		"InstallLocation": dossier,
		"UninstallString": `"` + desinst + `" /desinstaller`,
		"URLInfoAbout":    "https://github.com/ErisEzio/ErisEzioLauncher",
	}, map[string]uint32{"NoModify": 1, "NoRepair": 1, "EstimatedSize": uint32((len(launcherExe) + len(guidePDF)) / 1024)})
	return msg, nil
}

func desinstaller() {
	if r, _, _ := pMessageBoxW.Call(0, u(T("desinstQ")), u("Eris Ezio's Launcher"), 0x24); r != 6 {
		return
	}
	reglages := false
	if r, _, _ := pMessageBoxW.Call(0, u(T("reglagesQ")), u("Eris Ezio's Launcher"), 0x24|0x100 /* défaut : Non */); r == 6 {
		reglages = true
	}
	dossier := lireReg("InstallLocation")
	if dossier == "" {
		moi, _ := os.Executable()
		dossier = filepath.Dir(moi)
	}
	exes, _ := filepath.Glob(filepath.Join(dossier, "ErisEzioLauncher*.exe"))
	for _, e := range exes {
		if err := os.Remove(e); err != nil && !os.IsNotExist(err) {
			pMessageBoxW.Call(0, u(T("ouvert")), u("Eris Ezio's Launcher"), 0x30)
			return
		}
	}
	for _, l := range []string{lienBureau(), lienDemarrer()} {
		_ = os.Remove(l)
	}
	for _, f := range []string{"Guide_Launcher_Bot_Peche.pdf", "ErisEzioLauncher.log", "ErisEzioLauncher.log.ancien", "ErisEzioSession.json"} {
		_ = os.Remove(filepath.Join(dossier, f))
	}
	if reglages {
		ini, _ := filepath.Glob(filepath.Join(dossier, "*.ini"))
		for _, f := range append(ini, filepath.Join(dossier, "ErisEzioBibliotheque.json")) {
			_ = os.Remove(f)
		}
	}
	pRegDeleteTreeW.Call(0x80000001, u(cleDesinst))
	pMessageBoxW.Call(0, u(T("desinstOK")), u("Eris Ezio's Launcher"), 0x40)
	// L'exe de désinstallation se supprime une fois fermé.
	moi, _ := os.Executable()
	c := exec.Command("cmd", "/c", "ping 127.0.0.1 -n 3 > nul & del /f /q \""+moi+"\" & rmdir \""+dossier+"\"")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = c.Start()
}

// ---------- fenêtre ----------

var (
	hwnd, hInst                       uintptr
	edDossier, ckBureau, ckDemarrer   uintptr
	ckImporter, ckLancer, btInstaller uintptr
	fNormal, fTitre, fPetit           uintptr
	icone                             uintptr
	brosseBlanche                     uintptr
)

const (
	idParcourir = 10
	idInstaller = 11
	idAnnuler   = 12
)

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
	hdc                  uintptr
	fErase               int32
	l, t, r, b           int32
	fRestore, fIncUpdate int32
	reserved             [32]byte
}

type rect struct{ l, t, r, b int32 }

func ctl(classe, txt string, style uint32, ex uint32, id, x, y, w, h int) uintptr {
	c, _, _ := pCreateWindowExW.Call(uintptr(ex), u(classe), u(txt), uintptr(style|0x40000000|0x10000000),
		px(x), px(y), px(w), px(h), hwnd, uintptr(id), hInst, 0)
	pSendMessageW.Call(c, 0x0030, fNormal, 1)
	return c
}

func coche(h uintptr) bool { r, _, _ := pSendMessageW.Call(h, 0x00F0, 0, 0); return r == 1 }

func texte(h uintptr) string {
	buf := make([]uint16, 1024)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 1024)
	return syscall.UTF16ToString(buf)
}

func police(t, g int, nom string) uintptr {
	h, _, _ := pCreateFontW.Call(uintptr(-int32(float64(t)*echelle)), 0, 0, 0, uintptr(g), 0, 0, 0, 1, 0, 0, 5, 0, u(nom))
	return h
}

var proc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
	switch uint32(m) {
	case 0x000F: // WM_PAINT
		var ps paintStruct
		dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		r := rect{0, 0, int32(px(480)), int32(px(76))}
		b, _, _ := pCreateSolidBrush.Call(0x00E4E0DE)
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
		pDeleteObject.Call(b)
		pSetBkMode.Call(dc, 1)
		if icone != 0 {
			pDrawIconEx.Call(dc, px(16), px(14), icone, px(48), px(48), 0, 0, 3)
		}
		ecrire := func(s string, f uintptr, c uintptr, x, y, ww, hh int) {
			pSelectObject.Call(dc, f)
			pSetTextColor.Call(dc, c)
			rr := rect{int32(px(x)), int32(px(y)), int32(px(x + ww)), int32(px(y + hh))}
			pDrawTextW.Call(dc, u(s), ^uintptr(0), uintptr(unsafe.Pointer(&rr)), 0x0010|0x0800)
		}
		ecrire("Eris Ezio's Launcher "+version, fTitre, 0x303030, 76, 14, 390, 28)
		ecrire(T("intro"), fPetit, 0x505050, 76, 42, 390, 32)
		ecrire(T("dossier"), fPetit, 0x808080, 16, 92, 440, 18)
		pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0138: // WM_CTLCOLORSTATIC
		pSetBkColor.Call(w, 0xFFFFFF)
		return brosseBlanche
	case 0x0111: // WM_COMMAND
		switch w & 0xFFFF {
		case idParcourir:
			if d := choisirDossier(T("choisir")); d != "" {
				pSetWindowTextW.Call(edDossier, u(filepath.Join(d, "Eris Ezio's Launcher")))
			}
		case idInstaller:
			pEnableWindow.Call(btInstaller, 0)
			dossier := strings.TrimSpace(texte(edDossier))
			msg, err := installer(dossier, coche(ckBureau), coche(ckDemarrer), coche(ckImporter))
			if err != nil {
				pMessageBoxW.Call(h, u(T("erreur", err.Error())), u(T("titre")), 0x10)
				pEnableWindow.Call(btInstaller, 1)
				return 0
			}
			pMessageBoxW.Call(h, u(T("fini")+msg), u(T("titre")), 0x40)
			if coche(ckLancer) {
				c := exec.Command(filepath.Join(dossier, "ErisEzioLauncher"+version+".exe"))
				c.Dir = dossier
				_ = c.Start()
			}
			pPostQuitMessage.Call(0)
		case idAnnuler:
			pPostQuitMessage.Call(0)
		}
		return 0
	case 0x0010, 0x0002: // WM_CLOSE, WM_DESTROY
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, m, w, l)
	return r
})

type wndClassEx struct {
	cbSize                 uint32
	style                  uint32
	proc                   uintptr
	clsExtra, wndExtra     int32
	inst, icon, cursor, bg uintptr
	menu, classe           *uint16
	iconSm                 uintptr
}

func main() {
	langue = langueSysteme()
	pCoInitialize.Call(0)
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, "/desinstaller") || strings.EqualFold(a, "/uninstall") {
			desinstaller()
			return
		}
	}
	moi, _ := os.Executable()
	if strings.EqualFold(filepath.Base(moi), "Desinstaller.exe") {
		desinstaller()
		return
	}
	if pSetProcessDpiAware.Find() == nil {
		pSetProcessDpiAware.Call(^uintptr(3))
	}
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d > 0 {
			echelle = float64(d) / 96
		}
	}
	hInst, _, _ = pGetModuleHandleW.Call(0)
	icone, _, _ = pLoadImageW.Call(hInst, 2, 1, px(48), px(48), 0)
	grande, _, _ := pLoadImageW.Call(hInst, 2, 1, 0, 0, 0x40)
	curseur, _, _ := pLoadCursorW.Call(0, 32512)
	brosseBlanche, _, _ = pCreateSolidBrush.Call(0xFFFFFF)
	fNormal = police(15, 400, "Segoe UI")
	fPetit = police(13, 400, "Segoe UI")
	fTitre = police(20, 600, "Segoe UI Semibold")
	wc := wndClassEx{proc: proc, inst: hInst, icon: grande, iconSm: grande, cursor: curseur, bg: brosseBlanche, classe: u16("ErisEzioSetup")}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	sx, _, _ := pGetSystemMetrics.Call(0)
	sy, _, _ := pGetSystemMetrics.Call(1)
	ww, wh := int(px(496)), int(px(368))
	hwnd, _, _ = pCreateWindowExW.Call(0, u("ErisEzioSetup"), u("Eris Ezio's Launcher — "+T("titre")),
		0x00C00000|0x00080000|0x00020000, uintptr(int(sx)/2-ww/2), uintptr(int(sy)/2-wh/2), uintptr(ww), uintptr(wh), 0, 0, hInst, 0)
	edDossier = ctl("EDIT", dossierParDefaut(), 0x0080|0x00010000, 0x200, 0, 16, 112, 400, 26)
	ctl("BUTTON", "…", 0x00010000, 0, idParcourir, 422, 112, 42, 26)
	ckBureau = ctl("BUTTON", T("bureau"), 0x0003|0x00010000, 0, 0, 16, 154, 440, 24)
	ckDemarrer = ctl("BUTTON", T("demarrer"), 0x0003|0x00010000, 0, 0, 16, 180, 440, 24)
	ckImporter = ctl("BUTTON", T("importer"), 0x0003|0x00010000, 0, 0, 16, 206, 440, 24)
	ckLancer = ctl("BUTTON", T("lancer"), 0x0003|0x00010000, 0, 0, 16, 232, 440, 24)
	for _, c := range []uintptr{ckBureau, ckDemarrer, ckLancer} {
		pSendMessageW.Call(c, 0x00F1, 1, 0)
	}
	btInstaller = ctl("BUTTON", T("installer"), 0x0001|0x00010000, 0, idInstaller, 236, 278, 112, 34)
	ctl("BUTTON", T("annuler"), 0x00010000, 0, idAnnuler, 352, 278, 112, 34)
	pShowWindow.Call(hwnd, 5)
	var m msgW
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if d, _, _ := pIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
