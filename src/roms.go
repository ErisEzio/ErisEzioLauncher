package main

// Titres et icônes lus directement dans les ROM (bannière DS, en-tête GBA / GB, SMDH 3DS),
// et bibliothèque des jeux déjà utilisés.

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

type infoJeu struct {
	titre  string
	code   string
	w, h   int
	pixels []uint32 // 0x00RRGGBB, 0xFF000000 = transparent ; nil = pas d'icône
	type_  string   // "DS", "3DS", "GBA", "GB"
}

var (
	cacheJeux   = map[string]*infoJeu{}
	verrouJeux  sync.Mutex
	transparent = uint32(0xFF000000)
)

// Langue de la bannière DS selon la langue de l'interface (JP, EN, FR, DE, IT, ES).
func langueBanniere() int {
	switch langue {
	case "ja":
		return 0
	case "fr":
		return 2
	case "de":
		return 3
	case "it":
		return 4
	case "es":
		return 5
	}
	return 1
}

func lireAt(f *os.File, off int64, n int) []byte {
	b := make([]byte, n)
	if _, err := f.ReadAt(b, off); err != nil {
		return nil
	}
	return b
}

func utf16le(b []byte) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		v := binary.LittleEndian.Uint16(b[i:])
		if v == 0 {
			break
		}
		u = append(u, v)
	}
	return string(utf16.Decode(u))
}

// Informations sur une ROM (mises en cache). Jamais nil.
func infoRom(p string) *infoJeu {
	verrouJeux.Lock()
	defer verrouJeux.Unlock()
	cle := p + "|" + langue
	if i, ok := cacheJeux[cle]; ok {
		return i
	}
	i := lireInfoRom(p)
	if i.titre == "" {
		i.titre = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	}
	cacheJeux[cle] = i
	return i
}

func lireInfoRom(p string) *infoJeu {
	i := &infoJeu{}
	f, err := os.Open(p)
	if err != nil {
		return i
	}
	defer f.Close()
	switch strings.ToLower(filepath.Ext(p)) {
	case ".nds", ".srl", ".dsi":
		i.type_ = "DS"
		lireDS(f, i)
	case ".gba":
		i.type_ = "GBA"
		lireGBA(f, i)
	case ".gb", ".gbc":
		i.type_ = "GB"
		if b := lireAt(f, 0x134, 16); b != nil {
			i.titre = nettoyerAscii(b)
		}
	case ".3ds", ".cci", ".cxi":
		i.type_ = "3DS"
		lire3DS(f, i)
	}
	return i
}

func nettoyerAscii(b []byte) string {
	var s []rune
	for _, c := range b {
		if c == 0 {
			break
		}
		if c >= 32 && c < 127 {
			s = append(s, rune(c))
		}
	}
	return strings.TrimSpace(string(s))
}

func lireDS(f *os.File, i *infoJeu) {
	h := lireAt(f, 0, 0x70)
	if h == nil {
		return
	}
	i.code = nettoyerAscii(h[0x0C:0x10])
	i.titre = nettoyerAscii(h[0:12])
	off := int64(binary.LittleEndian.Uint32(h[0x68:]))
	if off == 0 {
		return
	}
	b := lireAt(f, off, 0x840)
	if b == nil {
		return
	}
	titre := utf16le(b[0x240+0x100*langueBanniere() : 0x240+0x100*langueBanniere()+0x100])
	if strings.TrimSpace(titre) == "" {
		titre = utf16le(b[0x340:0x440])
	}
	if l := strings.Split(titre, "\n"); len(l) > 0 && strings.TrimSpace(l[0]) != "" {
		t := strings.TrimSpace(l[0])
		// Titre sur deux lignes (« Pokémon Version » / « Platine »), sauf la dernière (éditeur).
		if len(l) >= 3 && strings.TrimSpace(l[1]) != "" {
			t += " " + strings.TrimSpace(l[1])
		}
		i.titre = t
	}
	var pal [16]uint32
	for k := 0; k < 16; k++ {
		c := uint32(binary.LittleEndian.Uint16(b[0x220+2*k:]))
		r, g, bl := (c&31)<<3, ((c>>5)&31)<<3, ((c>>10)&31)<<3
		pal[k] = r<<16 | g<<8 | bl
	}
	px := make([]uint32, 32*32)
	for ty := 0; ty < 4; ty++ {
		for tx := 0; tx < 4; tx++ {
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x += 2 {
					v := b[0x20+(ty*4+tx)*32+y*4+x/2]
					for k, idx := range []byte{v & 15, v >> 4} {
						c := pal[idx]
						if idx == 0 {
							c = transparent
						}
						px[(ty*8+y)*32+tx*8+x+k] = c
					}
				}
			}
		}
	}
	i.w, i.h, i.pixels = 32, 32, px
}

// Noms des jeux Pokémon GBA (le titre de l'en-tête est tronqué à 12 lettres).
var nomsGBA = map[string][2]string{
	"AXV": {"Pokémon Rubis", "Pokémon Ruby"},
	"AXP": {"Pokémon Saphir", "Pokémon Sapphire"},
	"BPE": {"Pokémon Émeraude", "Pokémon Emerald"},
	"BPR": {"Pokémon Rouge Feu", "Pokémon FireRed"},
	"BPG": {"Pokémon Vert Feuille", "Pokémon LeafGreen"},
}

