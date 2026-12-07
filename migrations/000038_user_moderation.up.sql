-- TODO(DP-059): user moderation from the admin webapp (US #338 and #42, Taiga #339 and #175).
-- Desactivat (estatCompte): the moderator deactivates the account with a reason. R6 holds because the deactivation
-- creates an ex officio DenúnciaUsuari already Accepted (or accepts the report it resolves). The unofficial events of the
-- user are withdrawn (R7: creator Desactivat) and marked, so a reactivation can restore their previous state.
INSERT INTO AccountStates (Name) VALUES ('Deactivated') ON CONFLICT (Name) DO NOTHING;
ALTER TABLE Users ADD COLUMN IF NOT EXISTS DeactivatedBy UUID REFERENCES Users(ID) ON DELETE SET NULL;
ALTER TABLE Users ADD COLUMN IF NOT EXISTS DeactivatedAt Timestamp;
ALTER TABLE Users ADD COLUMN IF NOT EXISTS DeactivationReason Varchar;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS WithdrawnByDeactivation Boolean NOT NULL DEFAULT false;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS PreviousState Varchar CHECK (PreviousState IN ('Active', 'Cancelled'));
