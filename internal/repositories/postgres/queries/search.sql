-- name: SearchEventsWithRelevance :many
SELECT evlst.*, c.name as category FROM (
    SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
    e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
    e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
    e.region, e.address, e.rating, oe.code, ue.creator, ue.state, ue.datecreated,
    (
        CASE WHEN unaccent(e.title) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
               OR unaccent(et.title) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\' THEN 10 ELSE 0 END +
        CASE WHEN unaccent(e.place) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\' THEN 6 ELSE 0 END +
        CASE WHEN unaccent(e.municipality) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\' THEN 5 ELSE 0 END +
        CASE WHEN unaccent(e.description) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
               OR unaccent(et.description) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\' THEN 2 ELSE 0 END
    )::integer AS relevance
    FROM events e
    LEFT JOIN officialevents oe ON e.id = oe.id
    LEFT JOIN unofficialevents ue ON e.id = ue.id
    LEFT JOIN eventtranslations et ON et.event = e.id AND sqlc.arg(lang)::text <> 'ca' AND et.lang = sqlc.arg(lang)::text
    WHERE (ue.id IS NULL OR ue.state = 'Active'::unofficialeventstate)
    AND (e.enddate IS NULL OR e.enddate > now())
    AND (
        unaccent(e.title) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
        OR unaccent(et.title) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
        OR unaccent(e.place) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
        OR unaccent(e.municipality) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
        OR unaccent(e.description) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
        OR unaccent(et.description) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
    )
    ORDER BY relevance DESC, e.startdate ASC NULLS LAST, e.id ASC
    LIMIT $1 OFFSET $2
) evlst
LEFT JOIN eventcategories ec ON evlst.id = ec.event
LEFT JOIN categories c ON ec.category = c.id
ORDER BY evlst.relevance DESC, evlst.startdate ASC NULLS LAST, evlst.id ASC;

-- name: CountSearchEvents :one
SELECT COUNT(*)::bigint
FROM events e
LEFT JOIN unofficialevents ue ON e.id = ue.id
LEFT JOIN eventtranslations et ON et.event = e.id AND sqlc.arg(lang)::text <> 'ca' AND et.lang = sqlc.arg(lang)::text
WHERE (ue.id IS NULL OR ue.state = 'Active'::unofficialeventstate)
AND (e.enddate IS NULL OR e.enddate > now())
AND (
    unaccent(e.title) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
    OR unaccent(et.title) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
    OR unaccent(e.place) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
    OR unaccent(e.municipality) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
    OR unaccent(e.description) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
    OR unaccent(et.description) ILIKE '%' || unaccent(sqlc.arg(query)::text) || '%' ESCAPE '\'
);
