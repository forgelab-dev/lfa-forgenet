// Package store définit les interfaces et modèles de persistance de ForgeNet.
// Ces interfaces abstraient le stockage des utilisateurs, sessions, RBAC, journal d'audit et déploiements,
// permettant une implémentation SQLite par défaut et une extension ultérieure vers PostgreSQL sans impacter le domaine.
package store

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound est retourné lorsqu'une entité recherchée n'existe pas en base.
	ErrNotFound = errors.New("ressource non trouvée")
	// ErrConflict est retourné lorsqu'une contrainte d'unicité est violée (ex: username ou email déjà existant).
	ErrConflict = errors.New("conflit d'unicité sur la ressource")
	// ErrInvalidTransition est retourné quand la machine à états d'un déploiement interdit le changement demandé.
	ErrInvalidTransition = errors.New("transition d'état interdite")
	// ErrLastAdmin est retourné quand une suspension ou une suppression
	// laisserait le serveur sans administrateur actif.
	ErrLastAdmin = errors.New("c'est le dernier administrateur actif : le serveur doit en garder un")
)

// UnusablePasswordHash est l'empreinte d'un compte qui n'a pas encore choisi
// son mot de passe : aucune saisie ne lui correspond (ce n'est pas une
// empreinte bcrypt). Le compte s'ouvre par un lien à usage unique (ADR-0014).
const UnusablePasswordHash = "!"

// Role définit les permissions RBAC d'un utilisateur ou d'un token.
type Role string

const (
	// RoleAdmin donne un accès complet de gestion (orchestration, utilisateurs, proxy, secrets).
	RoleAdmin Role = "admin"
	// RoleMember donne un accès opérationnel restreint (lecture, statut, déploiement limité).
	RoleMember Role = "member"
)

// roleRank ordonne les rôles : un rôle accorde tous les droits des rangs inférieurs.
var roleRank = map[Role]int{RoleMember: 1, RoleAdmin: 2}

// IsValid vérifie que la valeur du rôle correspond à un rôle autorisé.
func (r Role) IsValid() bool {
	_, ok := roleRank[r]
	return ok
}

// Grants indique si le rôle r suffit pour une action qui exige required.
// Un rôle inconnu n'accorde rien.
func (r Role) Grants(required Role) bool {
	rank, ok := roleRank[r]
	return ok && rank >= roleRank[required] && required.IsValid()
}

// Lowest renvoie le moins élevé des deux rôles : un jeton ne peut pas
// donner plus de droits que son propriétaire n'en a aujourd'hui.
func Lowest(a, b Role) Role {
	if roleRank[a] <= roleRank[b] {
		return a
	}
	return b
}

// User représente un compte utilisateur dans le système d'authentification.
type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	// SuspendedAt date la suspension du compte ; nil s'il est actif. Un compte
	// suspendu ne se connecte plus, et aucun de ses jetons n'est accepté.
	SuspendedAt *time.Time `json:"suspended_at,omitempty"`
}

// Suspended dit si le compte est suspendu.
func (u *User) Suspended() bool {
	return u.SuspendedAt != nil
}

