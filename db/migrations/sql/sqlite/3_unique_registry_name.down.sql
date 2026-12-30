DROP INDEX uniq_registries_name;
CREATE INDEX idx_registries_name ON registries (name);
