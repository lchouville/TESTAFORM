// Fichiers d'import des sessions, tests et barèmes : colonnes (mêmes libellés que
// les exports du serveur, pour réimporter un export tel quel), exemple de ligne
// et textes de la boîte d'import. Les participants ont leur propre boîte.

export const IMPORT_KINDS = {
  sessions: {
    title: 'Importer des sessions',
    path: '/api/sessions/import',
    noun: ['session', 'sessions'],
    template: 'modele-import-sessions.csv',
    hint: 'Obligatoires : nom, date, catégorie (Événementiel, Groupe ou Éducation). Structure obligatoire pour l’administrateur de la Ligue ; tests séparés par « ; ».',
    duplicateLabel: 'Sessions déjà existantes (même structure, nom et date)',
    columns: [
      { key: 'name', label: 'Nom', required: true, aliases: ['nom', 'nomdelasession', 'session'] },
      { key: 'date', label: 'Date', required: true, aliases: ['date', 'datedelasession'] },
      { key: 'location', label: 'Lieu', aliases: ['lieu', 'site'] },
      { key: 'category', label: 'Catégorie', required: true, aliases: ['categorie', 'type'] },
      { key: 'status', label: 'Statut', aliases: ['statut', 'etat'] },
      { key: 'staff', label: 'Encadrants', aliases: ['encadrants', 'encadrant', 'encadrement'] },
      { key: 'structure', label: 'Structure', aliases: ['structure', 'club', 'etablissement'] },
      { key: 'tests', label: 'Tests', aliases: ['tests', 'testsproposes', 'test'] },
    ],
    example: ['Détection U14 printemps', '12/03/2027', 'Stade Mermoz, Rouen', 'Événementiel', 'Planifiée', 'M. Durand', 'AC Rouen', 'Course navette; Pompes'],
  },
  tests: {
    title: 'Importer des tests',
    path: '/api/tests/import',
    noun: ['test', 'tests'],
    template: 'modele-import-tests.csv',
    hint: 'Obligatoires : nom, qualité (nom d’une qualité existante), unité (nbre, sec, cm, m ou kg), sens (Plus grand = meilleur ou Plus petit = meilleur).',
    duplicateLabel: 'Tests déjà existants (même nom)',
    columns: [
      { key: 'name', label: 'Nom', required: true, aliases: ['nom', 'test', 'nomdutest'] },
      { key: 'quality', label: 'Qualité', required: true, aliases: ['qualite', 'qualitephysique'] },
      { key: 'unit', label: 'Unité', required: true, aliases: ['unite'] },
      { key: 'direction', label: 'Sens', required: true, aliases: ['sens', 'sensdenotation'] },
      { key: 'description', label: 'Description', aliases: ['description'] },
      { key: 'instructions', label: 'Consignes', aliases: ['consignes', 'consigne', 'instructions'] },
      { key: 'equipment', label: 'Matériel', aliases: ['materiel'] },
      { key: 'video_url', label: 'Vidéo', aliases: ['video', 'lienvideo', 'videourl'] },
    ],
    example: ['Course navette', 'Endurance', 'm', 'Plus grand = meilleur', 'Course entre deux lignes au rythme d’un signal sonore.', 'Échauffement de 5 minutes.', 'Bande sonore, plots', ''],
  },
  grids: {
    title: 'Importer des barèmes',
    path: '/api/grids/import',
    noun: ['règle', 'règles'],
    template: 'modele-import-baremes.csv',
    hint: 'Une ligne par règle. Obligatoires : test (nom), sexe (F ou M), tranche d’âge, niveau (libellé ou numéro), seuil. Attention : une mise à jour modifie les niveaux calculés.',
    duplicateLabel: 'Règles déjà existantes (même test, sexe, tranche d’âge et niveau)',
    columns: [
      { key: 'test', label: 'Test', required: true, aliases: ['test', 'nomdutest'] },
      { key: 'sex', label: 'Sexe', required: true, aliases: ['sexe', 'genre'] },
      { key: 'age_band', label: 'Tranche d’âge', required: true, aliases: ['tranchedage', 'tranche', 'age'] },
      { key: 'level', label: 'Niveau', required: true, aliases: ['niveau'] },
      { key: 'threshold', label: 'Seuil', required: true, aliases: ['seuil'] },
      { key: 'recommendations', label: 'Recommandations', aliases: ['recommandations', 'recommandation'] },
    ],
    example: ['Course navette', 'M', '11-18', 'Bien', '1200', 'Continuer à progresser.'],
  },
}