// Session représente une session active ou un token API persistant.
type Session struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	TokenHash  string     `json:"-"`
	Name       string     `json:"name"`
	Role       Role       `json:"role"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	Revoked    bool       `json:"revoked"`
}

// IsExpired indique si la session a dépassé sa date d'expiration.
func (s *Session) IsExpired() bool {
	return time.Now().UTC().After(s.ExpiresAt)
}

// IsActive indique si la session est valide et non révoquée.
func (s *Session) IsActive() bool {
	return !s.Revoked && !s.IsExpired()
}

// AuditEvent représente une entrée dans le journal d'audit horodaté des actions sensibles.
type AuditEvent struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Action    string    `json:"action"`   // ex: "container.start", "user.create", "domain.bind"
	Resource  string    `json:"resource"` // ex: "container:redis-prod", "user:admin"
	IPAddress string    `json:"ip_address,omitempty"`
	Metadata  string    `json:"metadata,omitempty"` // Détails structurés JSON
	Timestamp time.Time `json:"timestamp"`
}

// DeploymentSourceType indique d'où vient ce qu'un déploiement met en service.
type DeploymentSourceType string

const (
	// SourceCompose déploie une stack décrite par un fichier Docker Compose.
	SourceCompose DeploymentSourceType = "compose"
	// SourceGit construit puis déploie le contenu d'un dépôt Git.
	SourceGit DeploymentSourceType = "git"
	// SourceImage déploie une image Docker déjà construite.
	SourceImage DeploymentSourceType = "image"
)

// IsValid vérifie que le type de source est connu.
func (t DeploymentSourceType) IsValid() bool {
	switch t {
	case SourceCompose, SourceGit, SourceImage:
		return true
	}
	return false
}

// DeploymentState est l'état d'un déploiement dans son cycle de vie.
//
// Le store a ses propres valeurs plutôt que l'énumération protobuf : la
// persistance ne dépend pas du contrat réseau, que la couche transport traduit.
type DeploymentState string

// États du cycle de vie, dans l'ordre de deploy.proto.
const (
	DeploymentPending        DeploymentState = "pending"
	DeploymentBuilding       DeploymentState = "building"
	DeploymentDeploying      DeploymentState = "deploying"
	DeploymentHealthChecking DeploymentState = "health_checking"
	DeploymentSuccess        DeploymentState = "success"
	DeploymentFailed         DeploymentState = "failed"
	DeploymentCancelled      DeploymentState = "cancelled"
	DeploymentRollingBack    DeploymentState = "rolling_back"
	DeploymentRolledBack     DeploymentState = "rolled_back"
)

// deploymentTransitions reprend les transitions autorisées par deploy.proto.
// Un état absent des clés est final.
var deploymentTransitions = map[DeploymentState][]DeploymentState{
	DeploymentPending:        {DeploymentBuilding, DeploymentCancelled},
	DeploymentBuilding:       {DeploymentDeploying, DeploymentFailed, DeploymentCancelled},
	DeploymentDeploying:      {DeploymentHealthChecking, DeploymentFailed, DeploymentCancelled},
	DeploymentHealthChecking: {DeploymentSuccess, DeploymentFailed, DeploymentRollingBack},
	DeploymentRollingBack:    {DeploymentRolledBack, DeploymentFailed},
}

// IsValid vérifie que l'état est l'un des états du cycle de vie.
func (s DeploymentState) IsValid() bool {
	switch s {
	case DeploymentPending, DeploymentBuilding, DeploymentDeploying, DeploymentHealthChecking,
		DeploymentSuccess, DeploymentFailed, DeploymentCancelled, DeploymentRollingBack, DeploymentRolledBack:
		return true
	}
	return false
}

// IsTerminal indique qu'aucune transition ne part plus de cet état.
func (s DeploymentState) IsTerminal() bool {
	_, hasNext := deploymentTransitions[s]
	return s.IsValid() && !hasNext
}

// CanTransitionTo indique si le passage de s à next est autorisé.
func (s DeploymentState) CanTransitionTo(next DeploymentState) bool {
	for _, allowed := range deploymentTransitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// Deployment représente une opération de déploiement et son état.
type Deployment struct {
	ID         string               `json:"id"`
	ProjectID  string               `json:"project_id"`
	SourceType DeploymentSourceType `json:"source_type"`
	// SourceContent garde la source telle que reçue : le fichier Compose, ou la
	// description d'une source Git ou image.
	SourceContent        string          `json:"source_content"`
	State                DeploymentState `json:"state"`
	ErrorMessage         string          `json:"error_message,omitempty"`
	TargetEnv            string          `json:"target_env"`
	PreviousDeploymentID string          `json:"previous_deployment_id,omitempty"`
	TriggeredBy          string          `json:"triggered_by"` // ex: "user:123", "system:auto-rollback"
	// RequestID est la clé d'idempotence fournie par le client ; vide si aucune.
	RequestID  string     `json:"request_id,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	// Template est l'identifiant du template du Marketplace installé ; vide
	// pour un fichier Compose déployé à la main.
	Template string `json:"template,omitempty"`
	// VariablesSealed porte les valeurs de l'installation, chiffrées ensemble
	// par le serveur (ADR-0019) ; nil sans variable. Jamais sérialisé.
	VariablesSealed []byte `json:"-"`
	// TCPServices sont les services du template qui déclarent un port tcp :
	// ForgeNet les branche sur le réseau interne de la base (ADR-0018). Vide
	// pour un fichier Compose déployé à la main.
	TCPServices []TCPService `json:"tcp_services,omitempty"`
}

