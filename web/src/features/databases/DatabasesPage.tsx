import { timestampDate } from '@bufbuild/protobuf/wkt';
import {
  Check,
  ChevronDown,
  Copy,
  Database as DatabaseIcon,
  Link2,
  LoaderCircle,
  ShieldCheck,
  Store,
  Unlink,
} from 'lucide-react';
import { useCallback, useId, useMemo, useState, type FormEvent } from 'react';
import { Link } from 'wouter';

import { Button } from '../../components/ui/Button';
import { fieldClass } from '../../components/ui/field';
import { PageHeader } from '../../components/ui/PageHeader';
import { RequestError } from '../../components/ui/RequestError';
import { UserRole } from '../../gen/forgenet/v1/auth_pb';
import type { ServiceLink } from '../../gen/forgenet/v1/servicelink_pb';
import { describeError } from '../../lib/api/errors';
import { useRequest } from '../../lib/useRequest';
import { useApi, useCurrentUser } from '../auth/session';
import { TemplateIcon } from '../marketplace/parts';
import { applicationChoices, findDatabases, type Database } from './bases';

/** Les déploiements lus pour trouver les bases, comme la page Déploiements. */
const pageSize = 100;

const linkedOn = new Intl.DateTimeFormat('fr-FR', { dateStyle: 'medium' });

export function DatabasesPage() {
  const isAdmin = useCurrentUser().role === UserRole.ADMIN;
  return (
    <>
      <PageHeader
        title="Bases de données"
        description="Les bases installées depuis le Marketplace, l’adresse où les joindre et les applications qui y sont reliées."
      />
      <div className="mt-8">{isAdmin ? <AdminView /> : <MemberNotice />}</div>
    </>
  );
}

function AdminView() {
  const api = useApi();
  const load = useCallback(
    async (signal: AbortSignal) => {
      const [deployments, stacks, templates, links] = await Promise.all([
        api.deployments.listDeployments({ pageSize }, { signal }),
        api.deployments.listStacks({}, { signal }),
        api.marketplace.listTemplates({}, { signal }),
        api.serviceLinks.listServiceLinks({}, { signal }),
      ]);
      return {
        deployments: deployments.deployments,
        stacks: new Set(stacks.stacks.map((s) => s.projectId)),
        templates: templates.templates,
        links: links.links,
      };
    },
    [api]
  );
  const [request, retry] = useRequest(load);

  // Les liaisons faites et défaites sur cette page s'appliquent à la liste
  // chargée, sans la recharger ; un nouveau chargement les reprend par id.
  const [edits, setEdits] = useState<{ added: ServiceLink[]; removed: string[] }>({
    added: [],
    removed: [],
  });
  const databases = useMemo(() => {
    if (request.status !== 'success') {
      return [];
    }
    const { deployments, stacks, templates, links } = request.data;
    const byId = new Map(links.map((l) => [l.id, l]));
    for (const l of edits.added) byId.set(l.id, l);
    for (const id of edits.removed) byId.delete(id);
    return findDatabases(deployments, stacks, templates, [...byId.values()]);
  }, [request, edits]);

  const onLinked = useCallback(
    (link: ServiceLink) => setEdits((e) => ({ ...e, added: [...e.added, link] })),
    []
  );
  const onUnlinked = useCallback(
    (id: string) => setEdits((e) => ({ ...e, removed: [...e.removed, id] })),
    []
  );

  return (
    <>
      {request.status === 'loading' && <DatabasesSkeleton />}
      {request.status === 'error' && <RequestError error={request.error} onRetry={retry} />}
      {request.status === 'success' && (
        <div className="grid items-start gap-8 lg:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
          <section
            aria-labelledby="databases"
            className="animate-rise min-w-0 [animation-delay:60ms]"
          >
            <h2 id="databases" className="text-lg font-semibold">
              {databases.length === 0
                ? 'Aucune base'
                : databases.length === 1
                  ? '1 base installée'
                  : `${databases.length} bases installées`}
            </h2>
            {databases.length === 0 ? (
              <NoDatabase />
            ) : (
              <ul aria-label="Bases installées" className="mt-4 space-y-4">
                {databases.map((db) => (
                  <DatabaseItem
                    key={db.projectId}
                    database={db}
                    choices={applicationChoices(request.data.stacks, db.projectId)}
                    onLinked={onLinked}
                    onUnlinked={onUnlinked}
                  />
                ))}
              </ul>
            )}
          </section>
          <aside className="animate-rise [animation-delay:120ms] lg:sticky lg:top-6">
            <HowItWorks />
          </aside>
        </div>
      )}
    </>
  );
}

interface ItemProps {
  database: Database;
  /** Les applications qu'on peut relier à cette base. */
  choices: string[];
  onLinked: (link: ServiceLink) => void;
  onUnlinked: (id: string) => void;
}

