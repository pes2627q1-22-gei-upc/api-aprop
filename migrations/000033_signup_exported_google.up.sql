-- Inscripció.exportadaGoogle (US #57). Existing rows stay pending so the first export sends them.
ALTER TABLE SignUp ADD COLUMN IF NOT EXISTS ExportedGoogle boolean NOT NULL DEFAULT false;
