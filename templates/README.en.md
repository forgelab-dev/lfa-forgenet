# Marketplace Templates

**English** · [Français](README.md)

Each directory in `templates/` is an application that ForgeNet can install with one click from its dashboard. This document describes the template format; the reasons behind each rule are explained in [ADR-0018](../docs/decisions/0018-format-des-templates-marketplace.md).

The easiest way to get started is to copy [`_exemple/`](_exemple/), which passes validation, and then adapt it.

## The directory

```
templates/postgres/
├── manifest.yaml        what the dashboard displays and requests
├── docker-compose.yml   the deployed stack
├── icon.svg             the catalog card icon
└── README.md            the service, its variables, and how to connect to it
```

- The **directory name** identifies the template: lowercase letters, digits and `-`, up to 31 characters (`postgres`, `uptime-kuma`).
- Exactly these four files, and no others: the Compose file cannot read neighboring files.
- A directory whose name starts with `_` is validated but does not appear in the catalog.

## `manifest.yaml`

```yaml
schema: 1
name: PostgreSQL
description: Base de données relationnelle, la plus répandue des bases libres.
category: database
version: "17.2"
service: postgres
license: PostgreSQL
homepage: https://www.postgresql.org

variables:
  - name: POSTGRES_USER
    label: Utilisateur créé à l'installation
    default: app
    pattern: "^[a-z_][a-z0-9_]{0,62}$"
  - name: POSTGRES_DB
    label: Base créée à l'installation
    default: app
    pattern: "^[a-z_][a-z0-9_]{0,62}$"
  - name: POSTGRES_PASSWORD
    label: Mot de passe de l'utilisateur
    secret: true
    generate: 32

ports:
  - service: postgres
    port: 5432
    protocol: tcp
    description: Connexions des autres applications

volumes:
  - name: data
    description: Fichiers de la base
```

