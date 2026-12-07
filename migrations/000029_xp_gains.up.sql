CREATE TABLE IF NOT EXISTS xp_gains (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    userid UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action TEXT NOT NULL CHECK (btrim(action) <> ''),
    date DATE NOT NULL DEFAULT CURRENT_DATE,
    points INTEGER NOT NULL CHECK (points > 0),
    -- No FK to events: XP is never removed, so deleting an event must not lower a user's level.
    entity_id INTEGER
);

CREATE UNIQUE INDEX IF NOT EXISTS xp_gains_user_action_date_key ON xp_gains (userid, action, date) WHERE entity_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS xp_gains_user_action_entity_key ON xp_gains (userid, action, entity_id) WHERE entity_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS xp_gains_interest_test_once_key ON xp_gains (userid, action) WHERE action = 'interest_test_completed' AND entity_id IS NULL;

CREATE INDEX IF NOT EXISTS xp_gains_user_date_idx ON xp_gains (userid, date DESC, id DESC);
ALTER TABLE xp_gains ENABLE ROW LEVEL SECURITY;

-- DP-051 (resolta): points and thresholds confirmed on 2026-12-03.
INSERT INTO levels (name, experiencerequired)
SELECT seed.name, seed.experiencerequired
FROM (VALUES
    ('Curiós/a', 0),
    ('Explorador/a', 100),
    ('Aventurer/a cultural', 340),
    ('Descobridor/a cultural', 500),
    ('Ambaixador/a cultural', 1000)
) AS seed(name, experiencerequired)
ON CONFLICT (experiencerequired) DO NOTHING;

INSERT INTO userlevels (userid, level)
SELECT u.id, (SELECT l.id FROM levels l ORDER BY l.experiencerequired ASC LIMIT 1)
FROM users u
ON CONFLICT (userid) DO NOTHING;

UPDATE users u SET experience = COALESCE((SELECT SUM(xp.points)::integer FROM xp_gains xp WHERE xp.userid = u.id), 0), level = ul.level
FROM userlevels ul WHERE ul.userid = u.id;
