-- Revert Issue #356 Talaia category accent renames.
UPDATE categories AS c
SET name = r.old_name
FROM (VALUES
    ('talaia:ambits/astronòmic', 'talaia:ambits/astronomic'),
    ('talaia:categories/conjunció', 'talaia:categories/conjuncio'),
    ('talaia:categories/ocultació', 'talaia:categories/ocultacio')
) AS r(new_name, old_name)
WHERE c.name = r.new_name
  AND NOT EXISTS (
      SELECT 1 FROM categories existing WHERE existing.name = r.old_name
  );
