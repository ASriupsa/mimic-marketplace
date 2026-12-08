-- Demo catalog, loaded by `go run . -seed` into an empty database.
-- Games are real; sellers, prices and keys are made up. Prices are euro cents.

INSERT INTO platforms (slug, name) VALUES
    ('steam',       'Steam'),
    ('epic',        'Epic Games'),
    ('gog',         'GOG'),
    ('ea',          'EA app'),
    ('ubisoft',     'Ubisoft Connect'),
    ('xbox',        'Xbox'),
    ('playstation', 'PlayStation'),
    ('nintendo',    'Nintendo eShop');

INSERT INTO regions (slug, name) VALUES
    ('global',         'Global'),
    ('europe',         'Europe'),
    ('north-america',  'North America'),
    ('united-kingdom', 'United Kingdom');

INSERT INTO sellers (slug, name, rating) VALUES
    ('pixelvault',  'PixelVault',     4.9),
    ('keyhaven',    'KeyHaven',       4.7),
    ('gamenest',    'GameNest',       4.8),
    ('codecrate',   'CodeCrate',      4.5),
    ('lootline',    'LootLine',       4.6),
    ('nordkeys',    'NordKeys',       4.9),
    ('quickplay',   'QuickPlay Keys', 4.3),
    ('retrorealm',  'RetroRealm',     4.4);

-- Each game's platforms and typical price only drive the offer generation below,
-- so they live in a temporary table that disappears when this transaction ends.
CREATE TEMPORARY TABLE seed_products (
    slug             text,
    name             text,
    description      text,
    developer        text,
    publisher        text,
    release_date     date,
    base_price_cents integer,
    platforms        text[]
) ON COMMIT DROP;

