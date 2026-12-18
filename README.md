<p align="center"><img src="docs/logo.png" width="170" alt="Logo Eris Ezio"></p>

<h1 align="center">Eris Ezio's Launcher</h1>

<p align="center">
🇫🇷 Français · 🇬🇧 <i>English, Deutsch, Italiano, Русский, 日本語, Español and Português are available in the app.</i>
</p>

<p align="center">
<b>Le shiny hunting multi-fenêtres, en un clic.</b><br>
Ouvre jusqu'à 60 fenêtres d'émulateur, chacune avec sa propre horloge,<br>et range-les automatiquement au pixel près.
</p>

<p align="center">
<img src="https://img.shields.io/badge/version-2.0.1-3c6eb4" alt="Version 2.0.1">
<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078d6" alt="Windows 10 | 11">
<img src="https://img.shields.io/badge/licence-MIT-2f8a4f" alt="Licence MIT">
<img src="https://img.shields.io/badge/langues-FR%20%7C%20EN%20%7C%20DE%20%7C%20IT%20%7C%20RU%20%7C%20JA%20%7C%20ES%20%7C%20PT-ce3c60" alt="Langues">
</p>

<p align="center">
<a href="../../releases/latest"><b>⬇ Télécharger la dernière version</b></a>
&nbsp;·&nbsp;
<a href="docs/Guide_Launcher_Bot_Peche.pdf"><b>📘 Guide PDF</b></a>
&nbsp;·&nbsp;
<a href="https://twitch.tv/eris_ezio_live">Twitch</a>
&nbsp;·&nbsp;
<a href="https://www.youtube.com/@ERIS_EZIO_SH">YouTube</a>
</p>

---

## Pourquoi ce launcher ?

En shiny hunting sur émulateur, chaque fenêtre doit démarrer avec une heure différente pour obtenir un tirage différent. À la main, ça veut dire régler 20 horloges, puis ranger 20 fenêtres une par une.

**Eris Ezio's Launcher** fait tout ça pour toi :

1. il ouvre les fenêtres via **RunAsDate**, chacune avec une horloge décalée (+1 minute par défaut, réglable) ;
2. il les **range automatiquement**, collées bord à bord, sur l'écran de ton choix ;
3. il charge directement ta **ROM**, ta **cartouche GBA** et ta **sauvegarde**.

## ✨ Fonctionnalités