func lireGBA(f *os.File, i *infoJeu) {
	h := lireAt(f, 0xA0, 16)
	if h == nil {
		return
	}
	i.titre = nettoyerAscii(h[0:12])
	i.code = nettoyerAscii(h[12:16])
	if len(i.code) == 4 {
		if n, ok := nomsGBA[i.code[:3]]; ok {
			i.titre = n[1]
			if langue == "fr" {
				i.titre = n[0]
			}
		}
	}
}

// 3DS : NCSD (.3ds/.cci) ou NCCH (.cxi) non chiffré -> ExeFS -> « icon » (SMDH).
func lire3DS(f *os.File, i *infoJeu) {
	base := int64(0)
	if m := lireAt(f, 0x100, 4); string(m) == "NCSD" {
		t := lireAt(f, 0x120, 8)
		if t == nil {
			return
		}
		base = int64(binary.LittleEndian.Uint32(t)) * 0x200
	}
	n := lireAt(f, base, 0x200)
	if n == nil || string(n[0x100:0x104]) != "NCCH" {
		return
	}
	exefs := base + int64(binary.LittleEndian.Uint32(n[0x1A0:]))*0x200
	en := lireAt(f, exefs, 0xA0)
	if en == nil {
		return
	}
	for k := 0; k < 10; k++ {
		e := en[k*16 : k*16+16]
		if nettoyerAscii(e[0:8]) != "icon" {
			continue
		}
		off := exefs + 0x200 + int64(binary.LittleEndian.Uint32(e[8:]))
		s := lireAt(f, off, 0x36C0)
		if s == nil || string(s[0:4]) != "SMDH" {
			return
		}
		l3 := map[string]int{"ja": 0, "fr": 2, "de": 3, "it": 4, "es": 5, "pt": 9, "ru": 10}
		li, ok := l3[langue]
		if !ok {
			li = 1
		}
		t := utf16le(s[8+li*0x200 : 8+li*0x200+0x80])
		if strings.TrimSpace(t) == "" {
			t = utf16le(s[8+0x200 : 8+0x200+0x80])
		}
		i.titre = strings.TrimSpace(strings.ReplaceAll(t, "\n", " "))
		px := make([]uint32, 48*48)
		for ty := 0; ty < 6; ty++ {
			for tx := 0; tx < 6; tx++ {
				for y := 0; y < 8; y++ {
					for x := 0; x < 8; x++ {
						m := (x & 1) | (y&1)<<1 | (x&2)<<1 | (y&2)<<2 | (x&4)<<2 | (y&4)<<3
						v := uint32(binary.LittleEndian.Uint16(s[0x24C0+((ty*6+tx)*64+m)*2:]))
						r, g, b := (v>>11)&31, (v>>5)&63, v&31
						px[(ty*8+y)*48+tx*8+x] = (r<<3|r>>2)<<16 | (g<<2|g>>4)<<8 | (b<<3 | b>>2)
					}
				}
			}
		}
		i.w, i.h, i.pixels = 48, 48, px
		return
	}
}

// Émulateur qui convient à une ROM (en gardant l'émulateur courant s'il convient).
func emulateurPourRom(p, courant string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".nds", ".srl", ".dsi":
		if courant == "melonds" || courant == "desmume" {
			return courant
		}
		return "melonds"
	case ".gba", ".gb", ".gbc":
		if courant == "mgba" || courant == "vba" {
			return courant
		}
		return "mgba"
	case ".3ds", ".cci", ".cxi", ".cia", ".3dsx", ".app":
		return "azahar"
	}
	return courant
}

// ---------- bibliothèque ----------

type jeuBiblio struct {
	Rom     string    `json:"rom"`
	Emu     string    `json:"emu"`
	Utilise time.Time `json:"utilise"`
}

func cheminBiblio() string { return filepath.Join(dossierExe(), "ErisEzioBibliotheque.json") }

func lireBiblio() []jeuBiblio {
	var l []jeuBiblio
	if data, err := os.ReadFile(cheminBiblio()); err == nil {
		_ = json.Unmarshal(data, &l)
	}
	sort.SliceStable(l, func(a, b int) bool { return l[a].Utilise.After(l[b].Utilise) })
	return l
}

func ecrireBiblio(l []jeuBiblio) {
	if data, err := json.MarshalIndent(l, "", "  "); err == nil {
		_ = os.WriteFile(cheminBiblio(), data, 0644)
	}
}

// Ajoute (ou remonte en tête) une ROM dans la bibliothèque.
func noterJeu(rom, emuCle string) {
	if rom == "" {
		return
	}
	l := lireBiblio()
	out := []jeuBiblio{{Rom: rom, Emu: emuCle, Utilise: time.Now()}}
	for _, j := range l {
		if !strings.EqualFold(j.Rom, rom) {
			out = append(out, j)
		}
	}
	if len(out) > 200 {
		out = out[:200]
	}
	ecrireBiblio(out)
}

func retirerJeu(rom string) {
	var out []jeuBiblio
	for _, j := range lireBiblio() {
		if !strings.EqualFold(j.Rom, rom) {
			out = append(out, j)
		}
	}
	ecrireBiblio(out)
}