-- Apostrophes inside SQL strings are written twice: 'Baldur''s Gate 3'.
INSERT INTO seed_products VALUES
    ('elden-ring', 'Elden Ring', 'An open-world action RPG set in the Lands Between, where a Tarnished seeks to become Elden Lord.', 'FromSoftware', 'Bandai Namco Entertainment', '2022-02-25', 5999, '{steam,playstation,xbox}'),
    ('cyberpunk-2077', 'Cyberpunk 2077', 'A story-driven RPG in Night City, a megalopolis obsessed with power, glamour and body modification.', 'CD Projekt Red', 'CD Projekt', '2020-12-10', 4999, '{steam,gog,epic,playstation,xbox}'),
    ('the-witcher-3-wild-hunt', 'The Witcher 3: Wild Hunt', 'Geralt of Rivia hunts for his adopted daughter across a war-torn open world.', 'CD Projekt Red', 'CD Projekt', '2015-05-19', 2999, '{steam,gog,playstation,xbox,nintendo}'),
    ('red-dead-redemption-2', 'Red Dead Redemption 2', 'Outlaw Arthur Morgan and the Van der Linde gang flee across a vast American frontier.', 'Rockstar Games', 'Rockstar Games', '2018-10-26', 5999, '{steam,epic,playstation,xbox}'),
    ('grand-theft-auto-v', 'Grand Theft Auto V', 'Three criminals pull off heists across Los Santos, with an online world alongside the story.', 'Rockstar North', 'Rockstar Games', '2013-09-17', 2999, '{steam,epic,playstation,xbox}'),
    ('baldurs-gate-3', 'Baldur''s Gate 3', 'A party-based RPG in the Forgotten Realms with turn-based combat and choices that reshape the story.', 'Larian Studios', 'Larian Studios', '2023-08-03', 5999, '{steam,gog,playstation,xbox}'),
    ('hogwarts-legacy', 'Hogwarts Legacy', 'An open-world action RPG set in the wizarding world of the 1800s.', 'Avalanche Software', 'Warner Bros. Games', '2023-02-10', 5999, '{steam,epic,playstation,xbox}'),
    ('stardew-valley', 'Stardew Valley', 'Inherit a run-down farm, grow crops, raise animals and become part of a small town.', 'ConcernedApe', 'ConcernedApe', '2016-02-26', 1399, '{steam,gog,playstation,xbox,nintendo}'),
    ('hollow-knight', 'Hollow Knight', 'A hand-drawn action adventure through a vast, ruined kingdom of insects.', 'Team Cherry', 'Team Cherry', '2017-02-24', 1499, '{steam,gog,nintendo}'),
    ('hades', 'Hades', 'A rogue-like dungeon crawler in which the son of Hades fights his way out of the underworld.', 'Supergiant Games', 'Supergiant Games', '2020-09-17', 2499, '{steam,epic,nintendo}'),
    ('sekiro-shadows-die-twice', 'Sekiro: Shadows Die Twice', 'A shinobi seeks revenge in a reimagined late-1500s Japan, with precise sword combat.', 'FromSoftware', 'Activision', '2019-03-22', 5999, '{steam,playstation,xbox}'),
    ('dark-souls-iii', 'Dark Souls III', 'A dark fantasy action RPG of demanding combat in the dying kingdom of Lothric.', 'FromSoftware', 'Bandai Namco Entertainment', '2016-04-12', 5999, '{steam,playstation,xbox}'),
    ('god-of-war', 'God of War', 'Kratos and his son Atreus journey through the realms of Norse mythology.', 'Santa Monica Studio', 'Sony Interactive Entertainment', '2018-04-20', 4999, '{steam,playstation}'),
    ('forza-horizon-5', 'Forza Horizon 5', 'An open-world racing festival across the landscapes of Mexico.', 'Playground Games', 'Xbox Game Studios', '2021-11-09', 5999, '{steam,xbox}'),
    ('starfield', 'Starfield', 'A space role-playing game: build a ship, explore planets and join factions across the Settled Systems.', 'Bethesda Game Studios', 'Bethesda Softworks', '2023-09-06', 6999, '{steam,xbox}'),
    ('skyrim-special-edition', 'The Elder Scrolls V: Skyrim Special Edition', 'An open-world fantasy RPG in the frozen province of Skyrim, where dragons have returned.', 'Bethesda Game Studios', 'Bethesda Softworks', '2016-10-28', 3999, '{steam,playstation,xbox,nintendo}'),
    ('fallout-4', 'Fallout 4', 'Survive and rebuild in the post-nuclear wasteland of the Commonwealth.', 'Bethesda Game Studios', 'Bethesda Softworks', '2015-11-10', 1999, '{steam,playstation,xbox}'),
    ('assassins-creed-valhalla', 'Assassin''s Creed Valhalla', 'Lead a Viking clan from Norway to settle and raid across 9th-century England.', 'Ubisoft Montreal', 'Ubisoft', '2020-11-10', 5999, '{ubisoft,epic,playstation,xbox}'),
    ('far-cry-6', 'Far Cry 6', 'Join a guerrilla revolution against a dictator on the tropical island of Yara.', 'Ubisoft Toronto', 'Ubisoft', '2021-10-07', 5999, '{ubisoft,epic,playstation,xbox}'),
    ('ea-sports-fc-25', 'EA Sports FC 25', 'Club football with licensed leagues, Ultimate Team and career modes.', 'EA Vancouver', 'Electronic Arts', '2024-09-27', 6999, '{ea,steam,playstation,xbox,nintendo}'),
    ('battlefield-2042', 'Battlefield 2042', 'Large-scale multiplayer warfare across near-future battlefields.', 'DICE', 'Electronic Arts', '2021-11-19', 5999, '{ea,steam,playstation,xbox}'),
    ('the-sims-4-cats-and-dogs', 'The Sims 4: Cats & Dogs', 'An expansion pack that adds pets, a vet clinic and the town of Brindleton Bay.', 'Maxis', 'Electronic Arts', '2017-11-10', 3999, '{ea,steam,playstation,xbox}'),
    ('it-takes-two', 'It Takes Two', 'A co-op adventure for two players about a couple turned into dolls.', 'Hazelight Studios', 'Electronic Arts', '2021-03-26', 3999, '{ea,steam,playstation,xbox,nintendo}'),
    ('call-of-duty-modern-warfare-iii', 'Call of Duty: Modern Warfare III', 'A first-person shooter with a campaign against Vladimir Makarov, multiplayer and Zombies.', 'Sledgehammer Games', 'Activision', '2023-11-10', 6999, '{steam,playstation,xbox}'),
    ('diablo-iv', 'Diablo IV', 'An action RPG of loot and demons in the dark, open world of Sanctuary.', 'Blizzard Entertainment', 'Blizzard Entertainment', '2023-06-06', 6999, '{steam,playstation,xbox}'),
    ('terraria', 'Terraria', 'Dig, build, fight and explore in a 2D sandbox world.', 'Re-Logic', 'Re-Logic', '2011-05-16', 999, '{steam,gog,playstation,xbox,nintendo}'),
    ('resident-evil-4', 'Resident Evil 4', 'A remake of the survival horror classic: Leon S. Kennedy searches rural Spain for the president''s daughter.', 'Capcom', 'Capcom', '2023-03-24', 3999, '{steam,playstation,xbox}'),
    ('monster-hunter-world', 'Monster Hunter: World', 'Hunt huge monsters across living ecosystems and craft gear from what you carve.', 'Capcom', 'Capcom', '2018-01-26', 2999, '{steam,playstation,xbox}'),
    ('zelda-tears-of-the-kingdom', 'The Legend of Zelda: Tears of the Kingdom', 'Link explores Hyrule and the islands in the sky above it, building machines from what he finds.', 'Nintendo EPD', 'Nintendo', '2023-05-12', 6999, '{nintendo}'),
    ('super-mario-odyssey', 'Super Mario Odyssey', 'Mario travels between kingdoms aboard the Odyssey, with his hat Cappy.', 'Nintendo EPD', 'Nintendo', '2017-10-27', 4999, '{nintendo}'),
    ('mario-kart-8-deluxe', 'Mario Kart 8 Deluxe', 'Kart racing with Nintendo characters, local and online multiplayer.', 'Nintendo EPD', 'Nintendo', '2017-04-28', 4999, '{nintendo}'),
    ('disco-elysium', 'Disco Elysium', 'A detective role-playing game in which you solve a murder through conversation and your own psyche.', 'ZA/UM', 'ZA/UM', '2019-10-15', 3999, '{steam,gog,epic}'),
    ('sea-of-thieves', 'Sea of Thieves', 'A shared-world pirate adventure: crew a ship, hunt treasure and fight other players.', 'Rare', 'Xbox Game Studios', '2018-03-20', 3999, '{steam,xbox}'),
    ('lies-of-p', 'Lies of P', 'A souls-like action game inspired by Pinocchio, set in the Belle Epoque city of Krat.', 'Round8 Studio', 'Neowiz', '2023-09-19', 5999, '{steam,playstation,xbox}');