// TCPService est un service joignable par d'autres applications du serveur,
// et le port où il écoute dans son conteneur.
type TCPService struct {
	Service string `json:"service"`
	Port    int    `json:"port"`
}

// LogStream est le flux de sortie d'une ligne de journal.
type LogStream string

const (
	// LogStdout est la sortie standard.
	LogStdout LogStream = "stdout"
	// LogStderr est la sortie d'erreur ; docker compose y écrit aussi sa progression.
	LogStderr LogStream = "stderr"
)

// DeploymentLog est une ligne du journal d'exécution d'un déploiement.
type DeploymentLog struct {
	DeploymentID string
	// EmittedAt est unique pour un déploiement : il ordonne le journal et sert
	// de curseur pour reprendre la lecture.
	EmittedAt time.Time
	Stream    LogStream
	Step      string // ex: "validate", "deploy", "health_check", "result"
	Message   string
}

// Domain relie un nom de domaine au service d'un projet déployé : le reverse
// proxy le sert et transmet son trafic au service (ADR-0008).
type Domain struct {
	ID        string    `json:"id"`
	Host      string    `json:"host"` // normalisé : minuscules, punycode
	ProjectID string    `json:"project_id"`
	Service   string    `json:"service"` // service du fichier Compose
	Port      int       `json:"port"`    // port du service dans son conteneur
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// ServiceLink branche le service d'une application sur le réseau des services
// d'une base installée depuis le Marketplace (ADR-0018) : ce service, et lui
// seul, joint la base.
type ServiceLink struct {
	ID                string    `json:"id"`
	DatabaseProjectID string    `json:"database_project_id"`
	AppProjectID      string    `json:"app_project_id"`
	AppService        string    `json:"app_service"` // service du fichier Compose de l'application
	CreatedBy         string    `json:"created_by"`
	CreatedAt         time.Time `json:"created_at"`
}

// ActionPurpose est l'usage d'un lien à usage unique (ADR-0014).
type ActionPurpose string

const (
	// PurposeFirstLogin fait choisir son mot de passe au premier administrateur.
	PurposeFirstLogin ActionPurpose = "first_login"
	// PurposePasswordReset remplace un mot de passe oublié.
	PurposePasswordReset ActionPurpose = "password_reset"
	// PurposeInvitation fait choisir son mot de passe à un membre invité.
	PurposeInvitation ActionPurpose = "invitation"
)

// IsValid vérifie que l'usage est connu.
func (p ActionPurpose) IsValid() bool {
	switch p {
	case PurposeFirstLogin, PurposePasswordReset, PurposeInvitation:
		return true
	}
	return false
}

// ActionToken est un lien à usage unique : il fait choisir un mot de passe.
// Le jeton lui-même n'est jamais stocké, seulement son empreinte.
type ActionToken struct {
	ID        string
	UserID    string
	Purpose   ActionPurpose
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedBy string // ex: "user:123", "system:cli"
	CreatedAt time.Time
}

// UserStore définit les opérations de persistance sur les utilisateurs.
type UserStore interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	ListUsers(ctx context.Context) ([]*User, error)
	UpdateUser(ctx context.Context, user *User) error
	// SetPassword remplace l'empreinte du mot de passe et révoque, dans la
	// même transaction, toutes les sessions et tous les jetons du compte sauf
	// keepSessionID (vide : tous), ainsi que ses liens à usage unique encore
	// inutilisés. Renvoie le nombre de sessions révoquées, ou ErrNotFound si
	// le compte n'existe pas.
	SetPassword(ctx context.Context, userID, passwordHash, keepSessionID string) (int64, error)
	// SetEmail remplace l'adresse du compte et annule, dans la même
	// transaction, ses liens à usage unique encore inutilisés : ils sont
	// partis vers l'ancienne adresse. Les sessions restent ouvertes. Renvoie
	// le nombre de liens annulés ; ErrConflict si l'adresse est prise ;
	// ErrNotFound si le compte n'existe pas.
	SetEmail(ctx context.Context, userID, email string) (int64, error)
	// SuspendUser suspend le compte à la date at et ferme, dans la même
	// transaction, toutes ses sessions et tous ses jetons, et annule ses liens
	// à usage unique inutilisés. Un compte déjà suspendu garde sa date.
	// Renvoie le nombre de sessions fermées ; ErrNotFound si le compte
	// n'existe pas ; ErrLastAdmin si c'est le dernier administrateur actif.
	SuspendUser(ctx context.Context, id string, at time.Time) (int64, error)
	// ResumeUser réactive un compte suspendu ; ErrNotFound s'il n'existe pas.
	ResumeUser(ctx context.Context, id string) error
	// RevokeUserSessions ferme les sessions et les jetons du compte, sauf
	// keepSessionID (vide : tous). Renvoie le nombre de sessions fermées ;
	// ErrNotFound si le compte n'existe pas.
	RevokeUserSessions(ctx context.Context, userID, keepSessionID string) (int64, error)
	// DeleteUser supprime le compte, ses sessions, jetons et liens. Le journal
	// d'audit garde ses entrées. ErrNotFound si le compte n'existe pas ;
	// ErrLastAdmin si c'est le dernier administrateur actif.
	DeleteUser(ctx context.Context, id string) error
	CountUsers(ctx context.Context) (int64, error)
}

