package docker

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
)

// ErrForeignNetwork indique un réseau du même nom que ForgeNet n'a pas créé :
// ForgeNet n'y branche aucune application (ADR-0008).
var ErrForeignNetwork = errors.New("réseau existant non créé par ForgeNet")

// ErrAddressPoolExhausted indique que Docker n'a plus de plage d'adresses
// libre pour un nouveau réseau : chaque stack et chaque base reliable en
// consomme une (ADR-0018).
var ErrAddressPoolExhausted = errors.New("la réserve d'adresses de Docker est épuisée : " +
	"retirez des applications inutilisées, ou élargissez default-address-pools dans /etc/docker/daemon.json")

// EnsureNetwork crée le réseau pont name, avec ses étiquettes, s'il n'existe
// pas. Un réseau existant doit porter toutes ces étiquettes.
func (e *Engine) EnsureNetwork(ctx context.Context, name string, labels map[string]string) error {
	return e.ensureNetwork(ctx, name, labels, false)
}

// EnsureInternalNetwork fait comme EnsureNetwork pour un réseau interne
// (internal: true), qui ne mène nulle part hors du serveur. Un réseau existant
// qui n'est pas interne est refusé, même avec les bonnes étiquettes.
func (e *Engine) EnsureInternalNetwork(ctx context.Context, name string, labels map[string]string) error {
	return e.ensureNetwork(ctx, name, labels, true)
}

func (e *Engine) ensureNetwork(ctx context.Context, name string, labels map[string]string, internal bool) error {
	res, err := e.cli.NetworkInspect(ctx, name, client.NetworkInspectOptions{})
	switch {
	case err == nil:
		if err := checkOwned(name, res.Network.Labels, labels); err != nil {
			return err
		}
		if internal && !res.Network.Internal {
			return fmt.Errorf("%w : %s (réseau non interne)", ErrForeignNetwork, name)
		}
		return nil
	case !cerrdefs.IsNotFound(err):
		return engineError("inspection du réseau "+name, err)
	}

	_, err = e.cli.NetworkCreate(ctx, name, client.NetworkCreateOptions{
		Driver: "bridge", Internal: internal, Labels: maps.Clone(labels),
	})
	if err != nil && cerrdefs.IsConflict(err) {
		// Créé entre-temps par un autre appel : on vérifie qu'il est bien le nôtre.
		return e.ensureNetwork(ctx, name, labels, internal)
	}
	if err != nil && strings.Contains(err.Error(), "address pool") {
		// Le démon ne donne pas de code d'erreur propre à ce cas : son message
		// est la seule trace (« fully subnetted », « non-overlapping … pool »).
		return fmt.Errorf("création du réseau %s : %w", name, ErrAddressPoolExhausted)
	}
	if err != nil {
		return engineError("création du réseau "+name, err)
	}
	return nil
}

// RemoveNetwork débranche tous les conteneurs du réseau name, puis le retire.
// Un réseau absent n'est pas une erreur ; un réseau sans ces étiquettes n'est
// pas à ForgeNet et reste en place.
func (e *Engine) RemoveNetwork(ctx context.Context, name string, labels map[string]string) error {
	res, err := e.cli.NetworkInspect(ctx, name, client.NetworkInspectOptions{})
	if cerrdefs.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return engineError("inspection du réseau "+name, err)
	}
	if err := checkOwned(name, res.Network.Labels, labels); err != nil {
		return err
	}
	for id := range res.Network.Containers {
		_, err := e.cli.NetworkDisconnect(ctx, name, client.NetworkDisconnectOptions{Container: id, Force: true})
		if err != nil && !cerrdefs.IsNotFound(err) {
			return engineError(fmt.Sprintf("débranchement du conteneur %s de %s", id, name), err)
		}
	}
	if _, err := e.cli.NetworkRemove(ctx, name, client.NetworkRemoveOptions{}); err != nil && !cerrdefs.IsNotFound(err) {
		return engineError("retrait du réseau "+name, err)
	}
	return nil
}

// ListNetworks renvoie le nom des réseaux qui portent toutes ces étiquettes.
func (e *Engine) ListNetworks(ctx context.Context, labels map[string]string) ([]string, error) {
	filters := client.Filters{}
	for k, v := range labels {
		filters.Add("label", k+"="+v)
	}
	res, err := e.cli.NetworkList(ctx, client.NetworkListOptions{Filters: filters})
	if err != nil {
		return nil, engineError("liste des réseaux", err)
	}
	names := make([]string, 0, len(res.Items))
	for _, n := range res.Items {
		names = append(names, n.Name)
	}
	slices.Sort(names)
	return names, nil
}

// checkOwned vérifie que le réseau name porte toutes les étiquettes de ForgeNet.
func checkOwned(name string, have, want map[string]string) error {
	for k, v := range want {
		if have[k] != v {
			return fmt.Errorf("%w : %s (étiquette %s=%s absente)", ErrForeignNetwork, name, k, v)
		}
	}
	return nil
}

// ConnectToNetwork branche le conteneur sur le réseau avec ces alias DNS. Déjà
// branché avec eux, il n'y a rien à faire ; branché sans eux, il est rebranché.
func (e *Engine) ConnectToNetwork(ctx context.Context, networkName, containerID string, aliases []string) error {
	res, err := e.inspect(ctx, containerID)
	if err != nil {
		return err
	}
	if settings := res.Container.NetworkSettings; settings != nil {
		if ep, ok := settings.Networks[networkName]; ok && ep != nil {
			if hasAll(ep.Aliases, aliases) {
				return nil
			}
			if err := e.DisconnectFromNetwork(ctx, networkName, containerID); err != nil {
				return err
			}
		}
	}

	_, err = e.cli.NetworkConnect(ctx, networkName, client.NetworkConnectOptions{
		Container:      containerID,
		EndpointConfig: &network.EndpointSettings{Aliases: slices.Clone(aliases)},
	})
	if err != nil {
		return engineError(fmt.Sprintf("branchement du conteneur %s sur %s", containerID, networkName), err)
	}
	return nil
}

// DisconnectFromNetwork débranche le conteneur du réseau. Un conteneur absent
// ou déjà débranché n'est pas une erreur : l'état est lu avant d'agir, plutôt
// que déduit du message d'erreur du démon.
func (e *Engine) DisconnectFromNetwork(ctx context.Context, networkName, containerID string) error {
	res, err := e.inspect(ctx, containerID)
	if errors.Is(err, orchestrator.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if settings := res.Container.NetworkSettings; settings == nil || settings.Networks[networkName] == nil {
		return nil
	}
	_, err = e.cli.NetworkDisconnect(ctx, networkName, client.NetworkDisconnectOptions{Container: containerID})
	if err != nil {
		return engineError(fmt.Sprintf("débranchement du conteneur %s de %s", containerID, networkName), err)
	}
	return nil
}

func hasAll(have, want []string) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}
