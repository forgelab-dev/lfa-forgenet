# Qui peut faire quoi

Chaque méthode de l'API et chaque route WebSocket a un niveau d'accès :

- **public** : sans compte. Seulement les sondes de santé et ce qui sert à ouvrir une session (connexion, lien
  à usage unique, mot de passe oublié) ;
- **membre** : tout compte actif. Les membres consultent : conteneurs, domaines, mesures, et leur propre compte ;
- **administrateur** : tout le reste, dont chaque action qui change le serveur.

Un compte suspendu, un jeton révoqué ou expiré ne passent nulle part, quel que soit le rôle du compte.

La source est le tableau `access` de [`internal/auth/access.go`](../../internal/auth/access.go), lu par le
garde des portes gRPC et Connect et par les routes WebSocket. Une méthode qui n'y figure pas est réservée aux
administrateurs. Les tests de [`internal/transport/access_test.go`](../../internal/transport/access_test.go)
échouent si une méthode du contrat n'y est pas classée, appellent chaque méthode sur les trois portes avec
chaque sorte de compte et de jeton, et vérifient que cette page correspond au code.

Le nom d'une méthode est le même en gRPC et en Connect (`/paquet.Service/Méthode`). La santé gRPC n'est
servie qu'en gRPC ; en HTTP, `/healthz` et `/readyz` sont publics.

## Le tableau
### Routes WebSocket (mesures en direct)

| Méthode ou route | Niveau |
|---|---|
| `GET /ws/v1/metrics/containers` | membre |
| `GET /ws/v1/metrics/containers/{id}` | membre |
| `GET /ws/v1/metrics/system` | membre |

### forgenet.v1.AuthService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.AuthService/ChangeEmail` | membre |
| `/forgenet.v1.AuthService/ChangePassword` | membre |
| `/forgenet.v1.AuthService/GetCurrentUser` | membre |
| `/forgenet.v1.AuthService/GetLoginOptions` | public |
| `/forgenet.v1.AuthService/InspectAccessLink` | public |
| `/forgenet.v1.AuthService/Login` | public |
| `/forgenet.v1.AuthService/Logout` | membre |
| `/forgenet.v1.AuthService/RedeemAccessLink` | public |
| `/forgenet.v1.AuthService/RequestPasswordReset` | public |

### forgenet.v1.ContainerService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.ContainerService/GetContainer` | membre |
| `/forgenet.v1.ContainerService/ListContainers` | membre |
| `/forgenet.v1.ContainerService/RestartContainer` | administrateur |
| `/forgenet.v1.ContainerService/StartContainer` | administrateur |
| `/forgenet.v1.ContainerService/StopContainer` | administrateur |
| `/forgenet.v1.ContainerService/StreamContainerLogs` | membre |

### forgenet.v1.DeploymentService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.DeploymentService/CancelDeployment` | administrateur |
| `/forgenet.v1.DeploymentService/CreateDeployment` | administrateur |
| `/forgenet.v1.DeploymentService/DeleteStack` | administrateur |
| `/forgenet.v1.DeploymentService/GetDeployment` | administrateur |
| `/forgenet.v1.DeploymentService/ListDeployments` | administrateur |
| `/forgenet.v1.DeploymentService/ListStacks` | administrateur |
| `/forgenet.v1.DeploymentService/RollbackDeployment` | administrateur |
| `/forgenet.v1.DeploymentService/StreamDeployment` | administrateur |
| `/forgenet.v1.DeploymentService/StreamDeploymentLogs` | administrateur |

### forgenet.v1.DomainService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.DomainService/AddDomain` | administrateur |
| `/forgenet.v1.DomainService/ListDomains` | membre |
| `/forgenet.v1.DomainService/RemoveDomain` | administrateur |

### forgenet.v1.MailService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.MailService/DisableMail` | administrateur |
| `/forgenet.v1.MailService/GetMailStatus` | administrateur |
| `/forgenet.v1.MailService/ResetMailSettings` | administrateur |
| `/forgenet.v1.MailService/SaveMailSettings` | administrateur |
| `/forgenet.v1.MailService/SendTestMail` | administrateur |

### forgenet.v1.MarketplaceService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.MarketplaceService/GetTemplate` | administrateur |
| `/forgenet.v1.MarketplaceService/InstallTemplate` | administrateur |
| `/forgenet.v1.MarketplaceService/ListTemplates` | administrateur |

### forgenet.v1.MetricsService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.MetricsService/GetContainerMetrics` | membre |
| `/forgenet.v1.MetricsService/GetSystemMetrics` | membre |
| `/forgenet.v1.MetricsService/QueryContainerMetrics` | membre |
| `/forgenet.v1.MetricsService/QuerySystemMetrics` | membre |
| `/forgenet.v1.MetricsService/StreamContainerMetrics` | administrateur |
| `/forgenet.v1.MetricsService/StreamSystemMetrics` | administrateur |

### forgenet.v1.ServiceLinkService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.ServiceLinkService/AddServiceLink` | administrateur |
| `/forgenet.v1.ServiceLinkService/ListServiceLinks` | administrateur |
| `/forgenet.v1.ServiceLinkService/RemoveServiceLink` | administrateur |

### forgenet.v1.TeamService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.TeamService/CloseMemberSessions` | administrateur |
| `/forgenet.v1.TeamService/DeleteMember` | administrateur |
| `/forgenet.v1.TeamService/InviteMember` | administrateur |
| `/forgenet.v1.TeamService/ListMembers` | administrateur |
| `/forgenet.v1.TeamService/RenewInvitation` | administrateur |
| `/forgenet.v1.TeamService/ResumeMember` | administrateur |
| `/forgenet.v1.TeamService/SuspendMember` | administrateur |
| `/forgenet.v1.TeamService/UpdateMemberEmail` | administrateur |

### forgenet.v1.TelemetryService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.TelemetryService/DisableTelemetry` | administrateur |
| `/forgenet.v1.TelemetryService/EnableTelemetry` | administrateur |
| `/forgenet.v1.TelemetryService/GetTelemetryStatus` | administrateur |

### forgenet.v1.UpdateService

| Méthode ou route | Niveau |
|---|---|
| `/forgenet.v1.UpdateService/CheckForUpdates` | administrateur |
| `/forgenet.v1.UpdateService/GetUpdateStatus` | administrateur |
| `/forgenet.v1.UpdateService/StartUpdate` | administrateur |

### grpc.health.v1.Health

| Méthode ou route | Niveau |
|---|---|
| `/grpc.health.v1.Health/Check` | public |
| `/grpc.health.v1.Health/List` | administrateur |
| `/grpc.health.v1.Health/Watch` | public |
