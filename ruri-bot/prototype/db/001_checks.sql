CREATE TABLE IF NOT EXISTS checks (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  created_at  timestamptz NOT NULL DEFAULT now(),
  mode        text NOT NULL,                 -- live | offline
  model       text,
  policy_sha  text NOT NULL,
  prompt_sha  text NOT NULL,
  client_hash text NOT NULL,
  doc_count   integer NOT NULL CHECK (doc_count >= 0),
  applicant   text NOT NULL,
  status      text NOT NULL DEFAULT 'started' CHECK (status IN ('started','done','failed')),
  result      jsonb
);
CREATE INDEX IF NOT EXISTS checks_created_at_idx ON checks (created_at);
CREATE INDEX IF NOT EXISTS checks_client_created_idx ON checks (client_hash, created_at);