// SessionStore définit les opérations de persistance sur les sessions et tokens API.
type SessionStore interface {
	CreateSession(ctx context.Context, session *Session) error
	GetSessionByID(ctx context.Context, id string) (*Session, error)
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error)
	TouchSession(ctx context.Context, id string, lastUsed time.Time) error
	RevokeSession(ctx context.Context, id string) error
	DeleteExpiredSessions(ctx context.Context) error
}

// ActionTokenStore garde les liens à usage unique (ADR-0014).
type ActionTokenStore interface {
	// CreateActionToken enregistre le lien et supprime, dans la même
	// transaction, les liens inutilisés du même usage pour le même compte : un
	// nouveau lien annule les précédents.
	CreateActionToken(ctx context.Context, t *ActionToken) error
	// GetActiveActionToken renvoie le lien d'empreinte tokenHash s'il n'a ni
	// servi ni expiré à now ; ErrNotFound sinon, sans distinguer les cas.
	GetActiveActionToken(ctx context.Context, tokenHash string, now time.Time) (*ActionToken, error)
	// ListActiveActionTokens renvoie les liens de l'usage purpose qui n'ont
	// ni servi ni expiré à now, tous comptes confondus.
	ListActiveActionTokens(ctx context.Context, purpose ActionPurpose, now time.Time) ([]*ActionToken, error)
	// RedeemActionToken utilise le lien en une transaction : il le marque
	// utilisé s'il valait encore à now, fixe le mot de passe du compte, ferme
	// toutes ses sessions et jetons et annule ses autres liens. Renvoie le
	// lien et le nombre de sessions fermées, ou ErrNotFound si le lien ne
	// valait plus : deux appels simultanés ne peuvent pas l'utiliser tous deux.
	RedeemActionToken(ctx context.Context, tokenHash string, now time.Time, passwordHash string) (*ActionToken, int64, error)
}

// AuditStore définit les opérations de journalisation d'audit.
type AuditStore interface {
	Record(ctx context.Context, event *AuditEvent) error
	List(ctx context.Context, limit, offset int) ([]*AuditEvent, error)
}

