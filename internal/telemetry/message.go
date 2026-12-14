// Package telemetry envoie la télémétrie opt-in de ForgeNet (ADR-0017) :
// une fois par jour, et seulement après l'accord d'un administrateur, un
// identifiant tiré au hasard, la version et l'architecture, rien d'autre.
package telemetry

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"runtime"

	"github.com/forgelab-dev/lfa-forgenet/internal/version"
)

// Schema est la version du format du message.
const Schema = 1

// Message est tout ce que la télémétrie envoie. NewMessage est le seul
// endroit qui le remplit, et un test vérifie qu'il ne porte que ces quatre
// champs : en ajouter un demande de modifier l'ADR-0017.
type Message struct {
	Schema  int    `json:"schema"`
	ID      string `json:"id"`
	Version string `json:"version"`
	Arch    string `json:"arch"`
}

// NewMessage construit le message quotidien de l'installation installID.
func NewMessage(installID string) Message {
	return Message{Schema: Schema, ID: installID, Version: version.Version, Arch: runtime.GOARCH}
}

// ForgetMessage demande au point de collecte d'effacer un identifiant, à la
// désactivation.
type ForgetMessage struct {
	Schema int    `json:"schema"`
	ID     string `json:"id"`
}

// NewForgetMessage construit la demande d'effacement de installID.
func NewForgetMessage(installID string) ForgetMessage {
	return ForgetMessage{Schema: Schema, ID: installID}
}

// NewInstallID tire un identifiant de 16 octets au hasard, en hexadécimal.
// Il ne dérive de rien (ni machine, ni domaine, ni compte) : on ne peut pas
// le relier au serveur.
func NewInstallID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("tirage de l'identifiant de télémétrie : %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// ValidInstallID dit si s a la forme d'un identifiant : 32 caractères
// hexadécimaux en minuscules, la règle du point de collecte.
func ValidInstallID(s string) bool {
	if len(s) != 32 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
