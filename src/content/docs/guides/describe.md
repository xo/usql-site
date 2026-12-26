---
title: Describe a database
description: List the tables, views, indexes, functions, schemas and databases with the \d commands, and describe one table.
sidebar:
  order: 13
---

The describe commands list what a database holds and describe one object, such as a table. They are the meta commands that start with `\d`, and `\l`. They work as they do in psql, on every database that usql has the metadata for. Metadata is the data about the tables, columns and indexes of a database.

::cast[List the objects of a DuckDB file, describe a table and an index, list its views, indexes, schemas and functions, and see the error of a command that DuckDB has no metadata for.]{name="describe"}

The examples on this page read the files of the recording, which you can download below it. The output of each example is below it.

## List the objects

| Command | What it lists                           |
| ------- | --------------------------------------- |
| `\d`    | the tables, the views and the sequences |
| `\dt`   | the tables                              |
| `\dv`   | the views                               |
| `\di`   | the indexes, each with its table        |
| `\df`   | the functions                           |
| `\dn`   | the schemas                             |
| `\l`    | the databases                           |

```sql
\d
\dv
\di
```

```output
     List of relations
 Schema |   Name   | Type
--------+----------+-------
 main   | orders   | table
 main   | products | table
 main   | sales    | view
(3 rows)

     List of views
 Schema | Name  | Type
--------+-------+------
 main   | sales | view
(1 row)

               List of indexes
 Schema |       Name       | Type  |  Table
--------+------------------+-------+----------
 main   | orders_id_pkey   | index | orders
 main   | orders_product   | index | orders
 main   | products_id_pkey | index | products
(3 rows)
```

Each command takes a pattern, to list only the names that match. `*` matches any text, and a dot separates the schema from the name:

```sql
\dt prod*
\dt main.*
```

```output
      List of tables
 Schema |   Name   | Type
--------+----------+-------
 main   | products | table
(1 row)

      List of tables
 Schema |   Name   | Type
--------+----------+-------
 main   | orders   | table
 main   | products | table
(2 rows)
```

## Describe one object

`\d` with a name describes that object. For a table, it prints the columns, their types, which columns can be `NULL`, the default values, the indexes and the foreign keys:

```sql
\d orders
```

```output
            Table "main.orders"
   Column   |  Type   | Nullable | Default
------------+---------+----------+---------
 id         | INTEGER | not null |
 product_id | INTEGER | not null |
 qty        | INTEGER | not null |
Indexes:
    "orders_id_pkey" PRIMARY KEY, art
    "orders_product" art
Foreign-key constraints:
    "orders_product_id_id_fkey" FOREIGN KEY (product_id) REFERENCES products(id)
```

`\d` describes a view in the same way:

```sql
\d sales
```

```output
           View "main.sales"
 Column |  Type   | Nullable | Default
--------+---------+----------+---------
 name   | VARCHAR |          |
 sold   | HUGEINT |          |
```

## More detail

A letter after the command changes what it prints:

| Letter | What it does                                                    |
| ------ | --------------------------------------------------------------- |
| `+`    | prints more columns, such as the description of each object     |
| `S`    | lists the objects of the system too, such as built-in functions |
| `x`    | prints the result in expanded mode, one column on each line     |

For example, `\dt+` lists the tables with more detail, and `\dfS` lists the built-in functions too:

```sql
\dt+
```

```output
                    List of tables
 Schema |   Name   | Type  | Persistence | Description
--------+----------+-------+-------------+-------------
 main   | orders   | table | permanent   |
 main   | products | table | permanent   |
(2 rows)
```

## SQLite and DuckDB

A SQLite file has one schema, `main`. `\l` lists `main` as its database. SQLite keeps no functions in a database file, so `\df` lists functions that the SQLite library has, such as those of its extensions.

A DuckDB file can hold more schemas. A table that you make with no schema goes into `main`. `\dn` lists the schemas that you made, and `main`. `\dnS` adds the schemas of the system, `information_schema` and `pg_catalog`. `\l` lists the database of the file, by the name of the file. `\df` lists the macros that you made:

```sql
\dn
\l
\df
```

```output
List of schemas
 Name | Owner
------+-------
 main |
(1 row)

                       List of databases
 Name | Owner | Encoding | Collate | Ctype  | Access privileges
------+-------+----------+---------+--------+-------------------
 shop |       | UTF8     | BINARY  | BINARY |
(1 row)

                         List of functions
 Schema |   Name   | Result data type | Argument data types | Type
--------+----------+------------------+---------------------+------
 main   | with_tax |                  |                     | func
(1 row)
```

On DuckDB, as on PostgreSQL, a pattern with no schema matches only the objects that the search path makes visible. The search path is `main` unless you change it. So if the file also has a schema `other`, `\dt` lists the tables of `main` only. `\dt other.*` lists the tables of `other`, and `\dt *.*` lists the tables of every schema.

`\d` with the name of an index prints its columns, their types, the kind of the index and its table:

```sql
\d orders_product
```

```output
       Index "main.orders_product"
   Column   |  Type   | Key? | Definition
------------+---------+------+------------
 product_id | INTEGER | yes  | product_id
art, for table "main.orders"
```

`art` is the kind of index that DuckDB makes. On SQLite, the kind is `btree`.

## Where the metadata comes from

usql reads the metadata with the library dbmeta. A describe command works only where dbmeta has the metadata for that database. If it does not, usql prints an error and runs nothing:

```sql
\du
```

```output
error: \du not supported by duckdb driver
```

For example, neither SQLite nor DuckDB has users or roles, so `\du` does not work on them. `\dT`, which lists data types, works on DuckDB and not on SQLite.

`\?` lists every describe command. Most of them are for PostgreSQL and the databases like it.
