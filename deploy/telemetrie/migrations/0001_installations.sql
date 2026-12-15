-- Tout ce que la collecte garde (ADR-0017). Les dates sont au jour près :
-- l'heure d'un message n'apprend rien d'utile.
CREATE TABLE installations (
  id         TEXT NOT NULL PRIMARY KEY CHECK (length(id) = 32),
  version    TEXT NOT NULL,
  arch       TEXT NOT NULL,
  first_seen TEXT NOT NULL,
  last_seen  TEXT NOT NULL
) STRICT, WITHOUT ROWID;

CREATE INDEX installations_last_seen ON installations (last_seen);
