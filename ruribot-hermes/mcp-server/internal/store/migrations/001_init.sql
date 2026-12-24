CREATE TABLE core_customers (customer_id text PRIMARY KEY, full_name text NOT NULL, birth_date text NOT NULL,
  address text NOT NULL, member_since text NOT NULL);
CREATE TABLE core_loans (loan_id text PRIMARY KEY, customer_id text NOT NULL, product text NOT NULL,
  amount_php text NOT NULL, released text NOT NULL, due text NOT NULL, status text NOT NULL);
CREATE TABLE core_import (id bigserial PRIMARY KEY, as_of timestamptz NOT NULL, customers int NOT NULL, loans int NOT NULL);
CREATE TABLE consents (id bigserial PRIMARY KEY, tg_user_id bigint NOT NULL, version text NOT NULL,
  at timestamptz NOT NULL DEFAULT now(), UNIQUE (tg_user_id, version));
CREATE SEQUENCE case_no_seq;
CREATE TABLE cases (id bigserial PRIMARY KEY, case_no text UNIQUE NOT NULL, product text NOT NULL, applicant text NOT NULL,
  tg_user_id bigint NOT NULL, lang text NOT NULL CHECK (lang IN ('tl','en')),
  status text NOT NULL DEFAULT 'collecting'
    CHECK (status IN ('collecting','in_review','more_info','approved','declined','withdrawn')),
  manila_date date NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
  submitted_at timestamptz, decided_at timestamptz);
CREATE UNIQUE INDEX cases_one_open_per_user ON cases (tg_user_id) WHERE status IN ('collecting','in_review','more_info');
CREATE INDEX cases_manila_date ON cases (manila_date);
CREATE TABLE documents (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id), file_label text NOT NULL,
  raw jsonb NOT NULL, fields jsonb NOT NULL, source text NOT NULL, reader_model text NOT NULL DEFAULT '',
  prompt_sha256 text NOT NULL DEFAULT '', file_sha256 text NOT NULL, media_type text NOT NULL, size_bytes int NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE (case_id, file_label));
CREATE TABLE document_files (document_id bigint PRIMARY KEY REFERENCES documents(id), bytes bytea NOT NULL);
CREATE TABLE packets (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id), version int NOT NULL,
  markdown text NOT NULL, sha256 text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), UNIQUE (case_id, version));
CREATE TABLE decisions (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id),
  decision text NOT NULL CHECK (decision IN ('approve','decline','more_info')),
  teller_tg_id bigint NOT NULL, teller_name text NOT NULL, reason text NOT NULL DEFAULT '',
  requested_items jsonb NOT NULL DEFAULT '[]', packet_version int NOT NULL, packet_sha256 text NOT NULL,
  init_data_hash text NOT NULL, at timestamptz NOT NULL DEFAULT now());
CREATE TABLE timeline (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id),
  at timestamptz NOT NULL DEFAULT now(), step text NOT NULL, actor text NOT NULL, detail jsonb NOT NULL DEFAULT '{}');
CREATE TABLE audit (id bigserial PRIMARY KEY, at timestamptz NOT NULL DEFAULT now(),
  endpoint text NOT NULL CHECK (endpoint IN ('customer','teller','miniapp','system')),
  tool text NOT NULL, actor text NOT NULL, case_no text, args jsonb NOT NULL, ok boolean NOT NULL,
  error text NOT NULL DEFAULT '', result jsonb);
CREATE TABLE notifications (id bigserial PRIMARY KEY, case_id bigint NOT NULL REFERENCES cases(id),
  bot text NOT NULL CHECK (bot IN ('customer','teller')), chat_id bigint NOT NULL, kind text NOT NULL, body text NOT NULL,
  status text NOT NULL CHECK (status IN ('sent','failed','logged')), error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now());
