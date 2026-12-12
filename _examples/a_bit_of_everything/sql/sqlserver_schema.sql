-- table with manual primary key
-- generate insert only (no update, save, upsert, delete)
CREATE TABLE a_manual_table (
  a_text NVARCHAR(255)
);

-- table with auto increment
CREATE TABLE a_sequence (
  a_seq INTEGER IDENTITY(1, 1),
  CONSTRAINT a_sequence_pkey PRIMARY KEY (a_seq)
);

CREATE TABLE a_sequence_multi (
  a_seq INTEGER IDENTITY(1, 1),
  a_text NVARCHAR(255),
  CONSTRAINT a_sequence_multi_pkey PRIMARY KEY (a_seq)
);

-- table with primary key
CREATE TABLE a_primary (
  a_key INTEGER CONSTRAINT a_primary_pkey PRIMARY KEY
);

CREATE TABLE a_primary_multi (
  a_key INTEGER CONSTRAINT a_primary_multi_pkey PRIMARY KEY,
  a_text NVARCHAR(255)
);

-- table with composite primary key
CREATE TABLE a_primary_composite (
  a_key1 INTEGER,
  a_key2 INTEGER,
  CONSTRAINT a_primary_composite_pkey PRIMARY KEY (a_key1, a_key2)
);

-- table with foreign key
CREATE TABLE a_foreign_key (
  a_key INTEGER CONSTRAINT a_key_fkey REFERENCES a_primary (a_key)
);

-- table with composite foreign key
CREATE TABLE a_foreign_key_composite (
  a_key1 INTEGER,
  a_key2 INTEGER,
  CONSTRAINT a_foreign_key_composite_fkey FOREIGN KEY(a_key1, a_key2) REFERENCES a_primary_composite (a_key1, a_key2)
);

-- table with index
CREATE TABLE a_index (
  a_key INTEGER
);

CREATE INDEX a_index_idx ON a_index (a_key);

-- table with composite index
CREATE TABLE a_index_composite (
  a_key1 INTEGER,
  a_key2 INTEGER
);

CREATE INDEX a_index_composite_idx ON a_index_composite (a_key1, a_key2);

-- table with unique index
CREATE TABLE a_unique_index (
  a_key INTEGER CONSTRAINT a_unique_index_idx UNIQUE
);

-- table with composite unique index
CREATE TABLE a_unique_index_composite (
  a_key1 INTEGER,
  a_key2 INTEGER,
  CONSTRAINT a_unique_index_composite_idx UNIQUE (a_key1, a_key2)
);

/*

bigint
binary
bit
char
date
datetime
datetime2
datetimeoffset
decimal
float
geography
geometry
hierarchyid
image
int
json
money
nchar
ntext
numeric
nvarchar
real
rowversion
smalldatetime
smallint
smallmoney
sql_variant
sysname
text
time
tinyint
uniqueidentifier
varbinary
varchar
vector
xml

*/

