-- Issue #356: normalize unaccented Talaia category names and clear non-municipality
-- Gencat placeholders ("agenda:ubicacions/fora-de-catalunya/...") so the importer
-- backfills the real locality name.
DO $$
DECLARE
    pair RECORD;
    old_id INTEGER;
    new_id INTEGER;
BEGIN
    FOR pair IN
        SELECT * FROM (VALUES
            ('talaia:ambits/astronomic', 'talaia:ambits/astronòmic'),
            ('talaia:categories/conjuncio', 'talaia:categories/conjunció'),
            ('talaia:categories/ocultacio', 'talaia:categories/ocultació')
        ) AS t(old_name, new_name)
    LOOP
        SELECT id INTO old_id FROM categories WHERE name = pair.old_name;
        IF old_id IS NULL THEN
            CONTINUE;
        END IF;

        SELECT id INTO new_id FROM categories WHERE name = pair.new_name;
        IF new_id IS NULL THEN
            UPDATE categories SET name = pair.new_name WHERE id = old_id;
        ELSE
            INSERT INTO eventcategories (event, category)
            SELECT event, new_id FROM eventcategories WHERE category = old_id
            ON CONFLICT (event, category) DO NOTHING;
            DELETE FROM eventcategories WHERE category = old_id;

            INSERT INTO userpreferences (userid, category, weight)
            SELECT userid, new_id, weight FROM userpreferences WHERE category = old_id
            ON CONFLICT (userid, category) DO NOTHING;
            DELETE FROM userpreferences WHERE category = old_id;

            DELETE FROM categories WHERE id = old_id;
        END IF;
    END LOOP;
END $$;

UPDATE events
SET municipality = NULL
WHERE LOWER(municipality) LIKE 'agenda:ubicacions/fora-de-catalunya%';
