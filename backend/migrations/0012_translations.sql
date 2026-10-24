-- Translations of the master's texts (#12): optional ky/ru/en versions of
-- the bio and "about" blocks, and of each service's name, description and
-- blocks. The main texts stay in their columns; a translation only overrides
-- what it has. Example: {"en": {"name": "Manicure", "details": {"lasts": "3–4 weeks"}}}.
ALTER TABLE masters ADD COLUMN translations JSONB NOT NULL DEFAULT '{}';
ALTER TABLE services ADD COLUMN translations JSONB NOT NULL DEFAULT '{}';