function DatabaseItem({ database, choices, onLinked, onUnlinked }: ItemProps) {
  const { projectId, template, addresses, links } = database;
  const titleId = useId();
  const [linking, setLinking] = useState(false);
  const [success, setSuccess] = useState<string>();

  return (
    <li
      aria-labelledby={titleId}
      className="rounded-lg border border-iron-800 bg-iron-900/40 px-5 py-5"
    >
      <div className="flex items-start gap-4">
        <TemplateIcon svg={template.iconSvg} className="size-11" />
        <div className="min-w-0">
          <h3 id={titleId} className="truncate font-mono text-lg font-semibold text-iron-100">
            {projectId}
          </h3>
          <p className="mt-0.5 text-sm text-iron-300">
            {template.name}
            {template.version && ` ${template.version}`}
          </p>
        </div>
      </div>

      <div className="mt-5">
        <p className="text-sm font-medium text-iron-300">
          {addresses.length > 1 ? 'Adresses dans le serveur' : 'Adresse dans le serveur'}
        </p>
        <ul className="mt-2 space-y-2">
          {addresses.map((address) => (
            <li key={address}>
              <Address value={address} />
            </li>
          ))}
        </ul>
      </div>

      <div className="mt-6">
        <p className="text-sm font-medium text-iron-300">
          {links.length === 0
            ? 'Aucune application reliée'
            : links.length === 1
              ? '1 application reliée'
              : `${links.length} applications reliées`}
        </p>
        {links.length > 0 && (
          <ul
            aria-label={`Applications reliées à ${projectId}`}
            className="mt-2 divide-y divide-iron-800 overflow-hidden rounded-md border border-iron-800"
          >
            {links.map((l) => (
              <LinkRow
                key={l.id}
                link={l}
                onUnlinked={(id) => {
                  setSuccess(undefined);
                  onUnlinked(id);
                }}
              />
            ))}
          </ul>
        )}
      </div>

      <p
        role="status"
        className="empty:hidden mt-4 rounded-md border border-ok-400/40 px-3 py-2.5 text-sm text-iron-100"
      >
        {success}
      </p>

      {linking ? (
        <LinkForm
          database={database}
          choices={choices}
          onCancel={() => setLinking(false)}
          onLinked={(link) => {
            onLinked(link);
            setLinking(false);
            const where = link.addresses.join(', ') || addresses.join(', ');
            setSuccess(
              `${link.appProjectId} / ${link.appService} joint maintenant la base à l’adresse ${where}.`
            );
          }}
        />
      ) : (
        <Button
          variant="quiet"
          className="mt-5"
          onClick={() => {
            setSuccess(undefined);
            setLinking(true);
          }}
        >
          <Link2 aria-hidden="true" className="size-4" />
          Relier une application
        </Button>
      )}
    </li>
  );
}

/** Adresse interne d'une base, copiable d'un geste pour la coller dans une application. */
function Address({ value }: { value: string }) {
  const [copied, setCopied] = useState(false);
  const canCopy = typeof navigator !== 'undefined' && !!navigator.clipboard;

  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // Copie refusée par le navigateur : l'adresse reste lisible et sélectionnable.
    }
  }

  return (
    <div className="flex items-center gap-2 rounded-md border border-iron-800 bg-iron-950 py-1 pr-1 pl-3">
      <code className="min-w-0 flex-1 truncate font-mono text-sm text-gold-300">{value}</code>
      {canCopy && (
        <button
          type="button"
          onClick={() => void copy()}
          aria-label={copied ? `Adresse ${value} copiée` : `Copier l’adresse ${value}`}
          className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-iron-300 transition-colors hover:bg-iron-850 hover:text-iron-100 focus-visible:outline-2 focus-visible:outline-gold-400"
        >
          {copied ? (
            <Check aria-hidden="true" className="size-4 text-ok-400" />
          ) : (
            <Copy aria-hidden="true" className="size-4" />
          )}
        </button>
      )}
    </div>
  );
}

