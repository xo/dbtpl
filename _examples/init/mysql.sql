DROP USER IF EXISTS :NAME;

DROP DATABASE IF EXISTS :NAME;

CREATE DATABASE :NAME;

CREATE USER :NAME@'%' IDENTIFIED BY :'PASS';

GRANT ALL PRIVILEGES ON :NAME.* TO :'NAME'@'%';

FLUSH PRIVILEGES;

-- a user without SUPER can create a function while the binary log is on
SET GLOBAL log_bin_trust_function_creators = 1;
