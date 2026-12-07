ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS PreviousState;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS WithdrawnByDeactivation;
ALTER TABLE Users DROP COLUMN IF EXISTS DeactivationReason;
ALTER TABLE Users DROP COLUMN IF EXISTS DeactivatedAt;
ALTER TABLE Users DROP COLUMN IF EXISTS DeactivatedBy;
-- Deactivated users go back to Active before the state is removed
UPDATE Users SET AccountState = (SELECT ID FROM AccountStates WHERE Name = 'Active')
WHERE AccountState = (SELECT ID FROM AccountStates WHERE Name = 'Deactivated');
DELETE FROM AccountStates WHERE Name = 'Deactivated';
