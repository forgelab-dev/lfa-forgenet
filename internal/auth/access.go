package auth

import (
	"maps"

	grpcHealth "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
)

// Level est ce qu'il faut pour appeler une méthode de l'API ou ouvrir une
// route WebSocket.
type Level int

// Niveaux d'accès. La valeur zéro est la plus fermée.
const (
	// LevelAdmin réserve l'appel aux administrateurs. C'est le niveau de tout
	// nom absent du tableau : une méthode oubliée n'est jamais ouverte.
	LevelAdmin Level = iota
	// LevelMember ouvre l'appel à tout compte actif.
	LevelMember
	// LevelPublic ouvre l'appel sans authentification.
	LevelPublic
)

// String donne le niveau tel que la documentation l'écrit.
func (l Level) String() string {
	switch l {
	case LevelPublic:
		return "public"
	case LevelMember:
		return "membre"
	default:
		return "administrateur"
	}
}

// Routes WebSocket des mesures en direct (ADR-0005, ADR-0010), sous la forme
// des motifs de http.ServeMux.
const (
	RouteMetricsSystem        = "GET /ws/v1/metrics/system"
	RouteMetricsContainer     = "GET /ws/v1/metrics/containers/{id}"
	RouteMetricsAllContainers = "GET /ws/v1/metrics/containers"
)