function LinkRow({ link, onUnlinked }: { link: ServiceLink; onUnlinked: (id: string) => void }) {
  const api = useApi();
  const [confirming, setConfirming] = useState(false);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string>();
  const errorId = useId();
  const name = `${link.appProjectId} / ${link.appService}`;

  async function unlink() {
    setPending(true);
    setError(undefined);
    try {
      await api.serviceLinks.removeServiceLink({ linkId: link.id });
      onUnlinked(link.id);
    } catch (err) {
      setError(describeError(err));
      setPending(false);
    }
  }

  return (
    <li className="px-4 py-3 transition-colors hover:bg-iron-900/60">
      <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2">
        <div className="min-w-0">
          <p className="truncate font-mono text-iron-100">{name}</p>
          {link.createdAt && (
            <p className="mt-0.5 text-xs text-iron-300">
              Reliée le {linkedOn.format(timestampDate(link.createdAt))}
            </p>
          )}
        </div>
        {!confirming && (
          <Button
            variant="quiet"
            onClick={() => setConfirming(true)}
            aria-label={`Délier ${name}`}
            className="shrink-0"
          >
            <Unlink aria-hidden="true" className="size-4" />
            Délier
          </Button>
        )}
      </div>
      {confirming && (
        <div
          role="group"
          aria-label={`Délier ${name}`}
          aria-describedby={error ? errorId : undefined}
          className="mt-3 rounded-md border border-danger-400/40 bg-danger-950 px-3 py-3"
        >
          <p className="text-sm text-iron-100">
            Délier <span className="font-mono">{name}</span> ? Le service quitte le réseau de la
            base et ne pourra plus la joindre.
          </p>
          {error && (
            <p id={errorId} role="alert" className="mt-2 text-sm text-danger-400">
              {error}
            </p>
          )}
          <div className="mt-3 flex flex-wrap gap-3">
            <Button variant="danger" onClick={() => void unlink()} disabled={pending}>
              {pending && <LoaderCircle aria-hidden="true" className="size-4 animate-spin" />}
              {pending ? 'Retrait…' : 'Confirmer'}
            </Button>
            <Button
              variant="quiet"
              onClick={() => {
                setConfirming(false);
                setError(undefined);
              }}
              disabled={pending}
            >
              Annuler
            </Button>
          </div>
        </div>
      )}
    </li>
  );
}

interface FormValues {
  app: string;
  service: string;
}

function LinkForm({
  database,
  choices,
  onCancel,
  onLinked,
}: {
  database: Database;
  choices: string[];
  onCancel: () => void;
  onLinked: (link: ServiceLink) => void;
}) {
  const api = useApi();
  const [values, setValues] = useState<FormValues>({ app: '', service: '' });
  const [problems, setProblems] = useState<Partial<Record<keyof FormValues, string>>>({});
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string>();
  const ids = { title: useId(), app: useId(), service: useId(), error: useId() };

  if (choices.length === 0) {
    return (
      <div className="mt-5 rounded-md border border-dashed border-iron-700 px-4 py-4 text-sm text-iron-300">
        <p>Aucune autre application n’est déployée sur ce serveur : il n’y a rien à relier.</p>
        <Button variant="quiet" className="mt-3" onClick={onCancel}>
          Fermer
        </Button>
      </div>
    );
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const found: Partial<Record<keyof FormValues, string>> = {};
    if (!values.app) found.app = 'Choisissez l’application à relier.';
    if (!values.service.trim()) found.service = 'Saisissez le service du fichier Compose.';
    setProblems(found);
    if (Object.keys(found).length > 0) {
      setError(undefined);
      return;
    }
    setPending(true);
    setError(undefined);
    try {
      const res = await api.serviceLinks.addServiceLink({
        databaseProjectId: database.projectId,
        appProjectId: values.app,
        appService: values.service.trim(),
      });
      if (res.link) onLinked(res.link);
    } catch (err) {
      setError(describeError(err));
      setPending(false);
    }
  }

  const border = (key: keyof FormValues) =>
    problems[key] ? 'border-danger-400' : 'border-iron-700';
  const hint = (key: keyof FormValues) =>
    problems[key] && (
      <p id={`${ids[key]}-hint`} className="mt-1.5 text-sm text-danger-400">
        {problems[key]}
      </p>
    );

  return (
    <form
      noValidate
      onSubmit={submit}
      aria-labelledby={ids.title}
      aria-describedby={error ? ids.error : undefined}
      className="mt-5 rounded-md border border-iron-700 bg-iron-900 px-4 py-4"
    >
      <h4 id={ids.title} className="font-semibold">
        Relier une application à <span className="font-mono">{database.projectId}</span>
      </h4>
      <div className="mt-4 grid gap-4 sm:grid-cols-2">
        <div>
          <label htmlFor={ids.app} className="text-sm font-medium">
            Application
          </label>
          <div className="relative">
            <select
              id={ids.app}
              name="app"
              value={values.app}
              onChange={(e) => setValues((v) => ({ ...v, app: e.target.value }))}
              aria-invalid={problems.app ? true : undefined}
              aria-describedby={problems.app ? `${ids.app}-hint` : undefined}
              className={`${fieldClass} appearance-none pr-10 font-mono ${border('app')}`}
            >
              <option value="">Choisir…</option>
              {choices.map((id) => (
                <option key={id} value={id}>
                  {id}
                </option>
              ))}
            </select>
            <ChevronDown
              aria-hidden="true"
              className="pointer-events-none absolute top-1/2 right-3 mt-0.75 size-4 -translate-y-1/2 text-iron-300"
            />
          </div>
          {hint('app')}
        </div>
        <div>
          <label htmlFor={ids.service} className="text-sm font-medium">
            Service
          </label>
          <input
            id={ids.service}
            name="service"
            value={values.service}
            onChange={(e) => setValues((v) => ({ ...v, service: e.target.value }))}
            aria-invalid={problems.service ? true : undefined}
            aria-describedby={problems.service ? `${ids.service}-hint` : `${ids.service}-help`}
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            placeholder="web"
            className={`${fieldClass} font-mono ${border('service')}`}
          />
          {problems.service ? (
            hint('service')
          ) : (
            <p id={`${ids.service}-help`} className="mt-1.5 text-xs text-iron-300">
              Le service du fichier Compose qui parle à la base. Lui seul la verra.
            </p>
          )}
        </div>
      </div>

      {error && (
        <p
          id={ids.error}
          role="alert"
          className="mt-4 rounded-md border border-danger-400/40 bg-danger-950 px-3 py-2.5 text-sm text-iron-100"
        >
          {error}
        </p>
      )}

      <div className="mt-4 flex flex-wrap gap-3">
        <Button type="submit" disabled={pending}>
          {pending && <LoaderCircle aria-hidden="true" className="size-4 animate-spin" />}
          {pending ? 'Liaison…' : 'Relier'}
        </Button>
        <Button variant="quiet" onClick={onCancel} disabled={pending}>
          Annuler
        </Button>
      </div>
    </form>
  );
}