-- table with all field types and all nullable field types
CREATE TABLE a_bit_of_everything (
  a_bigint BIGINT NOT NULL,
  a_bigint_nullable BIGINT,
  a_binary BINARY NOT NULL,
  a_binary_nullable BINARY,
  a_bit BIT NOT NULL,
  a_bit_nullable BIT,
  a_char CHAR NOT NULL,
  a_char_nullable CHAR,
  a_date DATE NOT NULL,
  a_date_nullable DATE,
  a_datetime DATETIME NOT NULL,
  a_datetime_nullable DATETIME,
  a_datetime2 DATETIME2 NOT NULL,
  a_datetime2_nullable DATETIME2,
  a_datetimeoffset DATETIMEOFFSET NOT NULL,
  a_datetimeoffset_nullable DATETIMEOFFSET,
  a_decimal DECIMAL NOT NULL,
  a_decimal_nullable DECIMAL,
  a_float FLOAT NOT NULL,
  a_float_nullable FLOAT,
  a_geography GEOGRAPHY NOT NULL,
  a_geography_nullable GEOGRAPHY,
  a_geometry GEOMETRY NOT NULL,
  a_geometry_nullable GEOMETRY,
  a_hierarchyid HIERARCHYID NOT NULL,
  a_hierarchyid_nullable HIERARCHYID,
  a_image IMAGE NOT NULL,
  a_image_nullable IMAGE,
  a_int INT NOT NULL,
  a_int_nullable INT,
  a_json JSON NOT NULL,
  a_json_nullable JSON,
  a_money MONEY NOT NULL,
  a_money_nullable MONEY,
  a_nchar NCHAR NOT NULL,
  a_nchar_nullable NCHAR,
  a_ntext NTEXT NOT NULL,
  a_ntext_nullable NTEXT,
  a_numeric NUMERIC NOT NULL,
  a_numeric_nullable NUMERIC,
  a_nvarchar NVARCHAR NOT NULL,
  a_nvarchar_nullable NVARCHAR,
  a_real REAL NOT NULL,
  a_real_nullable REAL,
  a_rowversion ROWVERSION NOT NULL,
  a_smalldatetime SMALLDATETIME NOT NULL,
  a_smalldatetime_nullable SMALLDATETIME,
  a_smallint SMALLINT NOT NULL,
  a_smallint_nullable SMALLINT,
  a_smallmoney SMALLMONEY NOT NULL,
  a_smallmoney_nullable SMALLMONEY,
  a_sql_variant SQL_VARIANT NOT NULL,
  a_sql_variant_nullable SQL_VARIANT,
  a_sysname SYSNAME DEFAULT N'name' NOT NULL,
  a_text TEXT NOT NULL,
  a_text_nullable TEXT,
  a_time TIME NOT NULL,
  a_time_nullable TIME,
  a_tinyint TINYINT NOT NULL,
  a_tinyint_nullable TINYINT,
  a_uniqueidentifier UNIQUEIDENTIFIER NOT NULL,
  a_uniqueidentifier_nullable UNIQUEIDENTIFIER,
  a_varbinary VARBINARY NOT NULL,
  a_varbinary_nullable VARBINARY,
  a_varchar VARCHAR NOT NULL,
  a_varchar_nullable VARCHAR,
  a_vector VECTOR(3) NOT NULL,
  a_vector_nullable VECTOR(3),
  a_xml XML NOT NULL,
  a_xml_nullable XML
);

-- views
CREATE VIEW a_view_of_everything AS
  SELECT * FROM a_bit_of_everything;

CREATE VIEW a_view_of_everything_some AS
  SELECT a_bit, a_text FROM a_bit_of_everything;

-- procs
CREATE PROCEDURE a_0_in_0_out AS
BEGIN
  INSERT INTO a_manual_table (a_text) values ('')\;
END;

CREATE PROCEDURE a_0_in_1_out(@a_return INTEGER OUTPUT) AS
BEGIN
  SET @a_return = '10'\;
END;

CREATE PROCEDURE a_1_in_0_out (@a_param INTEGER) AS
BEGIN
  INSERT INTO a_manual_table (a_text) values ('')\;
END;

CREATE PROCEDURE a_1_in_1_out(@a_param INTEGER, @a_return INTEGER OUTPUT) AS
BEGIN
  SET @a_return = @a_param\;
END;

CREATE PROCEDURE a_2_in_2_out(@param_one INTEGER, @param_two INTEGER, @return_one INTEGER OUTPUT, @return_two INTEGER OUTPUT) AS
BEGIN
  SET @return_one = @param_one\;
  SET @return_two = @param_two\;
END;

CREATE FUNCTION a_func_0_in() RETURNS INTEGER AS
BEGIN
  RETURN 10\;
END;

CREATE FUNCTION a_func_1_in(@a_param INTEGER) RETURNS INTEGER AS
BEGIN
  RETURN @a_param\;
END;

CREATE FUNCTION a_func_2_in(@param_one INTEGER, @param_two INTEGER) RETURNS INTEGER
BEGIN
  RETURN @param_one + @param_two\;
END;
