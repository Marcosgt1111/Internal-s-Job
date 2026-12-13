-- +goose Up
-- Feedback salvo não é apagado pela aplicação, e a correção só alcança os campos do formulário:
-- quem foi avaliado, quem avaliou e quando foi registrado não mudam.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        REVOKE UPDATE, DELETE, TRUNCATE ON performance_reviews FROM ijs_app;
        GRANT UPDATE (review_date, score, deliveries, strengths, improvements)
            ON performance_reviews TO ijs_app;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        GRANT UPDATE, DELETE ON performance_reviews TO ijs_app;
    END IF;
END
$$;
-- +goose StatementEnd
