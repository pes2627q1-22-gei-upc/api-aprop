ALTER TABLE Events
    ALTER COLUMN StartDate TYPE DATE USING StartDate::date,
    ALTER COLUMN EndDate TYPE DATE USING EndDate::date;
