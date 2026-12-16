-- Keep the lock on the project database until this psql session exits.
SELECT pg_advisory_lock(hashtextextended('supabase_operator.bootstrap', 0));
CREATE SCHEMA IF NOT EXISTS supabase_operator;
CREATE TABLE IF NOT EXISTS supabase_operator.bootstrap (
  singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
  completed_at timestamptz NOT NULL DEFAULT now()
);

-- Older operators recorded every Migration, including user-provided SQL.
-- Only the initial Project batches prove that bootstrap completed.
DO $legacy$
BEGIN
  IF EXISTS (SELECT FROM supabase_operator.bootstrap)
     OR to_regclass('supabase_operator._operator_migrations') IS NULL THEN
    RETURN;
  END IF;

  -- SHA-256 of the original SQL files in Project order, each followed by NUL MIGRATION NUL.
  INSERT INTO supabase_operator.bootstrap (completed_at)
  SELECT applied_at
  FROM supabase_operator._operator_migrations
  WHERE hash IN (
    '54de2a0e1fbba2d8de0b3f5dab48b150633d0055dab05472ddb4803a6dadfc47', -- 0.1.0–0.1.3
    'f9914baa14d900790734aabf4e1ab0db25032bf3a9ea9c7862da8b1375fa9f61'  -- 0.8.3–0.8.6
  )
  ORDER BY applied_at
  LIMIT 1;
END
$legacy$;

SELECT EXISTS (SELECT FROM supabase_operator.bootstrap) AS completed \gset
\if :completed
  \echo 'Database bootstrap already completed'
  \quit
\endif

-- The original scripts interpolate POSTGRES_USER as a SQL identifier.
SELECT quote_ident(current_user) AS owner_name \gset
\setenv POSTGRES_USER :owner_name

SELECT NOT EXISTS (SELECT FROM pg_database WHERE datname = '_supabase') AS create_db \gset
\if :create_db
  \ir supabase.sql
\endif
\ir realtime.sql

-- Both scripts reconnect. Keep the lock and the project database on this session.
\! psql -X -v ON_ERROR_STOP=1 -f logs.sql -f pooler.sql
\if :SHELL_ERROR
  DO $$ BEGIN RAISE EXCEPTION 'Could not initialize the internal database'; END $$;
\endif

-- webhooks.sql commits its own transaction. A retry may follow that commit
-- before the operator recorded completion.
SELECT to_regclass('supabase_functions.migrations') IS NOT NULL AS has_migrations \gset
\if :has_migrations
  SELECT NOT EXISTS (
    SELECT FROM supabase_functions.migrations WHERE version = '20210809183423_update_grants'
  ) AS install_webhooks \gset
\else
  \set install_webhooks true
\endif
\if :install_webhooks
  \ir webhooks.sql
\endif

-- Apply the API role defaults atomically with bootstrap completion.
BEGIN;
\ir privileges.sql
INSERT INTO supabase_operator.bootstrap DEFAULT VALUES;
COMMIT;
