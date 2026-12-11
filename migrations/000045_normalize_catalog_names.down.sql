-- Revert Issue #356 Talaia category accent renames.
DO $$
DECLARE
    pair RECORD;
    old_id INTEGER;
    new_id INTEGER;
BEGIN
    FOR pair IN
        SELECT * FROM (VALUES
            ('talaia:ambits/astronòmic', 'talaia:ambits/astronomic'),
            ('talaia:categories/conjunció', 'talaia:categories/conjuncio'),
            ('talaia:categories/ocultació', 'talaia:categories/ocultacio')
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
