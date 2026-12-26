package docker

import (
	"context"
	"fmt"
	"strings"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/client"

	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator"
)

// Étiquettes posées par Docker Compose sur chaque conteneur d'une stack.
const (
	composeProjectLabel   = "com.docker.compose.project"
	composeServiceLabel   = "com.docker.compose.service"
	composeDependsOnLabel = "com.docker.compose.depends_on"
)

// StackContainers liste les conteneurs de la stack Compose project, arrêtés
// compris, avec les services dont chacun dépend.
func (e *Engine) StackContainers(ctx context.Context, project string) ([]orchestrator.StackContainer, error) {
	if strings.TrimSpace(project) == "" {
		return nil, fmt.Errorf("%w : le nom de la stack est obligatoire", orchestrator.ErrInvalidArgument)
	}
	res, err := e.cli.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: make(client.Filters).Add("label", composeProjectLabel+"="+project),
	})
	if err != nil {
		return nil, fmt.Errorf("liste des conteneurs de %s : %w", project, err)
	}
	containers := make([]orchestrator.StackContainer, 0, len(res.Items))
	for _, c := range res.Items {
		containers = append(containers, orchestrator.StackContainer{
			ID:        c.ID,
			Service:   c.Labels[composeServiceLabel],
			DependsOn: parseDependsOn(c.Labels[composeDependsOnLabel]),
			State:     fromState(c.State),
		})
	}
	return containers, nil
}

// parseDependsOn lit l'étiquette de Compose, de la forme
// « db:service_healthy:false,cache:service_started:true » : seul le nom du
// service compte ici.
func parseDependsOn(label string) []string {
	if label == "" {
		return nil
	}
	var services []string
	for entry := range strings.SplitSeq(label, ",") {
		name, _, _ := strings.Cut(strings.TrimSpace(entry), ":")
		if name != "" {
			services = append(services, name)
		}
	}
	return services
}

// Pause fige un conteneur (docker pause) : ses processus s'arrêtent net, sans
// être fermés.
func (e *Engine) Pause(ctx context.Context, id string) error {
	id, err := requireID(id)
	if err != nil {
		return err
	}
	if _, err := e.cli.ContainerPause(ctx, id, client.ContainerPauseOptions{}); err != nil {
		return engineError("pause du conteneur "+id, err)
	}
	return nil
}

// Unpause libère un conteneur figé. Un conteneur qui n'est plus figé, ou qui a
// disparu, n'est pas une erreur : il n'y a plus rien à libérer.
//
// L'état est lu avant : le démon refuse de libérer un conteneur qui n'est pas
// figé avec une erreur 500, la même qu'une vraie panne.
func (e *Engine) Unpause(ctx context.Context, id string) error {
	id, err := requireID(id)
	if err != nil {
		return err
	}
	res, err := e.cli.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		if cerrdefs.IsNotFound(err) {
			return nil
		}
		return engineError("inspection du conteneur "+id, err)
	}
	if res.Container.State == nil || !res.Container.State.Paused {
		return nil
	}
	if _, err := e.cli.ContainerUnpause(ctx, id, client.ContainerUnpauseOptions{}); err != nil {
		if cerrdefs.IsNotFound(err) {
			return nil
		}
		return engineError("reprise du conteneur "+id, err)
	}
	return nil
}
