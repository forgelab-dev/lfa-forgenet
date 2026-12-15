// Point de collecte de la télémétrie opt-in (ADR-0017).
//
// L'adresse IP de l'appelant n'est ni lue ni écrite : ne pas lire ici
// l'en-tête CF-Connecting-IP, ni noter la requête dans un journal.
import { lireEffacement, lireMessage } from '../../lib/message.ts';

interface Env {
  DB: D1Database;
}

const TAILLE_MAX = 1024;
const SILENCE_MAX_JOURS = 90;

/** Message quotidien : note l'installation, ou la met à jour. */
export const onRequestPost: PagesFunction<Env> = async ({ request, env }) => {
  const corps = await lireCorps(request);
  if (corps instanceof Response) return corps;
  const message = lireMessage(corps);
  if (!message) return vide(400);

  const aujourdhui = jour(0);
  await env.DB.batch([
    env.DB.prepare(
      `INSERT INTO installations (id, version, arch, first_seen, last_seen)
       VALUES (?1, ?2, ?3, ?4, ?4)
       ON CONFLICT (id) DO UPDATE SET version = ?2, arch = ?3, last_seen = ?4`
    ).bind(message.id, message.version, message.arch, aujourdhui),
    // Cloudflare Pages n'a pas de tâche planifiée : chaque message fait le
    // ménage des identifiants devenus silencieux.
    env.DB.prepare('DELETE FROM installations WHERE last_seen < ?1').bind(jour(SILENCE_MAX_JOURS)),
  ]);
  return vide(204);
};

/** Dernier message, à la désactivation : efface la ligne de l'identifiant. */
export const onRequestDelete: PagesFunction<Env> = async ({ request, env }) => {
  const corps = await lireCorps(request);
  if (corps instanceof Response) return corps;
  const id = lireEffacement(corps);
  if (!id) return vide(400);

  await env.DB.prepare('DELETE FROM installations WHERE id = ?1').bind(id).run();
  return vide(204);
};

/** Toute autre méthode : la collecte ne se lit pas depuis Internet. */
export const onRequest: PagesFunction<Env> = () => vide(405, { Allow: 'POST, DELETE' });

function vide(status: number, headers?: Record<string, string>): Response {
  return new Response(null, { status, headers });
}

/** Le jour d'il y a n jours, en UTC : AAAA-MM-JJ, sans l'heure. */
function jour(n: number): string {
  return new Date(Date.now() - n * 86_400_000).toISOString().slice(0, 10);
}

/** Lit le JSON reçu sans jamais garder plus de TAILLE_MAX octets. */
async function lireCorps(request: Request): Promise<unknown> {
  const type = request.headers.get('Content-Type') ?? '';
  if (type.split(';')[0]?.trim().toLowerCase() !== 'application/json') return vide(415);
  if (Number(request.headers.get('Content-Length') ?? 0) > TAILLE_MAX) return vide(413);
  if (!request.body) return vide(400);

  // Content-Length peut manquer : la taille se compte aussi à la lecture.
  const decodeur = new TextDecoder();
  let texte = '';
  let taille = 0;
  for await (const morceau of request.body) {
    taille += morceau.byteLength;
    if (taille > TAILLE_MAX) return vide(413);
    texte += decodeur.decode(morceau, { stream: true });
  }
  try {
    return JSON.parse(texte + decodeur.decode());
  } catch {
    return vide(400);
  }
}