- **5 émulateurs** : melonDS, DeSmuME, VisualBoyAdvance, mGBA et Azahar.
- **Une horloge différente par fenêtre**, avec un écart réglable en **secondes, minutes, heures, jours, mois ou années** (par défaut +1 minute : 14:00, 14:01, 14:02…).
- **Rangement au pixel près**, lignes alignées ou **en quinconce** (décalage d'une demi-fenêtre), toujours empilées dans le bon ordre (chaque ligne devant la précédente).
- **Pour la DS et la 3DS**, les lignes se chevauchent juste assez pour garder **l'écran du haut** entièrement visible.
- **Choix de l'écran** (ou automatiquement le plus grand).
- **Glisser-déposer** de la ROM, de la cartouche GBA et de la sauvegarde.
- **Bouton ARRÊTER** pour stopper l'ouverture à tout moment.
- **Interface inspirée du menu de la Nintendo DS**, nette en 1080p comme en 4K.
- **8 langues** : français, anglais, allemand, italien, russe, japonais, espagnol et portugais, au choix dans la barre du haut.
- **Réglages mémorisés** séparément pour chaque émulateur, copiés automatiquement dans `Documents\Eris Ezio's Launcher\Réglages`.
- **Sauvegardes protégées** : copie automatique de la sauvegarde du jeu avant chaque lancement.
- **Bibliothèque de jeux** avec le titre et l'icône lus dans les ROM (DS, 3DS, GBA).
- **Relancer une seule fenêtre** à sa place, avec son horloge avancée du temps écoulé, et bouton **Remettre en ordre**, même après avoir fermé le launcher.
- **Lancement intelligent** (attend que chaque émulateur soit prêt), progression avec **temps restant**, alerte si la mémoire risque de manquer.
- **Grille avec aperçu** : zone de l'écran, alignement, marge, sens de remplissage.
- **Options** : thème sombre, couleur préférée façon DS, animations, taille du texte, priorité des émulateurs, fenêtres sans barre de titre (expérimental).
- **Tout au clavier** (Entrée = Lancer, Échap = Arrêter, flèches comme sur la DS) et toujours à la souris, boutons **− / +**.
- **Mises à jour automatiques**, alerte des nouvelles versions des émulateurs, **guide en images** intégré (bouton « ? »).
- **Ne consomme rien** une fois le lancement fini : tu peux fermer le launcher.
- **Bot de pêche automatique** pour Pokémon Diamant, Perle, Platine, HeartGold, SoulSilver, Noire, Blanche, Noire 2 et Blanche 2 sur DeSmuME, et pour Rubis, Saphir, Émeraude, Rouge Feu et Vert Feuille sur mGBA.

## 🎮 Émulateurs pris en charge

| Émulateur | ROM | Cartouche GBA | Sauvegarde déposée | Quinconce par défaut |
|---|:-:|:-:|:-:|:-:|
| [melonDS](https://melonds.kuribo64.net/) | ✅ | ✅ | ✅ `.sav` | ✅ |
| [DeSmuME](http://desmume.org/) | ✅ | ✅ | ✅ `.dsv` | — |
| [VisualBoyAdvance-M](https://visualboyadvance-m.org/) | ✅ | — | ✅ `.sav` | — |
| [mGBA](https://mgba.io/) | ✅ | — | ✅ `.sav` | — |
| [Azahar](https://azahar-emu.org/) | ✅ | — | — | — |

Le décalage en quinconce peut être activé ou désactivé pour chaque émulateur.

## 📥 Installation

1. Télécharge **ErisEzioLauncher2.0.1-Setup.exe** dans la page [Releases](../../releases/latest) et lance-le : il installe le launcher pour toi seul (sans droits administrateur), crée les raccourcis et peut reprendre les réglages d'une ancienne version. La désinstallation se fait depuis **Paramètres > Applications installées**.
   Tu préfères sans installation ? Prends simplement **ErisEzioLauncher2.0.1.exe** et pose-le où tu veux.
2. Télécharge **RunAsDate** (gratuit) sur le site de NirSoft : <https://www.nirsoft.net/utils/run_as_date.html>.
   Prends la version **64 bits** si ton émulateur est en 64 bits, ce qui est le cas de la plupart aujourd'hui.
3. Installe le ou les émulateurs que tu utilises. Dans leurs réglages, l'horloge du jeu doit suivre **l'heure du PC**.

Au premier lancement, le launcher cherche tout seul RunAsDate et les émulateurs sur ton bureau, y compris via leurs raccourcis. S'il ne les trouve pas, il te demande simplement où ils sont.

> ⚠️ **Avertissement Windows** : le programme n'est pas signé, donc Windows SmartScreen peut afficher un message.
> Clique sur **Informations complémentaires** puis sur **Exécuter quand même**.

## 🚀 Prise en main

1. Choisis la **langue** dans la barre du haut si besoin, puis l'**émulateur** et l'**écran**.
2. Indique le **nombre de fenêtres** et le **nombre par ligne**.
3. Choisis la **date** et l'**heure** de la première fenêtre, puis l'**écart d'horloge** entre deux fenêtres.
4. Coche ou décoche le **décalage en quinconce**.
5. Glisse ta **ROM** sur la fenêtre (et si besoin une cartouche GBA ou une sauvegarde).
6. Clique sur **LANCER**.

Pendant l'ouverture, le bouton devient **ARRÊTER**. Si tu cliques dessus, plus aucune nouvelle fenêtre n'est lancée, et celles déjà ouvertes sont rangées normalement.

### Glisser-déposer

Dépose un fichier n'importe où sur la fenêtre, le launcher reconnaît son type tout seul :

| Fichier déposé | Va dans… |
|---|---|
| `.sav`, `.dsv`, `.srm` | **Sauvegarde** |
| `.gba`, `.gb`, `.gbc` (avec melonDS ou DeSmuME) | **Cartouche GBA** |
| tout autre fichier | **ROM du jeu** |

### Sauvegardes

- Glisse une sauvegarde sur le launcher (ou clique sur **…** dans la carte Sauvegarde) : elle est rangée dans `Documents\Eris Ezio's Launcher\Sauvegardes\<jeu>` et utilisée pour toutes les fenêtres.
- Elle est installée **au moment du lancement**, là où l'émulateur la lit :
  - à côté de la ROM, avec le même nom, en `.sav` (melonDS, VisualBoyAdvance, mGBA) ;
  - dans le dossier `Battery` de DeSmuME, en `.dsv`.
- **Rien n'est jamais perdu** : avant chaque lancement, la sauvegarde du jeu est copiée dans `Copies auto` (les 15 dernières sont gardées).
- Le choix ne sert **qu'une seule fois**, pour ne jamais écraser ta progression aux lancements suivants.
- Les `.dsv` de DeSmuME sont convertis automatiquement pour melonDS, VisualBoyAdvance et mGBA.
- Sans sauvegarde déposée, chaque émulateur utilise **sa sauvegarde habituelle**.

> 💡 Toutes les fenêtres partagent le même fichier de sauvegarde : **ne sauvegarde que dans la fenêtre du shiny**.

### Après le lancement

Quand tout est rangé, la barre du bas indique **« Tu peux fermer le launcher »** : il ne tourne plus du tout. En le rouvrant, la carte **Session en cours** propose :

- **Remettre en ordre** : chaque fenêtre reprend sa taille, sa place et son ordre, sans rien relancer ;
- **Relancer une fenêtre…** : la fenêtre choisie est relancée à sa place, avec son horloge **avancée du temps écoulé** depuis son lancement (et la même sauvegarde).

### Mises à jour

Une fois par jour au démarrage, le launcher regarde s'il existe une nouvelle version (page Releases de ce dépôt) et te la propose ; une fenêtre « Quoi de neuf ? » s'affiche après la mise à jour. Il te prévient aussi quand une nouvelle version de melonDS, DeSmuME, mGBA, VisualBoyAdvance-M ou Azahar sort. Tout se désactive dans les options.

## 📘 Guide illustré (PDF)

Tout est expliqué pas à pas, avec des captures, dans le guide : **[docs/Guide_Launcher_Bot_Peche.pdf](docs/Guide_Launcher_Bot_Peche.pdf)**.
Il contient les liens de téléchargement de tout ce qu'il faut (RunAsDate, DeSmuME, Lua 5.1, mGBA 0.10.5).

## 📂 Scripts du bot

Les scripts sont intégrés dans le launcher, mais ils sont aussi fournis à part dans le dossier [`scripts`](scripts) :

| Fichier | Jeux | Émulateur |
|---|---|---|
| `peche_auto_desmume.lua` | Diamant, Perle, Platine | DeSmuME |
| `peche_auto_hgss.lua` | HeartGold, SoulSilver | DeSmuME |
| `peche_auto_bw.lua` | Noire, Blanche, Noire 2, Blanche 2 | DeSmuME |
| `peche_auto_gba.lua` | Rubis, Saphir, Émeraude, Rouge Feu, Vert Feuille | mGBA 0.10.5 |
| `test_shiny_gba.lua` | Test : rend shiny chaque Pokémon sauvage (GBA), pour vérifier le bot | mGBA 0.10.5 |

Pour utiliser ta propre version d'un script, pose le fichier du même nom à côté de l'exe de l'émulateur : le launcher le prend à la place de celui intégré.

## 🎣 Bot de pêche (DeSmuME)

Pour Pokémon **Diamant, Perle, Platine, HeartGold, SoulSilver, Noire, Blanche, Noire 2 et Blanche 2**, le launcher peut démarrer un bot de pêche dans chaque fenêtre DeSmuME.

1. Choisis **DeSmuME**, coche **Lancer le bot de pêche automatique**, glisse ta ROM puis clique sur **LANCER**.
2. Dans chaque fenêtre, place-toi face à l'eau (canne enregistrée sur **Y**) et appuie une fois sur **Y**.
3. Le bot lance la canne, appuie sur **A** au « ! », ferme les messages d'échec et relance tout seul.
4. En combat, le bot te laisse la main : **Y** le fait fuir pour toi, puis il relance la pêche.
5. Shiny : sauvegarde d'état dans l'emplacement 9 dès la détection, puis pause de DeSmuME pile sur les étoiles. Y ne fait plus fuir. Reprends avec le bouton Lecture de DeSmuME.

Dans **Diamant/Perle/Platine**, garde une appli du Pokétch à fond vert (l'horloge par exemple) : c'est le repère « hors combat » du bot. Dans **HeartGold/SoulSilver**, la canne doit être sur l'écran tactile (le bot la touche quand tu appuies sur Y). La touche **K** met le bot en pause ou le relance.

En coulisses, le launcher copie le script dans le dossier `Lua` de DeSmuME sous le nom de la ROM, et active l'option *chargement automatique des scripts* de DeSmuME. Le launcher choisit le bon script d'après la ROM : `peche_auto_desmume.lua` pour Diamant/Perle/Platine, `peche_auto_hgss.lua` pour HeartGold/SoulSilver (sans Pokétch, le combat est repéré dans la mémoire du jeu), `peche_auto_bw.lua` pour Noire/Blanche/Noire 2/Blanche 2 (touche, échec et combat lus dans la mémoire du jeu). Pour utiliser ta propre version d'un script, pose le fichier du même nom à côté de DeSmuME : il sera pris à la place de celui intégré. DeSmuME a besoin de `lua51.dll` à côté de son exe pour exécuter les scripts.

## 🎣 Bot de pêche (mGBA)

Pour Pokémon **Rubis, Saphir, Émeraude, Rouge Feu et Vert Feuille** (toutes langues, Émeraude avec correctif de RNG compris), le launcher prépare un bot de pêche pour mGBA.

1. Choisis **mGBA**, choisis la **taille des fenêtres** (x1 à x8), coche **Lancer le bot de pêche automatique**, glisse ta ROM puis clique sur **LANCER**.
2. Après l'ouverture des fenêtres, le launcher charge le bot dans chacune (il ouvre lui-même *Outils > Scripting* puis le script) : **ne touche ni à la souris ni au clavier** pendant quelques secondes. Utilise **mGBA 0.10.5** (version stable) : les versions de développement actuelles pour Windows ne savent pas exécuter les scripts.
3. Canne enregistrée sur **Select** : lance la première pêche avec **Select**. Le bot ferre au « ! », ferme les messages d'échec et relance la canne.
4. En combat, **Select** fait fuir. Shiny : sauvegarde d'état dans l'emplacement 9, puis l'image est figée au moment des étoiles ; **Start** (touche **Entrée** par défaut) pour reprendre la main.

**L + R** met le bot en pause ou le relance. Tout est lu dans la mémoire du jeu. Pour utiliser ta propre version du script, pose `peche_auto_gba.lua` à côté de mGBA.

## ⚙️ Réglages avancés

Chaque émulateur a son fichier de réglages à côté de l'exe : `LanceurMelonDS.ini`, `LanceurDeSmuME.ini`, `LanceurVBA.ini`, `LanceurMGBA.ini` et `LanceurAzahar.ini`.

| Clé | Rôle | Défaut |
|---|---|---|
| `pasVertical` | Décalage vertical entre deux lignes, en pixels (`0` = automatique) | `0` |
| `delaiLancement` | Pause entre deux fenêtres, en secondes (seulement si le lancement intelligent est désactivé) | `2` |
| `zone`, `alignement`, `marge`, `ordre` | Grille : réglés depuis le bouton **Grille…** | tout l'écran |
| `tailleFenetre` | Taille imposée de la zone d'affichage (mGBA), par ex. `320x326` | — |
| `retoucheBordures` | `1` = supprime le liseré gris de Windows 11 (déconseillé, peut rendre l'affichage instable) | `0` |

## 🧰 Dépannage

| Problème | Solution |
|---|---|
| Les fenêtres ont toutes la même heure | Dans l'émulateur, l'horloge du jeu doit suivre l'heure du PC, pas une date fixe. |
| « RunAsDate demande les droits administrateur » | Lance le launcher avec un clic droit > **Exécuter en tant qu'administrateur**. |
| RunAsDate n'a aucun effet | Utilise la version de RunAsDate (32 ou 64 bits) qui correspond à ton émulateur. |
| Le PC rame avec beaucoup de fenêtres | Coupe le son et la VSync dans l'émulateur, ou ouvre moins de fenêtres. |
| L'écran du haut est coupé ou trop espacé | Ajuste `pasVertical` dans le fichier `.ini` de l'émulateur. |
| Le launcher se ferme sans message | C'est sûrement l'antivirus (à cause de RunAsDate) : regarde l'historique de protection et ajoute le dossier du launcher et RunAsDate aux exclusions. |
| Le bot de pêche ne démarre pas | Vérifie que `lua51.dll` (Lua 5.1, même version 32/64 bits que DeSmuME) est à côté de l'exe de DeSmuME. |
| Une erreur s'affiche | Le détail est dans `ErisEzioLauncher.log`, à côté du programme : joins-le à ton signalement dans l'onglet [Issues](../../issues). |

## 🛠️ Compiler soi-même

Il faut [Go](https://go.dev/dl/) 1.21 ou plus récent.

```bat
cd src
build.bat
```

Ou directement :

```bat
go build -ldflags "-s -w -H windowsgui" -o ErisEzioLauncher.exe .
```

Le fichier `rsrc_windows_amd64.syso` contient l'icône et le manifeste Windows ; `go build` l'intègre automatiquement.

L'installateur est dans `setup` : copie l'exe compilé dans `setup\payload\ErisEzioLauncher.exe` et le guide PDF dans `setup\payload\`, puis lance `setup\build.bat`.

Pour publier une mise à jour automatique : crée une release GitHub dont le tag est la version (ex. `v2.0.1`) et joins-y `ErisEzioLauncher2.0.1.exe` ; le texte de la release s'affiche dans « Quoi de neuf ? ».

## 📜 Historique des versions

| Version | Nouveautés |
|---|---|
| **2.0.1** | Taille des fenêtres DS / 3DS (× 1.0 à × 4.0) : plus de bandes noires en haut et en bas des écrans (mesurées puis retirées), vérification supplémentaire à 14 s |
| 2.0.0 | Copie automatique de la sauvegarde avant chaque lancement, bibliothèque de jeux avec icônes (depuis la carte « ROM du jeu »), relance d'une seule fenêtre à sa place avec son horloge avancée, « Remettre en ordre », lancement intelligent, progression avec temps restant, alerte mémoire, grille avec aperçu (zone, alignement, marge, sens), thème sombre, couleur préférée DS, animations, taille du texte, priorité des émulateurs, fenêtres sans barre de titre (expérimental), boutons − / +, tout au clavier, réglages par défaut, copie des réglages dans Documents, mises à jour automatiques, alertes des nouvelles versions des émulateurs, fenêtre de bienvenue, guide en images, installateur, espagnol et portugais ; plus d'horloge dans la barre du haut et plus aucune activité une fois le lancement fini |
| 1.15.2 | Nouvelle icône du launcher (logo Eris Ezio SH à fond Pokémon) |
| **1.15.1** | melonDS, DeSmuME et Azahar : taille des fenêtres au choix (Auto, × 1.0 à × 4.0) sans barres noires ; chevauchement des lignes mesuré au pixel (seuls les écrans du haut restent visibles) ; taille, place et ordre revérifiés après le démarrage des jeux ; bot de pêche mGBA compatible avec mGBA installé dans Program Files |
| 1.10.0 | mGBA : choix de la taille des fenêtres, de x1 à x8 |
| 1.9.1 | Scripts DS intégrés mis à jour (Diamant/Perle/Platine v20, HeartGold/SoulSilver, Noire/Blanche v4), guide PDF et scripts fournis à part |
| 1.9.0 | Bot GBA chargé automatiquement dans chaque fenêtre mGBA 0.10.5 (le launcher pilote le menu Scripting) |
| 1.8.2 | Bot GBA : lance le combat quand un Pokémon mord, fuite fiable (passe les textes et réessaie), journal `bot_peche_gba.log` à côté du script |
| 1.8.1 | mGBA : ROM GBA en taille x2 (480 x 320), fenêtres « Scripting » ignorées au rangement et masquées, bot qui attend que la ROM soit prête |
| 1.8.0 | Bot de pêche pour mGBA : Rubis / Saphir / Émeraude / Rouge Feu / Vert Feuille ; case « Lancer le bot de pêche automatique » raccourcie |
| 1.7.0 | Bot de pêche compatible Noire / Blanche / Noire 2 / Blanche 2 |
| 1.6.0 | Bot de pêche compatible HeartGold / SoulSilver (script choisi automatiquement selon la ROM) |
| 1.5.2 | Bot de pêche : démarre aussi quand le nom de la ROM contient des accents (« Pokémon ») |
| 1.5.1 | DeSmuME : l'écran du haut n'est plus coupé (décalage entre lignes mesuré sur la fenêtre, barre d'outils comprise) |
| 1.5.0 | Bot de pêche automatique pour DeSmuME (Pokémon DPPt), lancé avec chaque fenêtre |
| 1.4.0 | Écart d'horloge réglable (secondes → années), ordre d'empilement des fenêtres corrigé |
| 1.3.0 | Interface en 6 langues : français, anglais, allemand, italien, russe, japonais |
| 1.2.2 | Correction : le launcher se fermait à l'ouverture d'une fenêtre « Ouvrir » (émulateur introuvable, bouton « … ») |
| 1.2.1 | Messages d'erreur et journal de diagnostic `ErisEzioLauncher.log` |
| 1.2.0 | Choix de l'écran, ajout de DeSmuME |
| 1.1.0 | Décalage en quinconce au choix pour tous les émulateurs, bouton ARRÊTER |
| 1.0.2 | Affichage correct en passant d'un écran 4K à un écran 1080p |
| 1.0.1 | Option de décalage des lignes pour melonDS |
| 1.0.0 | Nouvelle interface façon DS, sauvegardes par glisser-déposer, nouveau nom |
| 0.5.0 | Première interface graphique |
| 0.4.0 | ROM et cartouche GBA par glisser-déposer |
| 0.3.x | Lanceur unique : melonDS, VisualBoyAdvance, mGBA, Azahar |
| 0.0.x | Premières versions (melonDS + RunAsDate) |

## 🙏 Crédits

- Créé par **Eris Ezio** : [Twitch](https://twitch.tv/eris_ezio_live) · [YouTube](https://www.youtube.com/@ERIS_EZIO_SH).
- S'appuie sur [RunAsDate](https://www.nirsoft.net/utils/run_as_date.html) de NirSoft (non inclus, à télécharger séparément).
- melonDS, DeSmuME, VisualBoyAdvance-M, mGBA et Azahar appartiennent à leurs auteurs respectifs. Ce projet n'est affilié à aucun d'eux, ni à Nintendo.
- Aucune ROM n'est fournie : utilise uniquement des copies de jeux que tu possèdes.

## 📄 Licence

Distribué sous licence **MIT** : tu peux utiliser, modifier et redistribuer ce programme librement, à condition de conserver le nom de l'auteur et la licence. Voir le fichier [LICENSE](LICENSE).
