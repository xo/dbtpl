DROP DATABASE IF EXISTS :NAME;

DROP LOGIN :NAME;

CREATE DATABASE :NAME;

CREATE LOGIN :NAME
  WITH
    PASSWORD = :'PASS',
    CHECK_POLICY = OFF,
    DEFAULT_DATABASE = :NAME;

-- the user, its schema and its role are made in the new database, which
-- sp_executesql of that database runs in. usql quotes :'SQL' as N'...' for
-- SQL Server, the nvarchar that sp_executesql needs

\set SQL 'CREATE USER ':NAME' FOR LOGIN ':NAME' WITH DEFAULT_SCHEMA=':NAME';'
EXEC :NAME.dbo.sp_executesql :'SQL';

\set SQL 'CREATE SCHEMA ':NAME' AUTHORIZATION ':NAME';'
EXEC :NAME.dbo.sp_executesql :'SQL';

\set SQL 'ALTER ROLE db_owner ADD MEMBER ':NAME';'
EXEC :NAME.dbo.sp_executesql :'SQL';
