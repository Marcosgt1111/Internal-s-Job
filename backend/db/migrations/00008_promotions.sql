-- +goose Up
-- Cada promoção nova guarda quem a registrou e as remunerações da época: a remuneração do cargo
-- muda sem histórico. As promoções antigas ficam como estão, sem esses dados (NOT VALID).
ALTER TABLE promotions
    ADD COLUMN promoted_by_user_id bigint REFERENCES users (id) ON DELETE RESTRICT,
    ADD COLUMN old_salary_cents bigint,
    ADD COLUMN new_salary_cents bigint,
    ADD CONSTRAINT promotions_record_is_complete CHECK (
        promoted_by_user_id IS NOT NULL
        AND old_salary_cents IS NOT NULL
        AND new_salary_cents IS NOT NULL
        AND old_salary_cents >= 0
        AND new_salary_cents >= old_salary_cents
        AND btrim(justification) <> ''
    ) NOT VALID;
CREATE INDEX promotions_promoted_by_user_id_idx ON promotions (promoted_by_user_id);

-- Ninguém promove a si mesmo, e ninguém desce de nível. As regras cruzam tabelas: gatilho.
-- A ordem do tipo position_level é a da carreira.
-- +goose StatementBegin
CREATE FUNCTION check_promotion() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM employees WHERE id = NEW.employee_id AND user_id = NEW.promoted_by_user_id
    ) THEN
        RAISE EXCEPTION 'ninguém promove a si mesmo'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'promotion_is_not_self_promotion';
    END IF;
    IF (SELECT level FROM positions WHERE id = NEW.new_position_id)
        < (SELECT level FROM positions WHERE id = NEW.old_position_id) THEN
        RAISE EXCEPTION 'a promoção não desce de nível'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'promotion_does_not_lower_level';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER promotions_check BEFORE INSERT ON promotions
    FOR EACH ROW EXECUTE FUNCTION check_promotion();

-- Uma promoção registrada por engano é anulada, não apagada: a anulação fica guardada ao lado.
CREATE TABLE promotion_cancellations (
    promotion_id bigint PRIMARY KEY REFERENCES promotions (id) ON DELETE RESTRICT,
    cancelled_by_user_id bigint NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    reason text NOT NULL CONSTRAINT promotion_cancellations_reason_not_blank CHECK (btrim(reason) <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX promotion_cancellations_cancelled_by_idx ON promotion_cancellations (cancelled_by_user_id);

-- As promoções que valem. security_invoker: quem consulta a visão usa as próprias permissões, e
-- não as do dono. Sem isso, a visão permitiria alterar promoções.
CREATE VIEW active_promotions WITH (security_invoker = true) AS
SELECT p.id, p.employee_id, p.old_position_id, p.new_position_id, p.effective_date, p.justification,
    p.created_at, p.promoted_by_user_id, p.old_salary_cents, p.new_salary_cents
FROM promotions p
WHERE NOT EXISTS (SELECT 1 FROM promotion_cancellations c WHERE c.promotion_id = p.id);

-- A aplicação só lê e insere: o histórico de promoções não é alterado nem apagado.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        GRANT SELECT, INSERT ON promotions, promotion_cancellations TO ijs_app;
        GRANT SELECT ON active_promotions TO ijs_app;
        REVOKE UPDATE, DELETE, TRUNCATE ON promotions, promotion_cancellations FROM ijs_app;
        REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON active_promotions FROM ijs_app;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        GRANT UPDATE, DELETE ON promotions TO ijs_app;
    END IF;
END
$$;
-- +goose StatementEnd
DROP VIEW active_promotions;
DROP TABLE promotion_cancellations;
DROP TRIGGER promotions_check ON promotions;
DROP FUNCTION check_promotion();
ALTER TABLE promotions
    DROP CONSTRAINT promotions_record_is_complete,
    DROP COLUMN new_salary_cents,
    DROP COLUMN old_salary_cents,
    DROP COLUMN promoted_by_user_id;