// access est le tableau unique de qui peut faire quoi : chaque méthode du
// contrat (« /paquet.Service/Méthode », le même nom en gRPC et en Connect) et
// chaque route WebSocket. TestAccess_ToutEstClasse échoue si une méthode du
// contrat y manque : ajouter une méthode oblige à décider qui l'appelle.
// docs/securite/droits.md en est la copie lisible, vérifiée par le même test.
var access = map[string]Level{
	// Sondes de santé, pour Docker et les répartiteurs de charge.
	grpcHealth.Health_Check_FullMethodName: LevelPublic,
	grpcHealth.Health_Watch_FullMethodName: LevelPublic,
	// List n'est pas une sonde : elle détaille l'état de chaque service.
	grpcHealth.Health_List_FullMethodName: LevelAdmin,

	// Ouvrir une session. Le jeton d'un lien à usage unique tient lieu
	// d'authentification (ADR-0014) ; « mot de passe oublié » répond pareil
	// qu'un compte existe ou non.
	forgenetv1.AuthService_Login_FullMethodName:                LevelPublic,
	forgenetv1.AuthService_GetLoginOptions_FullMethodName:      LevelPublic,
	forgenetv1.AuthService_InspectAccessLink_FullMethodName:    LevelPublic,
	forgenetv1.AuthService_RedeemAccessLink_FullMethodName:     LevelPublic,
	forgenetv1.AuthService_RequestPasswordReset_FullMethodName: LevelPublic,
	// Son propre compte, quel que soit son rôle.
	forgenetv1.AuthService_Logout_FullMethodName:         LevelMember,
	forgenetv1.AuthService_GetCurrentUser_FullMethodName: LevelMember,
	forgenetv1.AuthService_ChangePassword_FullMethodName: LevelMember,
	forgenetv1.AuthService_ChangeEmail_FullMethodName:    LevelMember,

	// Les membres consultent les conteneurs ; agir dessus reste aux
	// administrateurs. Les journaux sont ouverts aux membres : leur accès
	// est à revoir avec #185, une application pouvant y écrire des données
	// sensibles.
	forgenetv1.ContainerService_ListContainers_FullMethodName:      LevelMember,
	forgenetv1.ContainerService_GetContainer_FullMethodName:        LevelMember,
	forgenetv1.ContainerService_StreamContainerLogs_FullMethodName: LevelMember,
	forgenetv1.ContainerService_StartContainer_FullMethodName:      LevelAdmin,
	forgenetv1.ContainerService_StopContainer_FullMethodName:       LevelAdmin,
	forgenetv1.ContainerService_RestartContainer_FullMethodName:    LevelAdmin,

	// Les déploiements portent les fichiers Compose et leurs valeurs.
	forgenetv1.DeploymentService_CreateDeployment_FullMethodName:     LevelAdmin,
	forgenetv1.DeploymentService_GetDeployment_FullMethodName:        LevelAdmin,
	forgenetv1.DeploymentService_ListDeployments_FullMethodName:      LevelAdmin,
	forgenetv1.DeploymentService_CancelDeployment_FullMethodName:     LevelAdmin,
	forgenetv1.DeploymentService_RollbackDeployment_FullMethodName:   LevelAdmin,
	forgenetv1.DeploymentService_StreamDeploymentLogs_FullMethodName: LevelAdmin,
	forgenetv1.DeploymentService_StreamDeployment_FullMethodName:     LevelAdmin,
	forgenetv1.DeploymentService_DeleteStack_FullMethodName:          LevelAdmin,
	forgenetv1.DeploymentService_ListStacks_FullMethodName:           LevelAdmin,

	// Les domaines ne portent aucun secret : les membres les voient comme ils
	// voient les conteneurs ; les modifier reste aux administrateurs (ADR-0008).
	forgenetv1.DomainService_ListDomains_FullMethodName:  LevelMember,
	forgenetv1.DomainService_AddDomain_FullMethodName:    LevelAdmin,
	forgenetv1.DomainService_RemoveDomain_FullMethodName: LevelAdmin,

	// Le relais SMTP et son mot de passe (ADR-0015).
	forgenetv1.MailService_GetMailStatus_FullMethodName:     LevelAdmin,
	forgenetv1.MailService_SendTestMail_FullMethodName:      LevelAdmin,
	forgenetv1.MailService_SaveMailSettings_FullMethodName:  LevelAdmin,
	forgenetv1.MailService_DisableMail_FullMethodName:       LevelAdmin,
	forgenetv1.MailService_ResetMailSettings_FullMethodName: LevelAdmin,

	// Installer un template, c'est déployer.
	forgenetv1.MarketplaceService_ListTemplates_FullMethodName:   LevelAdmin,
	forgenetv1.MarketplaceService_GetTemplate_FullMethodName:     LevelAdmin,
	forgenetv1.MarketplaceService_InstallTemplate_FullMethodName: LevelAdmin,

	// Les mesures sont ouvertes aux membres (ADR-0005, ADR-0010), sauf leurs
	// flux gRPC, absents de l'ancienne liste.
	forgenetv1.MetricsService_GetSystemMetrics_FullMethodName:       LevelMember,
	forgenetv1.MetricsService_QuerySystemMetrics_FullMethodName:     LevelMember,
	forgenetv1.MetricsService_StreamSystemMetrics_FullMethodName:    LevelAdmin,
	forgenetv1.MetricsService_GetContainerMetrics_FullMethodName:    LevelMember,
	forgenetv1.MetricsService_QueryContainerMetrics_FullMethodName:  LevelMember,
	forgenetv1.MetricsService_StreamContainerMetrics_FullMethodName: LevelAdmin,
	RouteMetricsSystem:        LevelMember,
	RouteMetricsContainer:     LevelMember,
	RouteMetricsAllContainers: LevelMember,

	// Relier une application à une base (ADR-0018).
	forgenetv1.ServiceLinkService_ListServiceLinks_FullMethodName:  LevelAdmin,
	forgenetv1.ServiceLinkService_AddServiceLink_FullMethodName:    LevelAdmin,
	forgenetv1.ServiceLinkService_RemoveServiceLink_FullMethodName: LevelAdmin,

	// Les comptes de l'équipe.
	forgenetv1.TeamService_ListMembers_FullMethodName:         LevelAdmin,
	forgenetv1.TeamService_InviteMember_FullMethodName:        LevelAdmin,
	forgenetv1.TeamService_RenewInvitation_FullMethodName:     LevelAdmin,
	forgenetv1.TeamService_SuspendMember_FullMethodName:       LevelAdmin,
	forgenetv1.TeamService_ResumeMember_FullMethodName:        LevelAdmin,
	forgenetv1.TeamService_CloseMemberSessions_FullMethodName: LevelAdmin,
	forgenetv1.TeamService_UpdateMemberEmail_FullMethodName:   LevelAdmin,
	forgenetv1.TeamService_DeleteMember_FullMethodName:        LevelAdmin,

	// La télémétrie, désactivée par défaut (ADR-0017).
	forgenetv1.TelemetryService_GetTelemetryStatus_FullMethodName: LevelAdmin,
	forgenetv1.TelemetryService_EnableTelemetry_FullMethodName:    LevelAdmin,
	forgenetv1.TelemetryService_DisableTelemetry_FullMethodName:   LevelAdmin,

	// La mise à jour de ForgeNet (ADR-0011).
	forgenetv1.UpdateService_GetUpdateStatus_FullMethodName: LevelAdmin,
	forgenetv1.UpdateService_CheckForUpdates_FullMethodName: LevelAdmin,
	forgenetv1.UpdateService_StartUpdate_FullMethodName:     LevelAdmin,
}

// Access renvoie une copie du tableau des niveaux.
func Access() map[string]Level {
	return maps.Clone(access)
}

// LevelOf renvoie le niveau d'une méthode ou d'une route : LevelAdmin si elle
// n'est pas dans le tableau.
func LevelOf(name string) Level {
	return access[name]
}

// RequiredRole renvoie le rôle minimal d'une méthode ou d'une route non
// publique.
func RequiredRole(name string) store.Role {
	if LevelOf(name) == LevelMember {
		return store.RoleMember
	}
	return store.RoleAdmin
}
