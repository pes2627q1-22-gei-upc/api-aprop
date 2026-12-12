-- #362: index official event codes for upsert/deduplication and remove obsolete
-- duplicate official events sharing the same (code, place, municipality) that have
-- no user-facing references.
-- TODO(DP-067): multi-venue Gencat rows (distinct place/municipality with the same code)
-- are kept in the database for the map and deduplicated in list/feed/search queries.
CREATE INDEX IF NOT EXISTS officialevents_code_idx ON OfficialEvents (Code) WHERE Code IS NOT NULL;

DO $$
DECLARE
    dup_ids integer[];
BEGIN
    WITH candidates AS (
        SELECT
            e.id,
            oe.code,
            COALESCE(e.place, '') AS place_key,
            COALESCE(e.municipality, '') AS municipality_key,
            (
                EXISTS (SELECT 1 FROM SignUp s WHERE s.Event = e.id)
                OR EXISTS (SELECT 1 FROM EventRatings er WHERE er.Event = e.id)
                OR EXISTS (SELECT 1 FROM UserRatings ur WHERE ur.Event = e.id)
                OR EXISTS (SELECT 1 FROM EventMessages em WHERE em.Event = e.id)
                OR EXISTS (SELECT 1 FROM Notifications n WHERE n.Event = e.id)
                OR EXISTS (SELECT 1 FROM PreferenceTestChoices ptc WHERE ptc.Event = e.id)
                OR EXISTS (SELECT 1 FROM PreferenceTestProgress p WHERE p.Event = e.id)
                OR EXISTS (SELECT 1 FROM ChatbotRecommendations cr WHERE cr.Event = e.id)
                OR EXISTS (SELECT 1 FROM UnofficialEvents ue WHERE ue.ID = e.id)
                OR EXISTS (SELECT 1 FROM AstronomicalEvents ae WHERE ae.EventID = e.id)
            ) AS has_refs
        FROM Events e
        JOIN OfficialEvents oe ON oe.id = e.id
        WHERE oe.code IS NOT NULL AND oe.code > 0
    ),
    ranked AS (
        SELECT
            id,
            has_refs,
            ROW_NUMBER() OVER (
                PARTITION BY code, place_key, municipality_key
                -- Keep the row CreateOrReplace will keep updating (lowest id),
                -- preferring any copy that already has user-facing references.
                ORDER BY has_refs DESC, id ASC
            ) AS rn
        FROM candidates
    )
    SELECT COALESCE(array_agg(id), ARRAY[]::integer[])
    INTO dup_ids
    FROM ranked
    WHERE rn > 1 AND NOT has_refs;

    IF array_length(dup_ids, 1) > 0 THEN
        DELETE FROM EventCategories WHERE Event = ANY(dup_ids);
        DELETE FROM OfficialEvents WHERE ID = ANY(dup_ids);
        DELETE FROM Events WHERE ID = ANY(dup_ids);
    END IF;
END $$;
