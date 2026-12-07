DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'events'
          AND column_name = 'startdate' AND data_type = 'date'
    ) THEN
        ALTER TABLE Events
            ALTER COLUMN StartDate TYPE TIMESTAMPTZ USING (StartDate::timestamp AT TIME ZONE 'UTC'),
            ALTER COLUMN EndDate TYPE TIMESTAMPTZ USING (EndDate::timestamp AT TIME ZONE 'UTC');
    END IF;
END $$;
