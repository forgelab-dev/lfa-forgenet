<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/media/logo/forgenet-symbole-fond-sombre.svg">
  <img src="docs/media/logo/forgenet-symbole-fond-clair.svg" width="88" height="88" alt="">
</picture>

# ForgeNet

**The sovereign, self-hosted cloud that never leaves your servers.**

Deploy, publish over HTTPS, monitor and update your services from a dashboard, on your own server: nothing goes to a third-party cloud without your consent.

[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![React](https://img.shields.io/badge/React-Vite-61DAFB?logo=react&logoColor=white)](https://react.dev)
[![Flutter](https://img.shields.io/badge/Flutter-Mobile-02569B?logo=flutter&logoColor=white)](https://flutter.dev)
[![Status](https://img.shields.io/static/v1?label=status&message=alpha%20v0.19.1&color=orange)](#-project-status) <!-- x-release-please-version -->

**English** · [Français](README.md)

[Status](#-project-status) · [Install](#-installation) · [Comparison](#-why-not-coolify-or-dokploy) · [Where it's heading](#-where-forgenet-is-heading) · [Architecture](#-architecture) · [Contributing](#%E2%80%8D-contributing) · [Support](#%EF%B8%8F-support-the-project)

</div>

---

## 🚧 Project status

> **Alpha — v0.19.1.** <!-- x-release-please-version --> ForgeNet installs, is usable and updates itself from its dashboard, but the API, the configuration and the data may still change between releases without a guaranteed migration. Try it on a test server, not in production yet.
>
> ⭐ Star the repo to follow along, or follow the [1.0 roadmap](https://github.com/forgelab-dev/lfa-forgenet/milestones) and its [release criteria](https://github.com/forgelab-dev/lfa-forgenet/issues/215). Changes between releases are listed in the [CHANGELOG](CHANGELOG.md).

<p align="center">
  <img src="docs/media/demo.gif" width="860" alt="Demo on a test VPS: sign-in, a Docker Compose stack deployed and followed live, then the Monitoring screen with server and container metrics">
</p>

**What ForgeNet does today**:

- **One-command install** on Debian or Ubuntu, x86_64 or ARM64: the server and Caddy in hardened containers, signed image (see [Installation](#-installation)).
- **Docker Compose deployments** from the dashboard: queued, followed live with their log, resumed when the server restarts; the real state of each stack, removal with or without its volumes.
- **Marketplace**: an application catalogue in the dashboard. A template's form checks the values before installing, passwords left empty are generated and shown only once, and the installed application appears in Deployments. Seven applications are available: Adminer, Gitea, MySQL, PostgreSQL, Redis (Valkey), RustFS and Uptime Kuma. The [template guide](templates/README.en.md) explains how to add one.
- **Domains and HTTPS**: one domain per service, Let's Encrypt certificate and HTTPS redirect by Caddy, reloaded on every change. Every day, and more often for a short-lived certificate, the server checks each certificate's expiry date and logs any certificate that hasn't been renewed, when only a sixth and then a thirtieth of its lifetime is left (15 days and then 3 days for a 90-day certificate), with the reason for the failure.
- **Monitoring**: CPU, memory, disk and network for the server and each container, live, with the last hour; clean reconnection on a slow or dropped connection.
- **Containers**: listed in the dashboard; inspect, start, stop, restart and follow logs through the API, until the dashboard gets its buttons.
- **Updates**: a new version is announced in the dashboard and installs in one click, with a backup of the database and configuration, a health check and an automatic rollback to the previous version on failure; `install.sh --restore` puts a backup back.
- **Team**: invite a member from the dashboard, with their role; they choose their own password through a link valid for 7 days, sent by email or passed on by the admin. An account can be suspended (its sessions and tokens are closed at once), reactivated or deleted; its sessions can also be closed without suspending it, when a device is lost. A mistyped address can be corrected: everyone changes their own from “My account”, an admin changes another account's.
- **Accounts and security**: admin and member roles, permissions checked on every call, rate-limited sign-in, audit log.
- **API**: gRPC contract ([`api/proto`](api/proto)), also served over Connect and gRPC-Web, with generated TypeScript and Dart clients.

**Not there yet**: deployment rollback, deploy from Git, local AI assistant, application backups, migration from other PaaS, remote API client (`forgenet-cli`), per-project permissions, and the mobile app, of which only the generated API client exists. The item-by-item status is in the [feature matrix](docs/ForgeNet_Matrice_Fonctionnelle_Complete_Dev.md) (in French); architecture decisions are in [`docs/decisions/`](docs/decisions/) (in French).

---

## The problem

Your production data — logs, metrics, secrets, databases — ends up on AWS, GCP or Azure. Your invoices are in dollars, your support desk is 5,000 km and six time zones away, and every "smart" diagnostic tool ships your logs off to a third-party API.

**ForgeNet starts from the opposite assumption: nothing leaves your servers.** Not the data, not the logs, not even the AI assistant's prompts. Installs on a VPS, bare metal, or a machine under your desk.

## 🧭 Where ForgeNet is heading

> This section describes **the target**, not what exists today: what ForgeNet already does is listed under [Project status](#-project-status). Version 1.0 moves forward by [milestones](https://github.com/forgelab-dev/lfa-forgenet/milestones), and its [release criteria](https://github.com/forgelab-dev/lfa-forgenet/issues/215) are public.

### For 1.0

- **Backup and restore** — applications and their databases backed up on the server or to S3 storage (RustFS or external), on a schedule, with restores tested automatically. No cloud storage imposed.
- **Alerts** — get notified by email, Discord, Slack, Telegram or webhook when a service goes down or the disk fills up.
- **Rollback** — return to an application's previous version in one click, and automatically when a deployment fails its health check.
- **Deploy from GitHub** — build the image from a Dockerfile and deploy every push to the chosen branch, even on a server without a domain.
- **Proven security** — every API method classified and tested, secrets key rotation, updates proven by a failure test, a written threat model.

### Later

| | |
|---|---|
| 🧠 **100% local sysadmin AI** | An [Ollama](https://ollama.com)-powered assistant that will analyse your logs, audit your security posture and suggest right-sizing — **with zero external API calls**. It will be optional and off by default, so it never weighs on small servers. |
| 📶 **Built for low bandwidth** | Degraded mode with a local command queue, automatic replay when connectivity returns, differential sync and compressed streams. Designed for real-world networks, not for a well-connected European datacentre. |
| 📱 **Native mobile app (Flutter)** | Live monitoring, terminal, push alerts and emergency restarts, behind biometric confirmation. The "3 a.m. incident" case, taken seriously. |
| 🔄 **Migrate from your current tools** | Import of your Coolify, CapRover, Dokploy and Portainer projects. |
| 🚦 **Advanced deployments** | Blue-Green and Canary, GitLab and Gitea, buildpack detection without a Dockerfile. |
| 🌍 **Local sovereignty and billing** | Data residency in the ECOWAS/OHADA region, billing in XOF (mobile money, card) for the hosted offer, and French-language support. |

> The exhaustive list — 150+ features across 5 modules — lives in the **[feature matrix](docs/ForgeNet_Matrice_Fonctionnelle_Complete_Dev.md)** (in French).

## 🚀 Installation

On a Debian or Ubuntu server, as root:

<!-- x-release-please-start-version -->
```bash
curl -fsSLO https://raw.githubusercontent.com/forgelab-dev/lfa-forgenet/v0.19.1/deploy/install.sh
less install.sh   # read a script before running it as root
sudo bash install.sh --domain forgenet.example.org --email you@example.org
```
<!-- x-release-please-end -->

The script comes from the release tag: it installs the image of that same release, `ghcr.io/forgelab-dev/forgenet-server`, signed with cosign. How to verify it is described in [`docs/RELEASING.md`](docs/RELEASING.md) (in French).

It installs Docker if missing (official repository, verified key), writes `/opt/forgenet`, starts the server and Caddy, then creates the first administrator. Run without a terminal (cloud-init, for instance), it no longer picks a password: the administrator chooses one through a first-login link, valid for 24 hours and a single use, sent to `--admin-email` when an SMTP relay is set, otherwise written to `/opt/forgenet/premier-acces`, readable by root only (`sudo cat /opt/forgenet/premier-acces`). The link is never printed, since the output ends up in the cloud-init log; `sudo forgenet user login-link --username NAME` makes a new one. An older installation keeps its `admin-password` file if it still exists. A lost password is replaced on the server with `forgenet user set-password --username NAME`. The script is safe to run again, for instance to add a domain or change version (`bash install.sh --help`). It also installs the `forgenet` admin command, described below.

**Without a domain**, the dashboard only listens on the server: open it through an SSH tunnel, `ssh -N -L 8080:127.0.0.1:8080 user@server`, then `http://localhost:8080`. The reasoning is in [ADR-0009](docs/decisions/0009-service-du-dashboard-en-production.md) (in French).

**Email** — optional: without a relay, ForgeNet works fully. To let it send messages, give it your mail provider's SMTP relay: `sudo bash install.sh --smtp-host smtp.example.org --smtp-user forgenet@example.org`. The relay password is asked on the terminal (or read from `FORGENET_SMTP_PASSWORD` without a terminal), never passed as an argument. Port 587 with mandatory STARTTLS by default, `--smtp-port 465` for direct TLS, `--smtp-from` for another sender, `--smtp-host ""` to turn sending off. The relay can also be set from the dashboard's **Réglages** (Settings) page, without SSH or a restart: new settings apply only after a test email accepted by the relay, the password is kept encrypted and never shown again, and sending can be turned off there. The last action wins: running `install.sh --smtp-host` again replaces the settings made from the page ([ADR-0015](docs/decisions/0015-relais-smtp-regle-depuis-le-dashboard.md), in French). With a relay, the sign-in screen offers “Mot de passe oublié ?” (forgot password): a link valid for one hour goes to the account's address, with the same answer whether or not an account matches, and at most 5 requests per hour for an account. Invitations from the **Équipe** (Team) page go out by email too; without a relay, the dashboard shows the link once to the admin, who passes it on. Each email goes out in two versions: plain text, and an HTML version in ForgeNet's colours, with a button for the link, no remote image and no tracking pixel ([ADR-0016](docs/decisions/0016-e-mails-en-deux-versions.md)). Details in [ADR-0014](docs/decisions/0014-envoi-d-e-mails-et-liens-a-usage-unique.md) (in French).

**Updating** — a new version is announced to administrators at the top of the dashboard, and its "Mettre à jour" (Update) button installs it. From a terminal, `sudo forgenet update` does the same: it backs up the database and configuration to `/opt/forgenet/sauvegardes/`, switches to the release's signed image, checks the server's health, and rolls back to the previous version automatically if anything fails. A version older than the installed one is refused. The design is in [ADR-0011](docs/decisions/0011-mise-a-jour-depuis-le-dashboard.md) (in French). From a 0.1.x release, which cannot update itself yet, the script takes the same backup and then reinstalls, without automatic rollback: if anything goes wrong, restore the backup.

**Restoring a backup** — `sudo forgenet backups` lists the backups with their date and version, and `sudo forgenet restore 20261114-150834-0.1.1` puts back the database, `.env` and the install files, and therefore the version of that time, then restarts the server. Deployed sites keep running.

**Changing the secrets key** — the secrets ForgeNet keeps in its database (the SMTP relay password set from the dashboard, the values of Marketplace installs) are encrypted with `FORGENET_SECRET_KEY`, in `/opt/forgenet/.env`. Change it if someone may have read it: a copy of `.env` or of a backup that left the server, root access given then taken back. A new key does not take back what was already read: if the database may have been copied along with the key, change the secrets themselves too (the relay password at its provider, the values of installs). `sudo forgenet secrets rotate` backs up the database and `.env`, writes a new key, re-encrypts every secret at once, then removes the old key; the server stops for a few seconds, deployed sites do not. If interrupted, the rotation leaves no secret unreadable: the server reads with both keys until it is done, and the same command resumes it. A backup taken **before** a rotation is restored with its own `.env`, which holds the key of that time: `sudo forgenet restore` puts both back together. **Lost key** (`.env` deleted, no backup): the encrypted secrets can no longer be opened, by anyone, us included. ForgeNet draws a new key at the next update or `install.sh` run; then enter the relay password again in **Settings**. Marketplace apps keep running, but redeploying one means installing it again with its values ([#209](https://github.com/forgelab-dev/lfa-forgenet/issues/209)).

**Server reboot** — ForgeNet and Caddy come back on their own. Since 0.4.1, so do applications: every service that does not set `restart:` is deployed with `restart: unless-stopped` ([#70](https://github.com/forgelab-dev/lfa-forgenet/issues/70)). A value written in the file is kept (`no` included), a one-off task that another service waits for with `service_completed_successfully` is never restarted, and a service stopped from the dashboard stays stopped. The stored and displayed file remains yours. An application deployed before 0.4.1 gets the policy on its next deployment: after updating, redeploy it once from the form with the same file. The design is in [ADR-0012](docs/decisions/0012-relance-des-applications-apres-un-redemarrage.md) (in French).

**Administration from a terminal** — since 0.5.0, `install.sh` installs the `forgenet` command in `/usr/local/bin` ([#71](https://github.com/forgelab-dev/lfa-forgenet/issues/71)): no more `docker exec` or `docker compose -f /opt/forgenet/…`.

| Command | Effect |
| --- | --- |
| `forgenet version` | server version (revision, build date) and command version |
| `forgenet status` | state of the server and Caddy, health, last update, applications; exit code 1 if the server is not healthy |
| `forgenet logs [-f] [-n N] [caddy\|maj]` | logs of the server, Caddy or the last update |
| `forgenet update check` | latest published version, compared with the installed one |
| `sudo forgenet update [--version X.Y.Z]` | update, with backup and automatic rollback |
| `sudo forgenet backups` · `sudo forgenet restore BACKUP` | list backups, go back to one of them |
| `sudo forgenet secrets rotate` | change the key that encrypts secrets in the database, without losing them |
| `forgenet user create --username NAME --email ADDRESS` | create an account (password prompted) |
| `forgenet user set-password --username NAME` | replace a lost password; closes the account's sessions |
| `forgenet user set-email --username NAME --email ADDRESS` | correct an account's address; its pending links are cancelled, and a notice goes to the old address when an SMTP relay is set |
| `forgenet user login-link --username NAME [--send]` | make a new first-login link (24 hours, single use): printed, or sent to the account's address with `--send` |
| `forgenet user suspend\|resume --username NAME` | suspend an account (sessions, tokens and links closed) or reactivate it |
| `forgenet user delete --username NAME` | delete an account, after typing its name again; the audit log keeps its entries |

`forgenet help` gives the details (messages are in French). Commands marked `sudo` need root; the others also work for a member of the `docker` group. An update made from the dashboard leaves the command as it is: `forgenet version` says so, and `sudo forgenet update` brings it up to date. On an installation older than 0.5.0, run the new version's `install.sh` once (`sudo bash install.sh`), which adds it. Not to be confused with `forgenet-cli`, the remote API client planned for scripts and CI. The reasoning is in [ADR-0013](docs/decisions/0013-commande-forgenet-sur-le-serveur.md) (in French).

**Uninstalling** — `sudo docker compose --project-directory /opt/forgenet down` stops the server and Caddy; deployed applications, each in its own `forgenet-<project>` stack, are deleted from the dashboard first. Then remove the command and the folder: `sudo rm /usr/local/bin/forgenet` and `sudo rm -r /opt/forgenet` (its backups go with it: copy them first if needed). The database and certificates stay in the `forgenet_forgenet-data`, `forgenet_caddy-data`, `forgenet_caddy-config` and `forgenet_caddy-admin` Docker volumes until you delete them with `docker volume rm`.

**Requirements** — Debian or Ubuntu, x86_64 or ARM64, 2 GB RAM, ports 80 and 443 free.

<details>
<summary>Manual install with Docker Compose</summary>

```bash
git clone https://github.com/forgelab-dev/lfa-forgenet.git
cd lfa-forgenet/deploy
cp .env.example .env && chmod 600 .env   # then fill it in
docker compose up -d
sudo install -m 0755 forgenet /usr/local/bin/forgenet   # admin command
forgenet user create --username admin --email you@example.org
```

</details>

## 🤔 Why not Coolify or Dokploy?

They are excellent tools, mature and free, and today they do more than ForgeNet: deploy from Git, rollbacks, scheduled backups, hundreds of one-click applications. If you need all of that now, choose them.

ForgeNet is younger and aims at something else: administration in French, an AI that stays on your server, and a tool that copes with a poor connection. Here is where we stand:

| | ForgeNet v0.17.0 |
|---|:---:|
| Free self-hosted, no limits | ✅ |
| Automatic HTTPS | ✅ |
| French-language support | ✅ |
| 100% local sysadmin AI | planned |
| Native mobile app | planned |
| Low-bandwidth / degraded mode | planned |
| Import from other PaaS | planned |
| XOF / mobile money billing | planned |
| Blue-Green / Canary | planned |

Compared on 21 December 2026 with ForgeNet v0.17.0, based on the READMEs of [Coolify](https://github.com/coollabsio/coolify) and [Dokploy](https://github.com/Dokploy/dokploy).

## 🏗 Architecture

| Component | Stack | Role |
|---|---|---|
| **Core Engine** | Go, gRPC, Connect | Docker orchestration, metrics (`gopsutil`), Caddy control, AI calls |
| **Web Dashboard** | React, Vite, Tailwind | Full administration: marketplace, logs, domains, databases |
| **Mobile App** | Flutter | Live supervision, push alerting, incident response |
| **AI Engine** | Ollama (Llama 3, Mistral, CodeLlama) | Log analysis, security audit, assistance — locally |
| **Reverse Proxy** | Caddy | Routing, automatic TLS, load balancing |

<details>
<summary>Repository layout (monorepo)</summary>

```
├── api/          # gRPC + OpenAPI contracts — source of truth, codegen Go/TS/Dart
├── cmd/          # Binaries: forgenet-server, forgenet-agent, forgenet-cli
├── internal/     # Go domain logic (orchestrator, proxy, metrics, ai, auth…)
├── pkg/          # Public Go SDK
├── web/          # React + Vite dashboard
├── mobile/       # Flutter application
├── templates/    # 1-click marketplace catalogue
├── deploy/       # install.sh, docker-compose, Caddyfile
└── docs/         # Specification, feature matrix, ADRs
```

</details>

## 🧑‍💻 Contributing

Contributions are welcome — code, marketplace templates, translations, documentation, or simply telling us how it went.

```bash
git clone https://github.com/forgelab-dev/lfa-forgenet.git
cd lfa-forgenet
task setup     # Go, Node and Flutter dependencies
task dev       # full local stack
task test      # test suite
```

**Conventions** — [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, `chore:`), SemVer on the Core Engine, mandatory pull-request review before merging to `main`. Read [CONTRIBUTING.md](CONTRIBUTING.md) before your first PR.

Looking for a place to start? Issues labelled [`good first issue`](https://github.com/forgelab-dev/lfa-forgenet/labels/good%20first%20issue) are meant for exactly that: comment on the issue and wait to be assigned first, as explained in [CONTRIBUTING.md](CONTRIBUTING.md#manières-de-contribuer).

> Project documentation is currently written in French. Contributions in English are welcome, and translating the docs is itself a valuable first contribution.

## 📦 Editions

ForgeNet follows an **open-core** model: the heart of the product is free and will stay that way.

| Edition | What you get | Price |
|---|---|---|
| **Community** | Deployments, monitoring, reverse proxy, local AI, backups — no container or server limits | Free, Apache 2.0 |
| **Enterprise** | SSO/SAML, multi-tenant & white-label, HA, secret rotation, compliance export | On request |
| **Managed Cloud** | ForgeNet hosted and operated by LucidForge Africa, billed in XOF | From ~5,000 XOF/month (≈ $8) |

This table describes where ForgeNet is heading: what already exists is listed under [Project status](#-project-status).

No Community feature is ever removed or crippled to push you toward a paid edition.

## ❤️ Support the project

ForgeNet is built in West Africa on a modest budget. If it's useful to you:

- ⭐ **Star the repo** — free, and it's what makes us visible
- 💜 **[GitHub Sponsors](https://github.com/sponsors/forgelab-dev)** — monthly or one-time support, 0% platform fees
- 📱 **[Donate](https://don.lucidforgeafrica.com/forgenet)** — PayPal in US dollars for international supporters, or mobile money and card in XOF (FedaPay, KkiaPay)
- 🗣 **Spread the word** — a blog post, a tweet, a demo to your team

## 📄 License

[Apache 2.0](LICENSE) — © [LucidForge Africa](https://lucidforgeafrica.com)

<div align="center">
<sub>Built in West Africa 🌍 — because digital sovereignty shouldn't have to be imported.</sub>
</div>
