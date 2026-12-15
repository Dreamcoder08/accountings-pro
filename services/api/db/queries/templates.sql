-- name: ListTemplates :many
SELECT id, title, description, category, tier, format, created_at
FROM accounting_templates
ORDER BY created_at DESC;

-- name: ListTemplatesByCategory :many
SELECT id, title, description, category, tier, format, created_at
FROM accounting_templates
WHERE category = $1
ORDER BY created_at DESC;

-- name: CreateTemplate :one
INSERT INTO accounting_templates (id, title, description, category, tier, format, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, title, description, category, tier, format, created_at;
