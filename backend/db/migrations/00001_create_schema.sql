-- +goose Up
CREATE TYPE user_role AS ENUM ('admin', 'employee');
CREATE TYPE position_level AS ENUM ('junior', 'pleno', 'senior', 'specialist');

CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL UNIQUE CONSTRAINT users_email_is_lowercase CHECK (email = lower(email)),
    password_hash text,
    role user_role NOT NULL DEFAULT 'employee',
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE departments (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE
);

CREATE TABLE positions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title text NOT NULL,
    level position_level NOT NULL,
    base_salary_cents bigint NOT NULL CONSTRAINT positions_salary_not_negative CHECK (base_salary_cents >= 0),
    UNIQUE (title, level)
);

CREATE TABLE teams (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    department_id bigint NOT NULL REFERENCES departments (id) ON DELETE RESTRICT,
    leader_id bigint,
    name text NOT NULL,
    UNIQUE (department_id, name)
);

CREATE TABLE employees (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id) ON DELETE RESTRICT,
    team_id bigint REFERENCES teams (id) ON DELETE SET NULL,
    position_id bigint NOT NULL REFERENCES positions (id) ON DELETE RESTRICT,
    manager_id bigint REFERENCES employees (id) ON DELETE SET NULL,
    full_name text NOT NULL,
    hire_date date NOT NULL,
    study_area text NOT NULL DEFAULT '',
    specialization text NOT NULL DEFAULT '',
    is_active boolean NOT NULL DEFAULT true,
    CONSTRAINT employee_is_not_own_manager CHECK (manager_id IS DISTINCT FROM id)
);

ALTER TABLE teams
    ADD CONSTRAINT teams_leader_id_fkey FOREIGN KEY (leader_id) REFERENCES employees (id) ON DELETE SET NULL;

CREATE TABLE performance_reviews (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint NOT NULL REFERENCES employees (id) ON DELETE RESTRICT,
    reviewer_id bigint NOT NULL REFERENCES employees (id) ON DELETE RESTRICT,
    review_date date NOT NULL,
    score smallint NOT NULL CONSTRAINT review_score_between_1_and_5 CHECK (score BETWEEN 1 AND 5),
    deliveries text NOT NULL,
    strengths text NOT NULL DEFAULT '',
    improvements text NOT NULL DEFAULT ''
);

CREATE TABLE promotions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_id bigint NOT NULL REFERENCES employees (id) ON DELETE RESTRICT,
    old_position_id bigint NOT NULL REFERENCES positions (id) ON DELETE RESTRICT,
    new_position_id bigint NOT NULL REFERENCES positions (id) ON DELETE RESTRICT,
    effective_date date NOT NULL,
    justification text NOT NULL DEFAULT '',
    CONSTRAINT promotion_changes_position CHECK (old_position_id <> new_position_id)
);

CREATE INDEX teams_leader_id_idx ON teams (leader_id);
CREATE INDEX employees_team_id_idx ON employees (team_id);
CREATE INDEX employees_position_id_idx ON employees (position_id);
CREATE INDEX employees_manager_id_idx ON employees (manager_id);
CREATE INDEX performance_reviews_employee_date_idx ON performance_reviews (employee_id, review_date DESC);
CREATE INDEX performance_reviews_reviewer_id_idx ON performance_reviews (reviewer_id);
CREATE INDEX promotions_employee_id_idx ON promotions (employee_id);

-- +goose Down
DROP TABLE promotions;
DROP TABLE performance_reviews;
ALTER TABLE teams DROP CONSTRAINT teams_leader_id_fkey;
DROP TABLE employees;
DROP TABLE teams;
DROP TABLE positions;
DROP TABLE departments;
DROP TABLE users;
DROP TYPE position_level;
DROP TYPE user_role;
