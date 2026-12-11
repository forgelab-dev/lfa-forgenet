import { create } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { describe, expect, it } from 'vitest';

import { DeploymentSchema, type Deployment } from '../../gen/forgenet/v1/deploy_pb';
import { TemplateSchema, type Template } from '../../gen/forgenet/v1/marketplace_pb';
import { ServiceLinkSchema, type ServiceLink } from '../../gen/forgenet/v1/servicelink_pb';
import { applicationChoices, findDatabases } from './bases';

const at = (day: number) => timestampFromMs(Date.UTC(2026, 11, day));

const deployment = (id: string, projectId: string, template: string, day: number): Deployment =>
  create(DeploymentSchema, { id, projectId, template, createdAt: at(day) });

const postgres: Template = create(TemplateSchema, {
  id: 'postgres',
  name: 'PostgreSQL',
  ports: [{ service: 'postgres', port: 5432, protocol: 'tcp' }],
});
const gitea: Template = create(TemplateSchema, {
  id: 'gitea',
  name: 'Gitea',
  ports: [
    { service: 'gitea', port: 3000, protocol: 'http' },
    { service: 'gitea', port: 22, protocol: 'ssh' },
  ],
});

const link = (id: string, db: string, app: string, service: string): ServiceLink =>
  create(ServiceLinkSchema, { id, databaseProjectId: db, appProjectId: app, appService: service });

describe('findDatabases', () => {
  it('ne garde que les installations en place d’un template à port tcp', () => {
    const bases = findDatabases(
      [
        deployment('d1', 'pg', 'postgres', 1),
        deployment('d2', 'forge', 'gitea', 2),
        deployment('d3', 'boutique', '', 3),
        // Installée puis supprimée : plus de stack.
        deployment('d4', 'ancienne', 'postgres', 4),
      ],
      new Set(['pg', 'forge', 'boutique']),
      [postgres, gitea],
      []
    );

    expect(bases.map((b) => b.projectId)).toEqual(['pg']);
    expect(bases[0].template.name).toBe('PostgreSQL');
    expect(bases[0].addresses).toEqual(['postgres.pg.forgenet.internal:5432']);
  });

  it('suit le dernier déploiement d’un projet, pas le premier', () => {
    const bases = findDatabases(
      [deployment('d1', 'pg', 'postgres', 1), deployment('d2', 'pg', '', 5)],
      new Set(['pg']),
      [postgres],
      []
    );

    expect(bases).toEqual([]);
  });

  it('range chaque liaison sous sa base, par application puis service', () => {
    const bases = findDatabases(
      [deployment('d1', 'pg', 'postgres', 1), deployment('d2', 'autre', 'postgres', 2)],
      new Set(['pg', 'autre']),
      [postgres],
      [
        link('l3', 'pg', 'vitrine', 'web'),
        link('l2', 'pg', 'boutique', 'worker'),
        link('l1', 'pg', 'boutique', 'api'),
        link('l4', 'autre', 'vitrine', 'web'),
      ]
    );

    expect(bases.map((b) => b.projectId)).toEqual(['autre', 'pg']);
    expect(bases[1].links.map((l) => l.id)).toEqual(['l1', 'l2', 'l3']);
    expect(bases[0].links.map((l) => l.id)).toEqual(['l4']);
  });
});

describe('applicationChoices', () => {
  it('propose les autres stacks en place, par nom, jamais la base elle-même', () => {
    expect(applicationChoices(new Set(['vitrine', 'pg', 'boutique']), 'pg')).toEqual([
      'boutique',
      'vitrine',
    ]);
  });
});