INSERT INTO products (slug, name, description, developer, publisher, release_date)
SELECT slug, name, description, developer, publisher, release_date
FROM seed_products;

-- Offers. Every combination of game, one of its platforms, region and seller is
-- a candidate; roughly one in five is kept.
--
-- hashtext() turns a string into a fixed number, so these "random" choices come
-- out the same on every run and local data matches production. The ::bigint
-- cast comes before abs() because abs() of the smallest 32-bit integer overflows.
INSERT INTO offers (product_id, seller_id, platform_id, region_id, price_cents)
SELECT p.id, s.id, pl.id, r.id,
       -- 75% to 114% of the typical price, then rounded down to a .99 ending.
       (sp.base_price_cents * (75 + h.n % 40) / 100) / 100 * 100 + 99
FROM seed_products sp
JOIN products p   ON p.slug = sp.slug
JOIN platforms pl ON pl.slug = ANY (sp.platforms)
CROSS JOIN regions r
CROSS JOIN sellers s
CROSS JOIN LATERAL (
    SELECT abs(hashtext(sp.slug || pl.slug || r.slug || s.slug)::bigint) AS n
) h
WHERE h.n % 5 = 0;

-- The one-in-five rule can leave a game/platform pair with no Global offer.
-- For each such pair, add one from the seller whose hash sorts first.
INSERT INTO offers (product_id, seller_id, platform_id, region_id, price_cents)
SELECT DISTINCT ON (p.id, pl.id)
       p.id, s.id, pl.id, r.id,
       (sp.base_price_cents * (75 + h.n % 40) / 100) / 100 * 100 + 99
FROM seed_products sp
JOIN products p   ON p.slug = sp.slug
JOIN platforms pl ON pl.slug = ANY (sp.platforms)
JOIN regions r    ON r.slug = 'global'
CROSS JOIN sellers s
CROSS JOIN LATERAL (
    SELECT abs(hashtext(sp.slug || pl.slug || r.slug || s.slug)::bigint) AS n
) h
WHERE NOT EXISTS (
    SELECT 1 FROM offers o
    WHERE o.product_id = p.id AND o.platform_id = pl.id AND o.region_id = r.id
)
ORDER BY p.id, pl.id, h.n;

-- 3 to 12 keys per offer, formatted like ABCDE-12345-F6789. Codes use random()
-- rather than a hash, so they differ between databases, as real keys would.
INSERT INTO keys (offer_id, code)
SELECT o.id,
       upper(regexp_replace(
           substr(md5(random()::text), 1, 15),
           '(.{5})(.{5})(.{5})', '\1-\2-\3'))
FROM offers o
CROSS JOIN generate_series(1, 3 + (o.id % 10)::integer);