// DeploymentStore définit les opérations de persistance sur les déploiements.
type DeploymentStore interface {
	// CreateDeployment renvoie ErrConflict si la clé d'idempotence est déjà prise.
	CreateDeployment(ctx context.Context, d *Deployment) error
	GetDeployment(ctx context.Context, id string) (*Deployment, error)
	GetDeploymentByRequestID(ctx context.Context, requestID string) (*Deployment, error)
	// ListDeployments liste du plus récent au plus ancien ; projectID vide liste tout.
	ListDeployments(ctx context.Context, projectID string, limit, offset int) ([]*Deployment, error)
	// ListDeploymentsByState liste les déploiements d'un état, du plus ancien au
	// plus récent : c'est l'ordre dans lequel l'exécuteur les traite.
	ListDeploymentsByState(ctx context.Context, state DeploymentState, limit int) ([]*Deployment, error)
	// TransitionDeployment fait passer le déploiement de from à to, avec errMsg
	// pour un échec. Il renvoie ErrInvalidTransition si la machine à états
	// l'interdit, et ErrConflict si l'état n'est plus from (une annulation et
	// l'exécuteur qui avancent en même temps).
	TransitionDeployment(ctx context.Context, id string, from, to DeploymentState, errMsg string) (*Deployment, error)
	// AppendDeploymentLogs ajoute des lignes de journal, en une transaction.
	AppendDeploymentLogs(ctx context.Context, logs []*DeploymentLog) error
	// ListDeploymentLogs lit le journal d'un déploiement dans l'ordre, à partir
	// de la première ligne strictement postérieure à after (zéro : depuis le début).
	ListDeploymentLogs(ctx context.Context, deploymentID string, after time.Time, limit int) ([]*DeploymentLog, error)
}

// DomainStore définit les opérations de persistance sur les domaines.
type DomainStore interface {
	// CreateDomain renvoie ErrConflict si le nom de domaine est déjà pris.
	CreateDomain(ctx context.Context, d *Domain) error
	GetDomain(ctx context.Context, id string) (*Domain, error)
	// ListDomains liste par nom de domaine ; projectID vide liste tout.
	ListDomains(ctx context.Context, projectID string) ([]*Domain, error)
	// DeleteDomain renvoie ErrNotFound si le domaine n'existe pas.
	DeleteDomain(ctx context.Context, id string) error
}

// ServiceLinkStore définit les opérations de persistance sur les liaisons
// entre une application et une base.
type ServiceLinkStore interface {
	// CreateServiceLink renvoie ErrConflict si ce service est déjà relié à
	// cette base.
	CreateServiceLink(ctx context.Context, l *ServiceLink) error
	GetServiceLink(ctx context.Context, id string) (*ServiceLink, error)
	// ListServiceLinks liste les liaisons où projectID est la base ou
	// l'application, triées par base, application puis service ; projectID
	// vide liste tout.
	ListServiceLinks(ctx context.Context, projectID string) ([]*ServiceLink, error)
	// DeleteServiceLink renvoie ErrNotFound si la liaison n'existe pas.
	DeleteServiceLink(ctx context.Context, id string) error
}

// MailSettings sont les réglages du relais SMTP faits depuis le dashboard
// (ADR-0015). Ils l'emportent sur ceux de .env tant qu'ils existent.
type MailSettings struct {
	// Disabled : l'envoi a été coupé depuis le dashboard. Les autres champs
	// restent, pour rouvrir l'envoi sans tout ressaisir.
	Disabled bool
	Host     string
	Port     int
	TLS      string
	Username string
	// PasswordSealed est le mot de passe du relais chiffré par le serveur ;
	// vide sans authentification.
	PasswordSealed []byte
	From           string
	// UpdatedBy est l'identifiant du compte qui a enregistré.
	UpdatedBy string
	UpdatedAt time.Time
}

// MailSettingsStore garde les réglages du relais faits depuis le dashboard.
type MailSettingsStore interface {
	// GetMailSettings renvoie ErrNotFound tant que rien n'a été enregistré
	// depuis le dashboard.
	GetMailSettings(ctx context.Context) (*MailSettings, error)
	// SaveMailSettings remplace les réglages d'un bloc.
	SaveMailSettings(ctx context.Context, m *MailSettings) error
	// DeleteMailSettings rend la main à .env ; sans erreur s'il n'y avait rien.
	// Renvoie true si des réglages ont été effacés.
	DeleteMailSettings(ctx context.Context) (bool, error)
}

// Telemetry est l'activation de la télémétrie opt-in (ADR-0017). Elle
// n'existe en base que tant que la télémétrie est activée.
type Telemetry struct {
	// InstallID est l'identifiant tiré au hasard à l'activation : 32
	// caractères hexadécimaux, qui ne dérivent de rien.
	InstallID string
	// EnabledBy est l'identifiant du compte qui a activé ; vide quand
	// l'activation vient de la ligne de commande (install.sh).
	EnabledBy string
	EnabledAt time.Time
	// LastSentAt est le dernier envoi réussi ; nil avant le premier.
	LastSentAt *time.Time
}

