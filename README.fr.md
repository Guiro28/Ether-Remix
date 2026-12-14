# Ether-Remix — Documentation française

**Plexamp** — Les éléments des files utilisent des identifiants sur 32 bits. Quand seuls OpenDeezer ou Audius sont actifs, les pistes distantes sont annoncées en MP3. OpenDeezer conserve le dernier bloc audio. La forme d’onde reste plate.

**Passage à Ether 0.4.0** — Dans Bibliothèques, ajoutez des dossiers locaux de films, séries ou vidéos personnelles. Les fichiers reconnus apparaissent dans les applications habituelles. Si un disque est hors ligne, ses titres restent au catalogue. Chaque compte de la console peut marquer ses collections favorites.

**Profils et bibliothèques** — Un profil peut reprendre les films et séries de ses bibliothèques personnalisées sans accès aux sections générales. Publiez chaque bibliothèque dans les applications utilisées, notamment Vela et Stremio pour Nuvio. Les filtres et les limites d’âge restent actifs. Un dossier local publié séparément exige sa propre autorisation. Un dossier sans publication peut alimenter les bibliothèques autorisées pour leurs films et épisodes reconnus.

**Fiches Plex** — Remix demande les résumés et accroches dans la langue du catalogue. Après un changement de langue, les fiches se renouvellent à la consultation. Le texte du catalogue prend le relais pendant l’actualisation.

**Avant la mise à jour**, sauvegardez le répertoire de données complet, y compris la base SQLite, la configuration et la clé des identifiants. Arrêtez le serveur pour une copie à froid. La mise à jour migre la base et importe les anciens dossiers locaux. Pour revenir à la version précédente, restaurez aussi la sauvegarde correspondante.

**Radio Internet et Sonic** : stations par spectateur et extension OpenSubsonic via AudioMuse pour les morceaux locaux analysés. [Configuration et limites](docs/pse/SUBSONIC-RADIO-SONIC.fr.md).

**Libnup** : [configuration et visuels](docs/pse/LIBNUP.fr.md). Prowlarr, Jackett et NZBHydra2 restent les sources des `.torrent` et `.nzb`, récupérés par Remix puis envoyés à Libnup. Le panneau du compte est réservé au propriétaire.

**SubSense** : dans Lecture > Sous-titres, ajoutez le manifeste personnel de [l’instance publique](https://subsense.nepiraw.com/) ou de votre [serveur auto-hébergé](https://github.com/NepiRaw/Stremio-SubSense). Recherche de sous-titres existants pour films et séries, sans création ni traduction ; SubMaker reste indépendant. [Configuration](docs/pse/SUBSENSE.fr.md).


Le [README principal en français](README.md) présente les fonctionnalités, l’installation et tous les guides.

[Voir les captures réelles](README.md#en-images) · [Découvrir les fonctionnalités](README.md#ce-que-vous-pouvez-faire).

[English documentation](README.en.md).

**Hydranos** est proposé dans Sources > Clients BitTorrent, avec clé d’API ou identifiants administrateur. [Projet officiel](https://github.com/Kheopsian/Hydranos) · [Fork Aerya](https://github.com/Aerya/Hydranos) : client spoofing par moteur et passerelle vers des Gluetun existants par moteur (plusieurs VPN ou moteurs en direct). Le projet officiel possède déjà des fonctions VPN par moteur. [Configuration](docs/pse/TORRENT.fr.md).
