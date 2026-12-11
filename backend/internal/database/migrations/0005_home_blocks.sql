-- Homepage layout (step 10). Each row is one block on the homepage, in
-- position order. The frontend has no list of blocks: it draws whatever
-- GET /api/home returns, so the homepage changes by editing these rows.
CREATE TABLE home_blocks (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    position integer NOT NULL UNIQUE,
    -- Which backend code fills the block (blockSources in backend/home.go).
    -- No CHECK on the allowed values: the server skips a source it does not
    -- know, so a new source can be added in code and data in either order.
    source   text NOT NULL,
    title    text NOT NULL,
    -- Settings that only some sources use, e.g. the banner's product. jsonb
    -- stores JSON that Postgres has parsed and validated, so each source can
    -- have its own settings without a column for every one of them.
    settings jsonb NOT NULL DEFAULT '{}',
    -- Switch a block off without losing its settings.
    enabled  boolean NOT NULL DEFAULT true
);

-- The default layout. It is part of the migration, not the demo seed, because
-- production's catalog was seeded before this table existed.
INSERT INTO home_blocks (position, source, title, settings) VALUES
    (10, 'banner', 'Baldur''s Gate 3',
        '{"product": "baldurs-gate-3", "text": "Gather your party: the award-winning RPG from Larian Studios, from trusted sellers."}'),
    (20, 'best_sellers', 'Best sellers', '{"limit": 8}'),
    (30, 'deals', 'Deals', '{"limit": 8}'),
    (40, 'new_releases', 'New releases', '{"limit": 8, "link": "/store?sort=newest"}');
-- Positions go up in tens, so a block can later be put between two others
-- without renumbering the rest.
