---
title: Dump a database
description: Write a database as a usql script with \dump or --dump, choose what goes into it, and write it for another database.
sidebar:
  order: 15
---

`\dump` writes a database as a usql script. The script holds the schema and the rows. When usql runs the script, it makes the database again. A dump can also be for another database, such as a SQLite file that you load into DuckDB.

::cast[Dump the schema of one table, write a dump of a SQLite file for DuckDB, load it into a new DuckDB file, and query it.]{name="dump"}

The examples on this page read the files of the recording, which you can download below it. The output of each example is below it.

## Write a dump

`\dump` with no parameter writes the dump of the open database to the output. To write it to a file, give the name of the file. `\!` runs a command in the shell, here to show the start of the file:

```sql
\dump copy.sql
\! head -n 12 copy.sql
```

```output
--
-- usql dump
--
-- Dumped by usql 0.22.2
-- Source dialect: sqlite3
-- Source version: SQLite 3.55.0
-- Target dialect: sqlite3
--

\uset on_error_stop on
\restrict sWdgCnADPgd6bhzFBskOgABLZfYjCXsC
```

usql writes a file whole or not at all, and only its owner can read it.

To send it to a command, put `|` before the command:

```sql
\dump |gzip > copy.sql.gz
\! gzip -dc copy.sql.gz | wc -l
```

```output
39
```

## Dump from the command line

`-D` (`--dump`) writes the same dump from the shell, then exits. It writes to the standard output, or to the file of `-o`:

```sh
usql -D shop.db > copy.sql
usql -D -o copy.sql shop.db
```

The options of `\dump` are long options of the command line, with two dashes, such as `--schema-only`, `--table` and `--target`:

```sh
usql -D --schema-only --table 'prod%' shop.db
```

```output
--
-- usql dump
--
-- Dumped by usql 0.22.2
-- Source dialect: sqlite3
-- Source version: SQLite 3.55.0
-- Target dialect: sqlite3
-- Contents: schema only
--

\uset on_error_stop on
\restrict gqjhGFwbq8RDZW9o6gDt7C9hEFW2d045

-- Name: main.products; Type: table; Stage: pre
CREATE TABLE products (id integer primary key, name text not null, price numeric(8,2) not null);

\unrestrict gqjhGFwbq8RDZW9o6gDt7C9hEFW2d045
```

`--dump` runs no `init.sql`, as `pg_dump` reads no `.psqlrc`. At a terminal, usql writes no banner into the dump.

## Load a dump

A dump is a usql script. Run it with `-f`, and give the URL of the database to load it into:

```sh
usql -D -o copy.sql shop.db
usql -f copy.sql sq:copy.db
usql -c 'select * from products' copy.db
```

```output
on_error_stop is on
CREATE TABLE
CREATE TABLE
PRAGMA
INSERT 4
INSERT 3
PRAGMA
 table | rowid | parent | fkid
-------+-------+--------+------
(0 rows)

 id |     name     | price
----+--------------+-------
  1 | Green tea    |  3.75
  2 | Coffee beans | 12.25
  3 | Cocoa        |  5.25
(3 rows)
```

The script turns on the `on_error_stop` setting, so that it stops at the first error.

## Choose what goes into the dump

Options come before the file name. Each option starts with `-`:

| Option                   | What it does                                         |
| ------------------------ | ---------------------------------------------------- |
| `-schema-only`           | dumps the schema and no rows                         |
| `-data-only`             | dumps the rows and no schema                         |
| `-table PATTERN`         | dumps only the tables that match the pattern         |
| `-exclude-table PATTERN` | dumps all tables except those that match the pattern |

A pattern is a pattern of SQL `LIKE`: `%` matches any text. You can give `-table` and `-exclude-table` more than once:

```sql
\dump -data-only -exclude-table 'prod%'
```

```output
--
-- usql dump
--
-- Dumped by usql 0.22.2
-- Source dialect: sqlite3
-- Source version: SQLite 3.55.0
-- Target dialect: sqlite3
-- Contents: data only
--

\uset on_error_stop on
\restrict TCaDt6mtOFYRAxUyZ7VCP4Cr5BN2MSdC

-- Name: -; Type: setting; Stage: data
PRAGMA foreign_keys = OFF;

-- Name: main.orders; Type: data; Stage: data
INSERT INTO "orders" ("id", "product_id", "qty") VALUES (1, 1, 2), (2, 2, 1), (3, 2, 3), (4, 3, 1);

-- Name: -; Type: setting; Stage: post
PRAGMA foreign_keys = ON;

-- Name: -; Type: check; Stage: post
-- Note: this statement returns a row for each fault in the data, and the dump fails when it returns one
PRAGMA foreign_key_check;

\unrestrict TCaDt6mtOFYRAxUyZ7VCP4Cr5BN2MSdC
```

With `-table`, the script also holds the types, the sequences and the functions that the table uses. It has no `CREATE SCHEMA`, as with `pg_dump`. If the schema does not exist where you run the script, create it first.

`\?` shows every option of `\dump`, and the [options of a dump](/reference/options/#options-of-a-dump) in the reference describe them. `--dump` takes the same options, with two dashes.

## Dump for another database

`-target` writes the dump for another database. usql changes the types and the statements of the schema to those of the target:

```sql
\dump -target duckdb -schema-only
```

```output
--
-- usql dump
--
-- Dumped by usql 0.22.2
-- Source dialect: sqlite3
-- Source version: SQLite 3.55.0
-- Target dialect: duckdb
-- Contents: schema only
--

\uset on_error_stop on
\restrict ad5nrLFc6QFkBpCRWAAVw3wjfennRjMf

-- Name: main.products; Type: table; Stage: pre
CREATE TABLE "products" (
  "id" BIGINT,
  "name" VARCHAR NOT NULL,
  "price" DECIMAL(8,2) NOT NULL,
  PRIMARY KEY ("id")
);

-- Name: main.orders; Type: table; Stage: pre
CREATE TABLE "orders" (
  "id" BIGINT,
  "product_id" BIGINT NOT NULL,
  "qty" BIGINT NOT NULL,
  FOREIGN KEY ("product_id") REFERENCES "products" ("id"),
  PRIMARY KEY ("id")
);

\unrestrict ad5nrLFc6QFkBpCRWAAVw3wjfennRjMf
```

This writes the whole dump from the shell, and loads it into a new DuckDB file:

```sh
usql -D --target duckdb -o shop-duckdb.sql shop.db
usql -f shop-duckdb.sql duckdb:shop.duckdb
usql -c 'select * from products' shop.duckdb
```

```output
on_error_stop is on
CREATE TABLE
CREATE TABLE
INSERT 3
INSERT 4
 id |     name     | price
----+--------------+-------
  1 | Green tea    |  3.75
  2 | Coffee beans | 12.25
  3 | Cocoa        |  5.25
(3 rows)
```

The target is the name of a driver, or one of its aliases, such as `duckdb`, `sqlite3`, `postgres` or `mysql`.

usql cannot change every statement. If it cannot change one, such as the text of a view, it prints a warning, and the dump holds the statement as a comment. Read the warnings, and make those objects by hand.

If a column of the target cannot hold every value of the source, usql stops before it writes a row and names the column. `-allow-lossy` writes the dump, and the values lose what does not fit. [SQL Server](/databases/sqlserver/#move-data) has an example.

## A dump that agrees with itself

usql reads the schema and the rows in one transaction, so that they agree. If you started a transaction with `\begin`, `\dump` reads in that transaction, and the dump holds the changes that are not committed yet. [Transactions](/guides/transactions/) explains `\begin`.