| Field | Required | Rule |
|---|---|---|
| `schema` | yes | `1` |
| `name` | yes | The displayed name, up to 40 characters. |
| `description` | yes | One sentence, up to 160 characters. |
| `category` | yes | `database`, `cache`, `storage`, `cms`, `devtools`, `monitoring`, `communication` or `other`. |
| `version` | yes | The application version, in quotation marks. It must appear in the main service image tag: `17.2` in `postgres:17.2-alpine`. |
| `service` | yes | The main service in the Compose file. |
| `license` | yes | The [SPDX](https://spdx.org/licenses/) identifier for the software license: `MIT`, `AGPL-3.0-only`… |
| `homepage` | yes | The software website, using `https://`. |
| `variables` | no | The values requested during installation. |
| `ports` | no | The ports on which services listen. |
| `volumes` | no | Named volumes, each with a description. |

Unknown fields are rejected: a typo will not go unnoticed.

### Variables

| Field | Rule |
|---|---|
| `name` | Uppercase letters, digits and `_`. Not allowed: `FORGENET_…`, `COMPOSE_…`, `DOCKER_…`, `PATH`, `HOME`. |
| `label` | The label displayed for the installation form field. |
| `help` | Optional: a help sentence. |
| `default` | Optional: the suggested value. Never use it for a secret. |
| `pattern` | Optional: a regular expression that the value must match. |
| `optional` | Optional: `true` accepts an empty value. |
| `secret` | Optional: `true` masks the value, encrypts it on the server and never displays it again. |
| `generate` | For a secret: the length (16 to 128) of a randomly generated value if the administrator does not enter one. Letters and digits only, so it can be used in a URL without escaping. |

The Compose file uses the variable in the form `${NAME}`, and only that form. The default value belongs in the manifest, not in a `${NAME:-default}` expression. A literal `$` is written as `$$` (`$${NAME}` is read by the container shell, not by Compose).

### Ports

| Field | Rule |
|---|---|
| `service`, `port` | The service and the port on which it listens **inside its container**. |
| `protocol` | `http`: the administrator can link it to a domain served over HTTPS. `tcp`: internal, for other applications on the server. |
| `description` | What the port is used for. |

A template that declares a `tcp` port must also declare at least one `secret: true` variable: a service reachable by other applications must always require authentication.

## `docker-compose.yml`

The following rules are checked in addition to whether the file is accepted by Docker Compose:

- **Pinned images** for every service: `postgres:17.2-alpine`, or a `@sha256:…` digest. Never use `latest` or an image without a tag. No `build:`.
- **No hardcoded secrets:** an environment variable whose name contains `PASS`, `SECRET`, `TOKEN`, `KEY` or `PRIVATE` must have the value `${NAME}`, where `NAME` is a `secret: true` variable in the manifest.
- **Consistent variables:** every `${NAME}` must be declared in the manifest, and every manifest variable must be used in the file. An environment variable entry must always have a value.
- **Named volumes**, declared in the manifest. No host mounts (`/path:/…`, `./path:/…`), anonymous volumes, or external volumes or networks.
- **No published ports (`ports:`):** they would be exposed to the Internet, bypassing the firewall. Declare the port in the manifest instead.
- **No settings that break container isolation:** no `privileged`, `cap_add`, `devices`, `network_mode: host`, `pid: host`, `ipc: host`, or `security_opt` that disables a security feature.
- **No `container_name`:** two installations of the same template would compete for the same name.
- **A health check (`healthcheck`)** on the main service: installation waits until it is healthy.

`restart` is optional: ForgeNet sets it to `unless-stopped` for services that do not define it.

## `icon.svg`

A square SVG (`viewBox="0 0 64 64"`), no larger than 16 KiB, with no `<script>`, no `on…` attributes and no links to external resources.

## `README.md`

Keep it short: what the service does, a table of its variables, how to connect to it from another application, and what its volumes store.

## Validate your template

CI validates every directory on each pull request. To run the checks beforehand, with Go and Docker installed, from the repository root:

```bash
go test ./templates/
```

Each error identifies the template, the file and the rule, for example:

```
templates/postgres/docker-compose.yml : services.postgres : image "postgres:latest" : l'étiquette "latest" change sous le même nom ; épinglez une version
```

Validation does not replace a real test, which is performed in two steps.

1. **The stack on its own, using Docker Compose (required).** Provide the variables the same way ForgeNet does, in the command environment ([ADR-0019](../docs/decisions/0019-valeurs-des-installations-du-marketplace.md)):

   ```bash
   cd templates/postgres
   POSTGRES_USER=app POSTGRES_DB=app POSTGRES_PASSWORD=essai-local \
     docker compose -p essai-postgres up -d --wait
   docker compose -p essai-postgres ps        # the service is healthy
   docker compose -p essai-postgres restart   # data is preserved
   docker compose -p essai-postgres down -v   # removes the stack and its volumes
   ```

2. **Installation from the dashboard** (recommended, if you can run ForgeNet on your machine). Start `forgenet-server` with `FORGENET_MARKETPLACE_DIR="$PWD/templates"` (an absolute path): it reads your directory instead of the built-in catalog. Open the dashboard's Marketplace page, where your template should appear, and install it as an administrator would: fill in the variables form, note that generated secrets are displayed only once, then monitor deployment until the application is healthy. Directories starting with `_` remain excluded, and the server refuses to start if a manifest or icon is invalid.

Attach a screenshot of each test you performed to the pull request.

## Marketplace review checklist

Automated checks and human review serve different purposes. The following checklist complements CI validation with practical checks of the service and its documentation.

### Automated checks (CI)

- [ ] `go test ./templates/` passes.

This command checks the manifest, Compose configuration, icon and file structure. It also applies the rules described above in the `manifest.yaml` and `docker-compose.yml` sections. There is no need to manually recheck those same items.

### Image and version

- [ ] The image comes from the official project or a recognized maintainer.
- [ ] The image is maintained and the selected version is available.
- [ ] Linux AMD64 and ARM64 architectures are supported, or any limitations are clearly documented.
- [ ] The manifest version matches the version actually deployed.

### Configuration and security

- [ ] The health check verifies that the service is actually operational, not merely that the container is running.
- [ ] Credentials and secrets are handled correctly; authentication is enabled when the service is accessible to other applications.
- [ ] The ports declared in the manifest and network access are necessary and documented.
- [ ] The service shuts down gracefully and can restart without errors.
- [ ] Memory usage remains reasonable under the expected operating conditions.

### Data and persistence

- [ ] Volumes preserve all data required by the service.
- [ ] Important data is still present after the container is restarted.
- [ ] Any data stored outside volumes is identified and documented.
- [ ] Backup and recovery requirements are explained where relevant.

### Documentation and compliance

- [ ] The README clearly explains initial configuration and how to connect from another application.
- [ ] Documented ports, variables, credentials and paths match the actual configuration.
- [ ] The software license and the image distribution terms have been checked and are compatible with the intended use.
- [ ] Known limitations and any required manual operations are documented.

### Verification evidence

- [ ] Service startup and health status have been checked.
- [ ] The service has been restarted and data persistence has been verified.
- [ ] Dashboard installation tests are described, when possible.
- [ ] Screenshots or other relevant evidence are attached to the pull request.

**For each item that could not be verified or does not apply, state this explicitly and explain why in the pull request description.**

## Contributing to the Marketplace

To submit a new template or update an existing one, create a branch on your fork, push your changes, then open the comparison with `forgelab-dev:main`. Add `?quick_pull=1&template=marketplace.md` to the URL to load the Marketplace pull request template.