// Usages des secrets chiffrés en base (sealed.Box) : chacun est lié à son
// chiffré, qui ne s'ouvre pas sous un autre usage.
const (
	SealedMailPassword        = "mail_settings.password"
	SealedDeploymentVariables = "deployment.variables"
)

// SealedColumn est une colonne qui garde des secrets chiffrés, repérés par la
// colonne id de leur table.
type SealedColumn struct {
	Table   string
	Column  string
	Purpose string
}

// SealedColumns liste toutes les colonnes chiffrées : la rotation de la clé
// les rechiffre toutes (#209). Un test vérifie que le schéma n'en a pas
// d'autre.
var SealedColumns = []SealedColumn{
	{Table: "mail_settings", Column: "password_sealed", Purpose: SealedMailPassword},
	{Table: "deployments", Column: "variables_sealed", Purpose: SealedDeploymentVariables},
}

// SecretStore rechiffre les secrets gardés en base.
type SecretStore interface {
	// ResealSecrets passe chaque secret de SealedColumns à reseal et écrit ce
	// qu'il rend, en une seule transaction : si reseal échoue une fois, rien
	// ne change. Renvoie le nombre de secrets rechiffrés.
	ResealSecrets(ctx context.Context, reseal func(purpose string, sealed []byte) ([]byte, error)) (int, error)
}

// AppPause note une application figée pendant une sauvegarde (ADR-0020). Elle
// est écrite avant de figer : si ForgeNet s'arrête pendant la pause, il libère
// ces conteneurs à son démarrage.
type AppPause struct {
	ProjectID  string
	Containers []string // dans l'ordre où ils ont été figés
	PausedAt   time.Time
	Deadline   time.Time // au-delà, l'application repart
}

// BackupSettings sont les réglages de sauvegarde d'une application.
type BackupSettings struct {
	ProjectID  string
	PauseLimit time.Duration // de 5 secondes à 10 minutes
	UpdatedBy  string
	UpdatedAt  time.Time
}

// BackupStore garde les pauses en cours et les réglages des sauvegardes.
type BackupStore interface {
	// CreateAppPause renvoie ErrConflict si l'application est déjà figée.
	CreateAppPause(ctx context.Context, p *AppPause) error
	// DeleteAppPause renvoie ErrNotFound si l'application n'est pas notée figée.
	DeleteAppPause(ctx context.Context, projectID string) error
	ListAppPauses(ctx context.Context) ([]*AppPause, error)
	// GetBackupSettings renvoie ErrNotFound si l'application n'a pas de réglage.
	GetBackupSettings(ctx context.Context, projectID string) (*BackupSettings, error)
	SaveBackupSettings(ctx context.Context, s *BackupSettings) error
}

// TelemetryStore garde l'activation de la télémétrie.
type TelemetryStore interface {
	// GetTelemetry renvoie ErrNotFound tant que la télémétrie est désactivée.
	GetTelemetry(ctx context.Context) (*Telemetry, error)
	// EnableTelemetry enregistre l'activation et renvoie true ; déjà
	// activée, elle garde l'identifiant en place et renvoie false.
	EnableTelemetry(ctx context.Context, t *Telemetry) (bool, error)
	// DisableTelemetry efface l'activation, identifiant compris, et renvoie
	// l'identifiant effacé ; vide s'il n'y avait rien.
	DisableTelemetry(ctx context.Context) (string, error)
	// MarkTelemetrySent note un envoi réussi, seulement si installID est
	// toujours l'identifiant en place.
	MarkTelemetrySent(ctx context.Context, installID string, at time.Time) error
}

// Store est l'interface globale du registre de persistance.
type Store interface {
	Users() UserStore
	Sessions() SessionStore
	Audit() AuditStore
	Deployments() DeploymentStore
	Domains() DomainStore
	ServiceLinks() ServiceLinkStore
	ActionTokens() ActionTokenStore
	MailSettings() MailSettingsStore
	Telemetry() TelemetryStore
	Secrets() SecretStore
	Backups() BackupStore
	Ping(ctx context.Context) error
	Close() error
}
