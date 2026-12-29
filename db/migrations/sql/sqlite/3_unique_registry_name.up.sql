-- Registries could share a name before this version. The oldest one keeps it;
-- the others get a "-duplicate-<id>" suffix, trimmed to 64 characters.
-- NOCASE matches the case-insensitive comparison MySQL uses.
UPDATE registries
SET name = substr(name, 1, 64 - length('-duplicate-' || id)) || '-duplicate-' || id
WHERE id NOT IN (SELECT MIN(id) FROM registries GROUP BY name COLLATE NOCASE);

DROP INDEX idx_registries_name;
CREATE UNIQUE INDEX uniq_registries_name ON registries (name COLLATE NOCASE);
