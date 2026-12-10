-- Typo-tolerant search (step 6). pg_trgm ships with PostgreSQL (and is allowed
-- on Neon) but must be enabled per database. It compares text by trigrams,
-- runs of three characters, so a misspelt name still shares most of its
-- trigrams with the real one. backend/store.go uses its word_similarity().
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- No trigram index yet, on purpose. The search scores every product that passes
-- the other filters and keeps the ones close to the best score (see store.go),
-- and with a few dozen products a full scan is the fastest plan anyway. For a
-- large catalog the next step would be
--   CREATE INDEX products_name_trgm ON products USING gin (name gin_trgm_ops);
-- plus a pre-filter with the index-aware operator ($1 <% name) before scoring.
