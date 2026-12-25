-- Only this fixed setup script runs with administrative privileges on the target.
\set loader_password `sed -n '2s/.*://p' "$PGPASSFILE"`
\set reader_password `sed -n '3s/.*://p' "$PGPASSFILE"`
CREATE ROLE rv_loader LOGIN PASSWORD :'loader_password';
CREATE ROLE rv_reader LOGIN PASSWORD :'reader_password';
ALTER ROLE rv_reader SET default_transaction_read_only = on;
GRANT pg_read_all_data TO rv_reader;
CREATE DATABASE drill;
REVOKE ALL ON DATABASE drill FROM PUBLIC;
GRANT CONNECT, CREATE ON DATABASE drill TO rv_loader;
GRANT CONNECT ON DATABASE drill TO rv_reader;
\connect drill
GRANT CREATE ON SCHEMA public TO rv_loader;
