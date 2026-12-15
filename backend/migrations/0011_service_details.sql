-- Structured descriptions (#13). A service gets optional blocks ("what's
-- included", "who it's for", "how long it lasts", "how to prepare",
-- "aftercare") and the master's "about" gets experience, education and
-- materials. Keys are checked in the API; the old one-field description and
-- bio stay as the short intro, so existing pages look the same.
ALTER TABLE services ADD COLUMN details JSONB NOT NULL DEFAULT '{}';
ALTER TABLE masters ADD COLUMN about JSONB NOT NULL DEFAULT '{}';
