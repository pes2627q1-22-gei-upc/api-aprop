-- TODO(DP-056): denúncies (US #41 Denunciar, US #44 Consultar denúncia; Taiga #173 i #177).
-- A report (Denúncia) is made by a user (Reporter) against another user (Type User, DenúnciaUsuari) or against an
-- unofficial event (Type Event, DenúnciaEsdeveniment). A moderator resolves it (ResolvedBy, DateResolved).
-- ExOfficio marks the reports that the backend creates already Accepted when a moderator acts without a previous report
-- (proactive moderation), so rules R6 and R7 still hold.
-- Reports go with the reported user or event (ON DELETE CASCADE); the reporter and the moderator become NULL if their
-- account is deleted (RGPD).
CREATE TABLE IF NOT EXISTS Reports (
    ID            Integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    Type          Varchar NOT NULL CHECK (Type IN ('User', 'Event')),
    Reporter      UUID REFERENCES Users(ID) ON DELETE SET NULL,
    ReportedUser  UUID REFERENCES Users(ID) ON DELETE CASCADE,
    ReportedEvent Integer REFERENCES UnofficialEvents(ID) ON DELETE CASCADE,
    Reason        Varchar NOT NULL CHECK (length(btrim(Reason)) > 0),
    State         Varchar NOT NULL DEFAULT 'Pending' CHECK (State IN ('Pending', 'Accepted', 'Rejected')),
    DateCreated   Timestamp NOT NULL DEFAULT now(),
    ResolvedBy    UUID REFERENCES Users(ID) ON DELETE SET NULL,
    DateResolved  Timestamp,
    Resolution    Varchar,
    ExOfficio     Boolean NOT NULL DEFAULT false,
    -- A report targets exactly one user or one unofficial event
    CONSTRAINT reports_target CHECK (
        (Type = 'User' AND ReportedUser IS NOT NULL AND ReportedEvent IS NULL)
        OR (Type = 'Event' AND ReportedEvent IS NOT NULL AND ReportedUser IS NULL)
    ),
    -- R14: nobody reports themselves (reporting an own event is checked by the backend)
    CONSTRAINT reports_no_self_report CHECK (Reporter IS NULL OR ReportedUser IS NULL OR Reporter <> ReportedUser),
    -- R15: only resolved reports have a resolution date, and it is not before the report
    CONSTRAINT reports_resolution CHECK (
        (State = 'Pending') = (DateResolved IS NULL) AND (DateResolved IS NULL OR DateResolved >= DateCreated)
    )
);

-- A user has at most one pending report against the same user or event
CREATE UNIQUE INDEX IF NOT EXISTS reports_pending_user_key ON Reports (Reporter, ReportedUser)
    WHERE State = 'Pending' AND Type = 'User';
CREATE UNIQUE INDEX IF NOT EXISTS reports_pending_event_key ON Reports (Reporter, ReportedEvent)
    WHERE State = 'Pending' AND Type = 'Event';
CREATE INDEX IF NOT EXISTS reports_state_date_idx ON Reports (State, DateCreated DESC);
CREATE INDEX IF NOT EXISTS reports_reporteduser_idx ON Reports (ReportedUser);
CREATE INDEX IF NOT EXISTS reports_reportedevent_idx ON Reports (ReportedEvent);

ALTER TABLE Reports ENABLE ROW LEVEL SECURITY;
