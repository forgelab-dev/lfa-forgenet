WITH actives AS (
  SELECT version, arch FROM installations WHERE last_seen >= date('now', '-30 days')
)
SELECT 'toutes' AS version, 'toutes' AS arch, count(*) AS actives FROM actives
UNION ALL
SELECT * FROM (
  SELECT version, arch, count(*) FROM actives GROUP BY version, arch ORDER BY count(*) DESC, version DESC, arch
);
