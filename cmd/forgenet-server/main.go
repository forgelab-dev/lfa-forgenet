// Package main est le point d'entrée exécutable du binaire forgenet-server (control plane).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"

	"github.com/forgelab-dev/lfa-forgenet/internal/audit"
	"github.com/forgelab-dev/lfa-forgenet/internal/auth"
	"github.com/forgelab-dev/lfa-forgenet/internal/backup"
	"github.com/forgelab-dev/lfa-forgenet/internal/certwatch"
	"github.com/forgelab-dev/lfa-forgenet/internal/config"
	"github.com/forgelab-dev/lfa-forgenet/internal/deploy"
	"github.com/forgelab-dev/lfa-forgenet/internal/domains"
	"github.com/forgelab-dev/lfa-forgenet/internal/health"
	"github.com/forgelab-dev/lfa-forgenet/internal/logging"
	"github.com/forgelab-dev/lfa-forgenet/internal/mail"
	"github.com/forgelab-dev/lfa-forgenet/internal/marketplace"
	"github.com/forgelab-dev/lfa-forgenet/internal/metrics"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/compose"
	"github.com/forgelab-dev/lfa-forgenet/internal/orchestrator/docker"
	"github.com/forgelab-dev/lfa-forgenet/internal/proxy"
	"github.com/forgelab-dev/lfa-forgenet/internal/servicenet"
	"github.com/forgelab-dev/lfa-forgenet/internal/store"
	"github.com/forgelab-dev/lfa-forgenet/internal/store/sqlite"
	"github.com/forgelab-dev/lfa-forgenet/internal/telemetry"
	"github.com/forgelab-dev/lfa-forgenet/internal/transport/connectapi"
	transportGRPC "github.com/forgelab-dev/lfa-forgenet/internal/transport/grpc"
	transportHTTP "github.com/forgelab-dev/lfa-forgenet/internal/transport/http"
	"github.com/forgelab-dev/lfa-forgenet/internal/transport/ws"
	"github.com/forgelab-dev/lfa-forgenet/internal/update"
	"github.com/forgelab-dev/lfa-forgenet/internal/version"
	forgenetv1 "github.com/forgelab-dev/lfa-forgenet/pkg/gen/forgenet/v1"
	"github.com/forgelab-dev/lfa-forgenet/templates"
)