function HowItWorks() {
  const points = [
    'Seul le service choisi entre sur le réseau interne de la base. Le reste de l’application ne la voit pas.',
    'Ce réseau ne sort pas du serveur : la base n’est jamais ouverte sur Internet, ni au reverse proxy.',
    'Un redéploiement de l’application garde la liaison. Chaque liaison et chaque retrait sont inscrits au journal d’audit.',
  ];
  return (
    <div className="rounded-lg border border-iron-800 bg-iron-900 px-5 py-5">
      <h2 className="flex items-center gap-2 text-lg font-semibold">
        <ShieldCheck aria-hidden="true" className="size-5 text-gold-400" />
        Ce que fait une liaison
      </h2>
      <ul className="mt-3 space-y-3 text-sm text-iron-300">
        {points.map((p) => (
          <li key={p} className="flex gap-3">
            <span aria-hidden="true" className="mt-2 size-1.5 shrink-0 rounded-full bg-gold-400" />
            {p}
          </li>
        ))}
      </ul>
    </div>
  );
}

function NoDatabase() {
  return (
    <div className="mt-4 rounded-lg border border-dashed border-iron-700 px-5 py-8 text-center">
      <DatabaseIcon aria-hidden="true" className="mx-auto size-6 text-iron-300" />
      <p className="mt-3 text-iron-300">
        Aucune base n’est installée sur ce serveur. Installez PostgreSQL, MySQL ou Redis depuis le
        Marketplace, puis reliez-la ici à vos applications.
      </p>
      <Link
        href="/marketplace"
        className="mt-4 inline-flex min-h-11 items-center gap-2 rounded-md px-2 text-sm font-medium text-gold-400 hover:text-gold-300 focus-visible:outline-2 focus-visible:outline-gold-400"
      >
        <Store aria-hidden="true" className="size-4" />
        Ouvrir le Marketplace
      </Link>
    </div>
  );
}

function MemberNotice() {
  return (
    <div className="animate-rise flex max-w-2xl items-start gap-4 rounded-lg border border-iron-700 bg-iron-900 px-5 py-6">
      <span className="flex size-10 shrink-0 items-center justify-center rounded-md bg-iron-850 text-gold-400">
        <ShieldCheck aria-hidden="true" className="size-5" />
      </span>
      <div>
        <p className="font-semibold">Réservé aux administrateurs</p>
        <p className="mt-1 text-sm text-iron-300">
          Relier une application à une base lui ouvre l’accès aux données : seul un administrateur
          peut voir les bases et leurs liaisons.
        </p>
      </div>
    </div>
  );
}

function DatabasesSkeleton() {
  return (
    <div role="status" aria-live="polite" className="space-y-4 lg:max-w-[62%]">
      <span className="sr-only">Chargement des bases…</span>
      {[0, 1].map((row) => (
        <div
          key={row}
          className="flex items-start gap-4 rounded-lg border border-iron-800 bg-iron-900/50 px-5 py-5"
        >
          <span className="block size-11 animate-pulse rounded-md bg-iron-800" />
          <div className="flex-1 space-y-2 pt-1">
            <span className="block h-3.5 w-32 animate-pulse rounded bg-iron-800" />
            <span className="block h-3 w-24 animate-pulse rounded bg-iron-800" />
          </div>
        </div>
      ))}
    </div>
  );
}
