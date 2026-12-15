// Ce que la collecte accepte, et rien d'autre (ADR-0017). Le format est celui
// d'internal/telemetry/message.go ; testdata/telemetrie/messages.json le
// vérifie des deux côtés.

const SCHEMA = 1;
const ID = /^[0-9a-f]{32}$/;
const VERSION = /^\d{1,5}\.\d{1,5}\.\d{1,5}(-[0-9A-Za-z.-]{1,40})?$/;
// Les architectures des images publiées.
const ARCHS = ['amd64', 'arm64'];

export interface Message {
  id: string;
  version: string;
  arch: string;
}

/** Lit le message quotidien ; null s'il n'a pas exactement la forme prévue. */
export function lireMessage(corps: unknown): Message | null {
  if (!aExactement(corps, ['schema', 'id', 'version', 'arch'])) return null;
  const { schema, id, version, arch } = corps;
  if (schema !== SCHEMA || !estId(id)) return null;
  if (typeof version !== 'string' || !VERSION.test(version)) return null;
  if (typeof arch !== 'string' || !ARCHS.includes(arch)) return null;
  return { id, version, arch };
}

/** Lit une demande d'effacement et rend l'identifiant ; null si elle est mal formée. */
export function lireEffacement(corps: unknown): string | null {
  if (!aExactement(corps, ['schema', 'id'])) return null;
  return corps.schema === SCHEMA && estId(corps.id) ? corps.id : null;
}

function estId(v: unknown): v is string {
  return typeof v === 'string' && ID.test(v);
}

function aExactement<C extends string>(v: unknown, champs: C[]): v is Record<C, unknown> {
  if (typeof v !== 'object' || v === null) return false;
  const recus = Object.keys(v);
  return recus.length === champs.length && champs.every((c) => recus.includes(c));
}