// main se contente de traduire l'erreur de run en code de sortie : toute la
// logique vit dans run, pour que ses defer s'exécutent avant os.Exit.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Stdin, os.Stdout); err != nil {
		if !errors.Is(err, errAlreadyReported) {
			fmt.Fprintf(os.Stderr, "forgenet-server : %v\n", err)
		}
		stop()
		var usage usageError
		if errors.As(err, &usage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

// errAlreadyReported signale une erreur déjà écrite dans le journal structuré.
var errAlreadyReported = errors.New("erreur déjà journalisée")

// usageError signale une ligne de commande mal formée : code de sortie 2,
// comme le veut l'usage des commandes Unix.
type usageError string

func (e usageError) Error() string { return string(e) }

// run lit les options, charge la configuration et sert jusqu'à l'annulation de ctx.
// « forgenet-server user … » administre les comptes et « forgenet-server
// update … » met l'installation à jour (ADR-0011), au lieu de servir.
func run(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) > 0 && args[0] == "user" {
		return runUser(ctx, args[1:], stdin, stdout)
	}
	if len(args) > 0 && args[0] == "update" {
		return runUpdate(ctx, args[1:], stdout)
	}
	if len(args) > 0 && args[0] == "mail" {
		return runMail(ctx, args[1:], stdout)
	}
	if len(args) > 0 && args[0] == "telemetry" {
		return runTelemetry(ctx, args[1:], stdout)
	}
	if len(args) > 0 && args[0] == "secrets" {
		return runSecrets(ctx, args[1:], stdin, stdout)
	}

	flags := flag.NewFlagSet("forgenet-server", flag.ContinueOnError)
	var (
		configPath  string
		showVersion bool
	)
	flags.StringVar(&configPath, "config", "", "Chemin vers le fichier de configuration (YAML)")
	flags.StringVar(&configPath, "c", "", "Chemin vers le fichier de configuration (raccourci)")
	flags.BoolVar(&showVersion, "version", false, "Affiche la version du binaire et quitte")
	flags.BoolVar(&showVersion, "v", false, "Affiche la version du binaire (raccourci)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	// Sans sous-commande connue, le binaire sert. Un argument en trop ne doit
	// jamais démarrer le serveur : lancé dans le conteneur (docker exec), il
	// en ouvrirait un second à côté de celui qui tourne.
	if flags.NArg() > 0 {
		return usageError(fmt.Sprintf("commande inconnue : %s (commandes : user, update, mail, telemetry ; sans commande, le serveur démarre)",
			flags.Arg(0)))
	}

	if showVersion {
		info := version.Get()
		_, err := fmt.Fprintf(stdout, "forgenet-server %s (%s, %s, %s)\n", info.Version, info.GitCommit, info.BuildDate, info.GoVersion)
		return err
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	return runServer(ctx, cfg)
}

// runServer assemble les composants du serveur et sert jusqu'à l'annulation de ctx.
func runServer(ctx context.Context, cfg *config.Config) error {
	logger := logging.New(cfg.Log)
	buildInfo := version.Get()
	logger.Info().
		Str("version", buildInfo.Version).
		Str("commit", buildInfo.GitCommit).
		Str("environment", cfg.Environment).
		Str("http_addr", cfg.Server.HTTPAddress()).
		Str("grpc_addr", cfg.Server.GRPCAddress()).
		Msg("démarrage de ForgeNet Server")

	// La base est ouverte (et migrée) avant d'écouter : un serveur qui accepte
	// du trafic sans schéma à jour répondrait par des erreurs.
	db, err := sqlite.Open(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("base de données : %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error().Err(err).Msg("fermeture de la base de données")
		}
	}()

	healthService := health.NewService()
	healthService.RegisterReadinessChecker("database", health.CheckFunc(db.Ping))

	auditor := audit.NewAuditor(db.Audit(), logger)
	authService := auth.NewService(db, cfg.Auth, auditor)
	guard := auth.NewGuard(authService, auth.DefaultPolicy(), logger)
	grpcServer := transportGRPC.NewServer(cfg.Server, healthService, guard, logger)

	// Le client ne se connecte pas encore ici : une erreur signale une
	// configuration invalide, et l'indisponibilité du démon se lit dans /readyz.
	engine, err := docker.New(cfg.Docker)
	if err != nil {
		return err
	}
	defer func() { _ = engine.Close() }()
	healthService.RegisterReadinessChecker("docker", health.CheckFunc(engine.Ping))

	// Les stacks Compose visent le même démon que les conteneurs (ADR-0003).
	stacks, err := compose.New(cfg.Docker)
	if err != nil {
		return err
	}
	healthService.RegisterReadinessChecker("compose", health.CheckFunc(stacks.Ping))

	// Les domaines n'existent qu'avec le reverse proxy activé.
	domainService, err := newDomainService(cfg, db, engine, stacks, auditor, logger)
	if err != nil {
		return err
	}
	// Réseau interne de chaque base installée depuis le Marketplace, et
	// applications reliées à ces bases par l'administrateur (ADR-0018).
	serviceNetworks := servicenet.New(engine, stacks, db.Deployments(), db.ServiceLinks(), auditor, logger)
	// Après chaque déploiement réussi, ses conteneurs ayant pu être recréés,
	// les services qui ont un domaine sont rebranchés sur le réseau partagé
	// avec Caddy (ADR-0008), et ceux reliés à une base sur son réseau.
	deployOpts := []deploy.Option{
		deploy.WithNetworks(serviceNetworks),
		deploy.WithAfterDeploy(func(ctx context.Context, projectID string) {
			if domainService != nil {
				if err := domainService.Reattach(ctx, projectID); err != nil {
					logger.Warn().Err(err).Str("project_id", projectID).Msg("domaines non rebranchés après le déploiement")
				}
			}
			if err := serviceNetworks.Relink(ctx, projectID); err != nil {
				logger.Warn().Err(err).Str("project_id", projectID).Msg("liaisons aux bases non rebranchées après le déploiement")
			}
		}),
	}
	// Les valeurs des installations du Marketplace sont chiffrées en base
	// (ADR-0019) ; sans clé, un template qui en demande ne s'installe pas.
	box, err := secretBox(cfg)
	if err != nil {
		return err
	}
	if box != nil {
		deployOpts = append(deployOpts, deploy.WithBox(box))
	}
	deployments := deploy.New(db.Deployments(), stacks, auditor, logger, deployOpts...)

	// Historique court des mesures, gardé en mémoire (ADR-0010) : le serveur
	// relève lui-même l'hôte et les conteneurs, sans rien écrire sur le disque.
	recorder := metrics.NewRecorder(
		metrics.NewHostCollector(metrics.GopsutilProbe{}, engine, cfg.Metrics.StoragePath),
		engine, engine, metrics.RecorderConfig{}, logger)

	// Les mêmes services sont servis par deux portes : gRPC (CLI, mobile) et
	// Connect sur le serveur HTTP (dashboard), avec le même garde (ADR-0006).
	httpServer := transportHTTP.NewServer(cfg.Server, cfg.Health, healthService, logger)
	connectAPI := connectapi.New(guard, logger)
	authAPI := transportGRPC.NewAuthServiceServer(authService, db.Users(), logger)
	containerAPI := transportGRPC.NewContainerServiceServer(engine, auditor, logger)
	deploymentAPI := transportGRPC.NewDeploymentServiceServer(deployments, logger)
	domainAPI := transportGRPC.NewDomainServiceServer(domainService, logger)
	metricsAPI := transportGRPC.NewMetricsServiceServer(recorder, engine, logger)
	// Envoi d'e-mails par un relais SMTP, facultatif (ADR-0014), réglable
	// depuis le dashboard sans redémarrage (ADR-0015).
	relay, err := openRelay(ctx, cfg, db)
	if err != nil {
		return err
	}
	logRelay(logger, relay)
	mailAPI := transportGRPC.NewMailServiceServer(relay, db.Users(), auditor, logger)
	// Les e-mails des comptes (mot de passe oublié, invitations) partent en
	// tâche de fond, avec trois essais espacés. La file et les écrans qui en
	// dépendent suivent l'état du relais.
	outbox := mail.NewOutbox(relay, nil, logger)
	authAPI.EnablePasswordReset(outbox, cfg.Proxy.DashboardHost)
	teamDeps := transportGRPC.TeamDeps{
		Auth: authService, Users: db.Users(), Links: db.ActionTokens(),
		DashboardHost: cfg.Proxy.DashboardHost, Auditor: auditor, Outbox: outbox,
	}
	teamAPI := transportGRPC.NewTeamServiceServer(teamDeps, logger)
	// Annonce des nouvelles versions et mise à jour depuis le dashboard
	// (ADR-0011). Sans FORGENET_INSTALL_DIR (installation hors install.sh),
	// les versions sont annoncées mais la mise à jour se fait à la main.
	current := version.Get().Version
	checker := update.NewChecker(update.Source{UserAgent: "forgenet/" + current}, current, cfg.Updates.CheckInterval, logger)
	installDir := os.Getenv("FORGENET_INSTALL_DIR")
	updateAPI := transportGRPC.NewUpdateServiceServer(transportGRPC.UpdateDeps{
		Checker: checker, CheckEnabled: cfg.Updates.Check, Current: current,
		InstallDir: installDir, DataDir: filepath.Dir(cfg.Database.Path), Auditor: auditor,
		Launch: func(ctx context.Context, o update.LaunchOptions) (string, error) {
			return update.Launch(ctx, update.CLI{}, o)
		},
	}, logger)
	// Le catalogue du Marketplace est embarqué dans le binaire et vérifié par
	// la CI (ADR-0018) : un template illisible ici est une erreur de
	// construction. Le serveur s'arrête plutôt que d'afficher un catalogue
	// vide sans explication. marketplace.dir le remplace par un dossier, pour
	// les tests et pour essayer un template avant sa PR (ADR-0019).
	catalogFS := fs.FS(templates.FS)
	if dir := cfg.Marketplace.Dir; dir != "" {
		catalogFS = os.DirFS(dir)
		logger.Warn().Str("dir", dir).Msg("catalogue du Marketplace lu dans un dossier, à la place du catalogue embarqué")
	}
	catalog, err := marketplace.NewCatalog(catalogFS)
	if err != nil {
		return fmt.Errorf("catalogue du Marketplace : %w", err)
	}
	marketplaceAPI := transportGRPC.NewMarketplaceServiceServer(catalog, deployments, logger)
	// Télémétrie opt-in (ADR-0017) : le service tourne toujours, mais
	// n'envoie rien tant qu'un administrateur ne l'a pas activée.
	telemetryClient, err := telemetry.NewClient(cfg.Telemetry.Endpoint, nil)
	if err != nil {
		return err
	}
	telemetryService := telemetry.NewService(db.Telemetry(), telemetryClient, auditor, logger)
	telemetryAPI := transportGRPC.NewTelemetryServiceServer(telemetryService, logger)
	serviceLinkAPI := transportGRPC.NewServiceLinkServiceServer(serviceNetworks, logger)
	for _, registrar := range []grpc.ServiceRegistrar{grpcServer.GRPCServer(), connectAPI.Registrar()} {
		forgenetv1.RegisterAuthServiceServer(registrar, authAPI)
		forgenetv1.RegisterContainerServiceServer(registrar, containerAPI)
		forgenetv1.RegisterDeploymentServiceServer(registrar, deploymentAPI)
		forgenetv1.RegisterDomainServiceServer(registrar, domainAPI)
		forgenetv1.RegisterMetricsServiceServer(registrar, metricsAPI)
		forgenetv1.RegisterMailServiceServer(registrar, mailAPI)
		forgenetv1.RegisterTeamServiceServer(registrar, teamAPI)
		forgenetv1.RegisterUpdateServiceServer(registrar, updateAPI)
		forgenetv1.RegisterMarketplaceServiceServer(registrar, marketplaceAPI)
		forgenetv1.RegisterServiceLinkServiceServer(registrar, serviceLinkAPI)
		forgenetv1.RegisterTelemetryServiceServer(registrar, telemetryAPI)
	}
	connectAPI.Mount(httpServer.Mux())

	// Les métriques en direct partent par WebSocket : un navigateur ne lit
	// pas un flux gRPC. Chaque flux a ses collecteurs (relevé précédent).
	metricsStreams := ws.NewMetricsHandler(ws.Config{
		Auth: authService,
		NewHost: func() ws.HostCollector {
			return metrics.NewHostCollector(metrics.GopsutilProbe{}, engine, cfg.Metrics.StoragePath)
		},
		NewContainer: func(id string) ws.ContainerCollector { return metrics.NewContainerCollector(engine, id) },
		Sweeps:       recorder,
		Logger:       logger,
	})
	metricsStreams.RegisterRoutes(httpServer.Mux())
	httpServer.OnShutdown(metricsStreams.Close)

	// Le dashboard compilé est servi à la même origine que l'API (ADR-0006,
	// ADR-0009) ; sans web.root, comme en développement, l'API seule.
	if cfg.Web.Root != "" {
		dashboard, err := transportHTTP.NewDashboardHandler(cfg.Web.Root)
		if err != nil {
			return err
		}
		defer func() { _ = dashboard.Close() }()
		dashboard.RegisterRoutes(httpServer.Mux())
	}

	// L'exécuteur des déploiements s'arrête avec les serveurs : celui en cours
	// a le délai de grâce pour finir (ADR-0004).
	servers := []server{
		{name: "HTTP", transport: httpServer},
		{name: "gRPC", transport: grpcServer},
		{name: "déploiements", transport: deployments},
		{name: "relevé des mesures", transport: recorder},
		{name: "envoi d'e-mails", transport: outbox},
		{name: "télémétrie", transport: telemetryService},
	}
	if cfg.Updates.Check {
		servers = append(servers, server{name: "vérification des mises à jour", transport: checker})
	}
	if domainService != nil {
		// Réconcilie Caddy, le réseau et les conteneurs au démarrage, et
		// recommence tant que Caddy ou Docker ne répondent pas.
		servers = append(servers, server{name: "domaines", transport: domainService})
		// Prévient avant qu'un certificat expire faute de renouvellement (#233).
		if w := newCertWatcher(cfg, db, engine, logger); w != nil {
			servers = append(servers, server{name: "certificats", transport: w})
		}
	}
	// Rebranche les bases sur leur réseau interne au démarrage, et retire le
	// réseau d'une stack disparue (ADR-0018).
	servers = append(servers, server{name: "réseaux des services", transport: serviceNetworks})
	// Libère au démarrage une application restée figée par une sauvegarde
	// interrompue, et à l'arrêt celles figées en ce moment (ADR-0020).
	servers = append(servers, server{name: "pauses des sauvegardes", transport: backup.NewFreezer(engine, db.Backups(), logger)})

	if err := serve(ctx, servers, healthService, cfg.Server, logger); err != nil {
		logger.Error().Err(err).Msg("arrêt du serveur suite à une défaillance")
		return errAlreadyReported
	}

	logger.Info().Msg("serveurs arrêtés proprement")
	return nil
}

// newCertWatcher prépare la vérification quotidienne des certificats, ou
// renvoie nil quand Caddy les signe lui-même pour les essais : ils ne vivent
// que quelques heures et se renouvellent sans Let's Encrypt.
func newCertWatcher(cfg *config.Config, db store.Store, engine *docker.Engine, logger zerolog.Logger) *certwatch.Watcher {
	if cfg.Proxy.LocalCerts {
		return nil
	}
	host := "127.0.0.1"
	if cfg.Proxy.CaddyContainer != "" {
		host = cfg.Proxy.CaddyContainer
	}
	port := cfg.Proxy.HTTPSPort
	if port == 0 {
		port = 443
	}
	hosts := func(ctx context.Context) ([]string, error) {
		list, err := db.Domains().ListDomains(ctx, "")
		if err != nil {
			return nil, err
		}
		names := make([]string, 0, len(list)+1)
		if cfg.Proxy.DashboardHost != "" {
			names = append(names, cfg.Proxy.DashboardHost)
		}
		for _, d := range list {
			names = append(names, d.Host)
		}
		return names, nil
	}
	var failures certwatch.Failures
	if cfg.Proxy.CaddyContainer != "" {
		failures = certwatch.CaddyLogs{Reader: engine, Container: cfg.Proxy.CaddyContainer}
	}
	probe := certwatch.TLSProbe{Address: net.JoinHostPort(host, strconv.Itoa(port))}
	return certwatch.New(hosts, probe, failures, certwatch.LogNotifier{Logger: logger}, logger)
}

// newDomainService prépare le service des domaines, ou renvoie nil quand le
// reverse proxy est désactivé. Une adresse d'administration exposée ou un
// courriel invalide empêchent le démarrage (ADR-0007).
func newDomainService(cfg *config.Config, db store.Store, engine *docker.Engine, stacks *compose.Engine, auditor audit.Auditor, logger zerolog.Logger) (*domains.Service, error) {
	if !cfg.Proxy.Enabled {
		return nil, nil
	}
	copyPath := cfg.Proxy.CaddyfilePath
	if copyPath == "" {
		copyPath = filepath.Join(filepath.Dir(cfg.Database.Path), "Caddyfile")
	}
	settings := proxy.Settings{
		AdminAddress: cfg.Proxy.AdminAddress,
		Email:        cfg.Proxy.Email,
		LocalCerts:   cfg.Proxy.LocalCerts,
		HTTPPort:     cfg.Proxy.HTTPPort,
		HTTPSPort:    cfg.Proxy.HTTPSPort,
	}
	if cfg.Proxy.DashboardHost != "" {
		upstream, err := proxy.ParseUpstream(cfg.Proxy.DashboardUpstream)
		if err != nil {
			return nil, fmt.Errorf("configuration du reverse proxy : proxy.dashboard_upstream : %w", err)
		}
		settings.Dashboard = &proxy.Route{Host: cfg.Proxy.DashboardHost, Upstream: upstream}
	}
	manager, err := proxy.NewManager(settings, copyPath, logger)
	if err != nil {
		return nil, fmt.Errorf("configuration du reverse proxy : %w", err)
	}
	return domains.New(db.Domains(), manager, engine, stacks, auditor, domains.Config{
		Network:        cfg.Proxy.Network,
		CaddyContainer: cfg.Proxy.CaddyContainer,
		DashboardHost:  cfg.Proxy.DashboardHost,
	}, logger), nil
}
