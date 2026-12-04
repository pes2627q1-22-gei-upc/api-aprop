-- Active profile badge selected by the user (Taiga #217, US #67).
-- Nullable: NULL means no badge is displayed.
-- Stores the position-based level number (1..5), not levels.id. No FK: level ids are not 1..5.
-- DP-054 (resolta): levels never drop (XP is never removed), so a selected badge stays valid.
ALTER TABLE Users ADD COLUMN IF NOT EXISTS ActiveBadge Integer CHECK (ActiveBadge BETWEEN 1 AND 5);
