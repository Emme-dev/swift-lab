-- Runs once, when the database is created. See docs/DATABASE.md section 3.
-- Tables, and the rights on them, come from each service's migrations.
\set ON_ERROR_STOP on
\getenv core_owner_password DB_CORE_OWNER_PASSWORD
\getenv core_password DB_CORE_PASSWORD
\getenv intelligence_owner_password DB_INTELLIGENCE_OWNER_PASSWORD
\getenv intelligence_password DB_INTELLIGENCE_PASSWORD
\getenv payments_owner_password DB_PAYMENTS_OWNER_PASSWORD
\getenv payments_password DB_PAYMENTS_PASSWORD

-- A failing statement must not write a password to the server log.
SET log_min_error_statement = panic;

-- An owner user runs migrations. The other one runs the service and owns nothing.
CREATE ROLE swiftlab_core_owner LOGIN PASSWORD :'core_owner_password';
CREATE ROLE swiftlab_core LOGIN PASSWORD :'core_password';
CREATE ROLE swiftlab_intelligence_owner LOGIN PASSWORD :'intelligence_owner_password';
CREATE ROLE swiftlab_intelligence LOGIN PASSWORD :'intelligence_password';
CREATE ROLE swiftlab_payments_owner LOGIN PASSWORD :'payments_owner_password';
CREATE ROLE swiftlab_payments LOGIN PASSWORD :'payments_password';

-- For work that spans tenants (section 4.3). None of them can sign in, and none has any right yet.
-- A dispatch user may only run the functions that find waiting work. A finder user owns those
-- functions, so that neither the service nor its migration user can see across tenants.
CREATE ROLE swiftlab_core_dispatch NOLOGIN;
CREATE ROLE swiftlab_core_finder NOLOGIN;
CREATE ROLE swiftlab_payments_dispatch NOLOGIN;
CREATE ROLE swiftlab_payments_finder NOLOGIN;
CREATE ROLE swiftlab_purge NOLOGIN;

-- The service must switch to the dispatch user on purpose, and gets none of its rights otherwise.
GRANT swiftlab_core_dispatch TO swiftlab_core WITH INHERIT FALSE, SET TRUE;
GRANT swiftlab_payments_dispatch TO swiftlab_payments WITH INHERIT FALSE, SET TRUE;
-- Migrations need this to hand a function to its finder user.
GRANT swiftlab_core_finder TO swiftlab_core_owner WITH INHERIT FALSE, SET TRUE;
GRANT swiftlab_payments_finder TO swiftlab_payments_owner WITH INHERIT FALSE, SET TRUE;

REVOKE ALL ON DATABASE swiftlab FROM PUBLIC;
GRANT CONNECT ON DATABASE swiftlab TO
  swiftlab_core_owner, swiftlab_core,
  swiftlab_intelligence_owner, swiftlab_intelligence,
  swiftlab_payments_owner, swiftlab_payments;

CREATE SCHEMA core AUTHORIZATION swiftlab_core_owner;
CREATE SCHEMA events AUTHORIZATION swiftlab_core_owner;
CREATE SCHEMA intel AUTHORIZATION swiftlab_intelligence_owner;
CREATE SCHEMA analytics AUTHORIZATION swiftlab_intelligence_owner;
CREATE SCHEMA payments AUTHORIZATION swiftlab_payments_owner;

GRANT USAGE ON SCHEMA core, events TO swiftlab_core;
GRANT USAGE ON SCHEMA intel, analytics TO swiftlab_intelligence;
GRANT USAGE ON SCHEMA payments TO swiftlab_payments;

-- PostgreSQL lets everyone run a new function. Here each migration names who may.
ALTER DEFAULT PRIVILEGES FOR ROLE
  swiftlab_core_owner, swiftlab_intelligence_owner, swiftlab_payments_owner,
  swiftlab_core_finder, swiftlab_payments_finder
  REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;

-- Search vectors are used by intelligence only.
CREATE EXTENSION IF NOT EXISTS vector;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO swiftlab_intelligence_owner, swiftlab_intelligence;
