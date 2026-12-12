-- name: SearchEventsWithRelevance :many
WITH matched AS (
    SELECT e.id, e.startdate, oe.code,
    (
        CASE WHEN e.title ILIKE '%' || sqlc.arg(query)::text || '%' THEN 10 ELSE 0 END +
        CASE WHEN e.place ILIKE '%' || sqlc.arg(query)::text || '%' THEN 6 ELSE 0 END +
        CASE WHEN e.municipality ILIKE '%' || sqlc.arg(query)::text || '%' THEN 5 ELSE 0 END +
        CASE WHEN e.description ILIKE '%' || sqlc.arg(query)::text || '%' THEN 2 ELSE 0 END
    )::integer AS relevance
    FROM events e
    LEFT JOIN officialevents oe ON e.id = oe.id
    LEFT JOIN unofficialevents ue ON e.id = ue.id
    WHERE (ue.id IS NULL OR ue.state = 'Active'::unofficialeventstate)
    AND (e.enddate IS NULL OR e.enddate > now())
    AND (
        e.title ILIKE '%' || sqlc.arg(query)::text || '%'
        OR e.place ILIKE '%' || sqlc.arg(query)::text || '%'
        OR e.municipality ILIKE '%' || sqlc.arg(query)::text || '%'
        OR e.description ILIKE '%' || sqlc.arg(query)::text || '%'
    )
),
deduped AS (
    SELECT id, startdate, relevance,
    ROW_NUMBER() OVER (
        PARTITION BY code, CASE WHEN code IS NOT NULL AND code > 0 THEN 0 ELSE id END
        ORDER BY relevance DESC, startdate ASC NULLS LAST, id ASC
    ) AS rn
    FROM matched
),
paged AS (
    SELECT id, startdate, relevance
    FROM deduped
    WHERE rn = 1
    ORDER BY relevance DESC, startdate ASC NULLS LAST, id ASC
    LIMIT $1 OFFSET $2
)
SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
e.region, e.address, e.rating, oe.code, ue.creator, ue.state, ue.datecreated,
p.relevance, c.name AS category
FROM paged p
JOIN events e ON e.id = p.id
LEFT JOIN officialevents oe ON e.id = oe.id
LEFT JOIN unofficialevents ue ON e.id = ue.id
LEFT JOIN eventcategories ec ON e.id = ec.event
LEFT JOIN categories c ON ec.category = c.id
ORDER BY p.relevance DESC, p.startdate ASC NULLS LAST, p.id ASC;

-- name: CountSearchEvents :one
SELECT COUNT(DISTINCT
    CASE WHEN oe.code IS NOT NULL AND oe.code > 0 THEN 'code:' || oe.code::text ELSE 'id:' || e.id::text END
)::bigint
FROM events e
LEFT JOIN officialevents oe ON e.id = oe.id
LEFT JOIN unofficialevents ue ON e.id = ue.id
WHERE (ue.id IS NULL OR ue.state = 'Active'::unofficialeventstate)
AND (e.enddate IS NULL OR e.enddate > now())
AND (
    e.title ILIKE '%' || sqlc.arg(query)::text || '%'
    OR e.place ILIKE '%' || sqlc.arg(query)::text || '%'
    OR e.municipality ILIKE '%' || sqlc.arg(query)::text || '%'
    OR e.description ILIKE '%' || sqlc.arg(query)::text || '%'
);
