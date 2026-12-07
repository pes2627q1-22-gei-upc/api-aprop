-- Issue #292: preserve start/end times on Events instead of truncating to calendar dates.
ALTER TABLE Events
    ALTER COLUMN StartDate TYPE TIMESTAMPTZ USING StartDate::timestamptz,
    ALTER COLUMN EndDate TYPE TIMESTAMPTZ USING EndDate::timestamptz;
