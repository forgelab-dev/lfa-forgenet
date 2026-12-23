// Package backup sauvegarde les applications déployées (ADR-0020).
//
// Le second passage d'une sauvegarde se fait application figée, pour copier
// des fichiers cohérents. Freezer fige l'application et garantit qu'elle
// repart : à la fin de la copie, à l'échéance de la pause, à l'arrêt de
// ForgeNet, ou à son démarrage s'il a été interrompu pendant la pause.
package backup
