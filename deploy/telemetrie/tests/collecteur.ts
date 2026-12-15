// Démarre le vrai point de collecte (workerd et D1, par wrangler) sur un port
// libre, en HTTPS et avec une base neuve : les tests passent par les mêmes
// routes et le même moteur SQL qu'en ligne.
import { type ChildProcess, execFileSync, spawn } from 'node:child_process';
import { mkdtempSync, readdirSync, readFileSync, rmSync } from 'node:fs';
import { type RequestOptions, request } from 'node:https';
import { type AddressInfo, createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { fileURLToPath } from 'node:url';

const racine = fileURLToPath(new URL('..', import.meta.url));
const wrangler = join(racine, 'node_modules/wrangler/bin/wrangler.js');
const env = { ...process.env, CI: '1', WRANGLER_SEND_METRICS: 'false', NO_COLOR: '1' };

export interface Installation {
  id: string;
  version: string;
  arch: string;
  first_seen: string;
  last_seen: string;
}

export interface Envoi {
  method: string;
  path?: string;
  body?: string;
  headers?: Record<string, string>;
}

export interface Reponse {
  status: number;
  headers: Record<string, string | string[] | undefined>;
  body: string;
}

export class Collecteur {
  readonly url: string;
  /** Certificat de l'essai, à donner au client qui s'y connecte. */
  readonly certificat: string;
  readonly #dossier: string;
  readonly #processus: ChildProcess;
  readonly #base: DatabaseSync;

  private constructor(port: number, dossier: string, processus: ChildProcess, base: DatabaseSync) {
    this.url = `https://127.0.0.1:${port}/v1/ping`;
    this.certificat = join(dossier, 'certificat.crt');
    this.#dossier = dossier;
    this.#processus = processus;
    this.#base = base;
  }

  static async demarrer(): Promise<Collecteur> {
    const dossier = mkdtempSync(join(tmpdir(), 'forgenet-telemetrie-'));
    const etat = join(dossier, 'etat');
    const cle = join(dossier, 'certificat.priv');
    const certificat = join(dossier, 'certificat.crt');
    execFileSync(
      'openssl',
      // prettier-ignore
      ['req', '-x509', '-newkey', 'ec', '-pkeyopt', 'ec_paramgen_curve:prime256v1', '-nodes',
        '-keyout', cle, '-out', certificat, '-days', '2',
        '-subj', '/CN=127.0.0.1', '-addext', 'subjectAltName=IP:127.0.0.1'],
      { stdio: 'pipe' }
    );
    execFileSync(
      process.execPath,
      [wrangler, 'd1', 'migrations', 'apply', 'DB', '--local', '--persist-to', etat],
      { cwd: racine, env, stdio: 'pipe' }
    );

    const port = await portLibre();
    const processus = spawn(
      process.execPath,
      // prettier-ignore
      [wrangler, 'pages', 'dev', '--ip', '127.0.0.1', '--port', String(port),
        '--persist-to', etat, '--local-protocol', 'https',
        '--https-key-path', cle, '--https-cert-path', certificat],
      { cwd: racine, env, stdio: ['ignore', 'pipe', 'pipe'] }
    );
    let sortie = '';
    processus.stdout.on('data', (d: Buffer) => (sortie += d));
    processus.stderr.on('data', (d: Buffer) => (sortie += d));

    const collecteur = new Collecteur(port, dossier, processus, ouvrirBase(etat));
    for (let essai = 0; essai < 120; essai++) {
      if (processus.exitCode !== null) break;
      try {
        await collecteur.envoyer({ method: 'GET' });
        return collecteur;
      } catch {
        await new Promise((suite) => setTimeout(suite, 250));
      }
    }
    await collecteur.arreter();
    throw new Error(`le point de collecte ne démarre pas :\n${sortie}`);
  }

  envoyer({ method, path = '/v1/ping', body, headers }: Envoi): Promise<Reponse> {
    // Comme le client Go, annoncer la taille : Node ne le fait pas pour DELETE.
    const taille =
      body === undefined || headers?.['Transfer-Encoding']
        ? {}
        : { 'Content-Length': String(Buffer.byteLength(body)) };
    const options: RequestOptions = {
      method,
      headers: { 'Content-Type': 'application/json', ...taille, ...headers },
      ca: readFileSync(this.certificat),
      agent: false,
    };
    return new Promise((resolve, reject) => {
      const req = request(new URL(path, this.url), options, (res) => {
        let recu = '';
        res.setEncoding('utf8');
        res.on('data', (d: string) => (recu += d));
        res.on('end', () =>
          resolve({ status: res.statusCode ?? 0, headers: res.headers, body: recu })
        );
      });
      req.on('error', reject);
      req.end(body);
    });
  }

  installations(): Installation[] {
    return this.#base
      .prepare('SELECT * FROM installations ORDER BY id')
      .all() as unknown as Installation[];
  }

  /** Lance une requête telle quelle, comme chiffres.sql. */
  lire(sql: string): Record<string, unknown>[] {
    return this.#base.prepare(sql).all();
  }

  vider(): void {
    this.#base.exec('DELETE FROM installations');
  }

  ajouter(i: Installation): void {
    this.#base
      .prepare('INSERT INTO installations VALUES (?, ?, ?, ?, ?)')
      .run(i.id, i.version, i.arch, i.first_seen, i.last_seen);
  }

  async arreter(): Promise<void> {
    this.#base.close();
    if (this.#processus.exitCode === null) {
      const fin = new Promise((suite) => this.#processus.once('exit', suite));
      this.#processus.kill('SIGTERM');
      await fin;
    }
    rmSync(this.#dossier, { recursive: true, force: true });
  }
}

/** Le jour d'il y a n jours, en UTC, comme la collecte le note. */
export function ilYA(jours: number): string {
  return new Date(Date.now() - jours * 86_400_000).toISOString().slice(0, 10);
}

function ouvrirBase(etat: string): DatabaseSync {
  for (const f of readdirSync(etat, { recursive: true, encoding: 'utf8' })) {
    if (!f.endsWith('.sqlite')) continue;
    const base = new DatabaseSync(join(etat, f), { timeout: 5000 });
    if (base.prepare("SELECT 1 FROM sqlite_schema WHERE name = 'installations'").get()) return base;
    base.close();
  }
  throw new Error(`base D1 locale introuvable dans ${etat}`);
}

function portLibre(): Promise<number> {
  return new Promise((resolve, reject) => {
    const s = createServer();
    s.once('error', reject);
    s.listen(0, '127.0.0.1', () => {
      const { port } = s.address() as AddressInfo;
      s.close(() => resolve(port));
    });
  });
}
