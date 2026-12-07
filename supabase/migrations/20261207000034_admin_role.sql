-- TODO(DP-055): moderators of the admin webapp (US #332, Taiga #333). Only users with IsAdmin can call /admin/*.
-- There is no endpoint that grants the role: a member of the team with access to the database (Supabase dashboard or
-- SQL editor) designates them, e.g. UPDATE Users SET IsAdmin = true WHERE Email = '<moderator email>';
ALTER TABLE Users ADD COLUMN IF NOT EXISTS IsAdmin Boolean NOT NULL DEFAULT false;
