# Contributions à Ether-Remix

- Rédiger les titres, descriptions et commentaires des pull requests en français.
- Avant chaque PR, vérifier si les changements affectent l’utilisation, la configuration, l’installation ou la migration. Pour tout changement visible, y compris un correctif mineur, mettre à jour dans la même PR le README français (`README.md`, prioritaire), sa version anglaise (`README.en.md`) et les guides concernés, puis ajouter une entrée en français dans `CHANGELOG.md` sous la date du jour, de la plus récente à la plus ancienne. Décrire le résultat pour l’utilisateur et les éventuelles actions requises.
- Vérifier la cohérence des deux langues et la présence dans Git des fichiers liés. Préciser dans la PR les documents mis à jour ou pourquoi aucune mise à jour ne s’applique (par exemple pour la CI seule).
- Pour chaque changement visible, mettre à jour le pop-up "Nouveautés" de Remix dans la même PR que les README et le changelog. Avant publication, vérifier les points suivants.
  - Ajouter une entrée datée avec un titre et des détails en français et en anglais dans `web/src/pse/RemixUpdates.tsx`, avec un identifiant inédit et `version: "current"` pour la nouvelle note ; figer la note précédente à sa version Docker réellement publiée. Une seule note doit porter `current`. Conserver les identifiants et versions historiques afin de préserver les repères de lecture.
  - Pour une simple correction de texte, corriger la note existante dans les deux langues sans déclencher une nouvelle notification.
  - Comparer les notes au changelog, tester la fermeture et la mémorisation de la lecture avec `pnpm exec vitest run src/pse/RemixUpdates.test.tsx` depuis `web/`, puis régénérer et inclure `internal/admin/dist` avec `pnpm build`.
  - Vérifier la version affichée en bas à gauche de la console. Les images officielles injectent automatiquement `<version Ether>-remix.<numéro de build>.<tentative>` via `.github/workflows/pse-docker.yml` ; conserver cette progression et ne pas figer une version dans l’interface ;
  - Conserver les deux liens vers les dépôts GitHub Ether d’origine et Ether-Remix dans le pied de menu.
- Régénérer `internal/admin/dist` après une modification de l’interface et exécuter les vérifications adaptées.
- Ne jamais publier les archives, notes de coordination privées ou secrets dans le dépôt.
