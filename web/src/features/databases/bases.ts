import { timestampMs } from '@bufbuild/protobuf/wkt';

import type { Deployment } from '../../gen/forgenet/v1/deploy_pb';
import type { Template } from '../../gen/forgenet/v1/marketplace_pb';
import type { ServiceLink } from '../../gen/forgenet/v1/servicelink_pb';

/** Une base installée depuis le Marketplace, joignable par d'autres applications. */
export interface Database {
  projectId: string;
  template: Template;
  /** Où une application reliée la joint, ex: "postgres.pg.forgenet.internal:5432". */
  addresses: string[];
  /** Par application, puis service. */
  links: ServiceLink[];
}

const createdMs = (d: Deployment) => (d.createdAt ? timestampMs(d.createdAt) : 0);

/** Adresses des ports `tcp` d'un template installé sous ce projet (ADR-0018). */
function tcpAddresses(template: Template, projectId: string): string[] {
  return template.ports
    .filter((p) => p.protocol === 'tcp')
    .map((p) => `${p.service}.${projectId}.forgenet.internal:${p.port}`);
}

/**
 * Les bases reliables du serveur : les projets dont la stack est en place et
 * dont le dernier déploiement installe un template à port `tcp`. Seuls les
 * templates portent des ports `tcp`, c'est donc la même règle que celle du
 * serveur, qui répond FAILED_PRECONDITION pour tout autre projet.
 */
export function findDatabases(
  deployments: Iterable<Deployment>,
  stacks: ReadonlySet<string>,
  templates: Template[],
  links: ServiceLink[]
): Database[] {
  const latest = new Map<string, Deployment>();
  for (const d of deployments) {
    const seen = latest.get(d.projectId);
    if (!seen || createdMs(d) > createdMs(seen)) latest.set(d.projectId, d);
  }
  const byId = new Map(templates.map((t) => [t.id, t]));
  const databases: Database[] = [];
  for (const [projectId, d] of latest) {
    const template = byId.get(d.template);
    if (!template || !stacks.has(projectId)) continue;
    const addresses = tcpAddresses(template, projectId);
    if (addresses.length === 0) continue;
    databases.push({
      projectId,
      template,
      addresses,
      links: links
        .filter((l) => l.databaseProjectId === projectId)
        .sort(
          (a, b) =>
            a.appProjectId.localeCompare(b.appProjectId) || a.appService.localeCompare(b.appService)
        ),
    });
  }
  return databases.sort((a, b) => a.projectId.localeCompare(b.projectId));
}

/** Les applications qu'on peut relier à une base : toute autre stack en place. */
export function applicationChoices(stacks: ReadonlySet<string>, databaseId: string): string[] {
  return [...stacks].filter((id) => id !== databaseId).sort((a, b) => a.localeCompare(b));
}
