---
title: SQLite
description: Connect usql to SQLite, describe the database, run queries, draw a chart, copy and dump data, and use the features of SQLite.
sidebar:
  order: 7
---

## Connect

A path opens a SQLite file that exists:

```sh
usql books.db
```

To make a new file, name the scheme, such as `sq:`:

```sh
usql sq:books.db
```

## The sample database

The recordings on this page use a small shop, with customers, products, orders and a view of the sales. The page of each database in this section uses the same shop. To follow along, download [shop.sql](/downloads/sqlite3-describe/shop.sql), and load it:

```sh
usql sq:shop.db -f shop.sql
```

The recordings open it with the [named connection](/guides/named-connections/) `shop`.

## Describe the database

::cast[List the tables, describe one, list the tables with more columns and the indexes, show the statement of a view, list the schemas, and draw a diagram.]{name="sqlite3-describe"}

| Command | What it shows |
| --- | --- |
| `\d` | the tables, the views and the other relations |
| `\d products` | the columns, the indexes and the foreign keys of one table |
| `\dt+` | the tables, and if each one is permanent or temporary |
| `\dv` | the views |
| `\di` | the indexes, each with its table |
| `\dn` | the schemas |
| `\sv sales` | the statement of a view |
| `\dt archive.*` | the tables of an attached file |
| `\df` | the functions of SQLite |
| `\dO` | the collations |
| `\dconfig journal_mode` | the value of a pragma |
| `\erd` | a diagram of the tables and their foreign keys |

A name can be a pattern, such as `\dt prod*`. When usql has no metadata for a command on SQLite, it prints an error. [Describe a database](/guides/describe/) has more about these commands.

## Run queries

::cast[Run a query over three lines, print one row and a crosstab, use a variable and a parameter, save a result in variables, time a query, and draw a chart.]{name="sqlite3-query"}

`\gx` prints each row on lines of its own, and `\crosstab` turns the values of a column into columns:

```sql
select * from customers where id = 1 \gx
select month, category, revenue from sales order by month \crosstab
```

`:'kind'` puts the value of a [variable](/guides/variables/) into a query as a string. `\bind` sends a value apart from the query. The mark for the value on SQLite is `?`:

```sql
\set kind coffee
select name, price from products where category = :'kind';
select name, price from products where price > ? \bind 5 \g
```

`\gset` saves the columns of one row in variables, and `\timing` prints how long each query takes:

```sql
select count(*) as n, min(ordered) as first_day from orders \gset
\echo :n orders since :first_day
\timing on
```

[`\chart`](/charts/first-chart/) draws the result as a chart in the terminal:

```sql
select month, category, revenue from sales order by month
\chart type=bar stack=on title='Revenue of each month'
```

## Move data

::cast[Copy a CSV file into the shop, copy a query to SQLite, delete rows, roll back a change, dump a table, and write a CSV file.]{name="sqlite3-data"}

[`\copy`](/guides/copy/) copies the result of a query from one database to a table of another. The first command reads a CSV file through DuckDB. The second command writes to a SQLite file that has a table `sales`:

```sql
\copy dk: shop 'from ''new.csv''' customers
\copy shop sq:report.db 'select month, category, revenue from sales' sales
```

`\begin` starts a [transaction](/guides/transactions/). `\rollback` takes back every change since then, and `\commit` keeps them:

```sql
\begin
update products set price = 0;
\rollback
```

[`\dump`](/guides/dump/) writes the database, or some of its tables, as a script.

```sql
\dump -data-only -table products products.sql
```

To write a result as CSV, use `--csv` and `-o`:

```sh
usql shop --csv -c 'select * from sales order by month' -o sales.csv
```

## Features of SQLite

::cast[Query JSON and a full-text index, attach a second file, list and fill it, print a query plan, the foreign keys of a table and the journal mode.]{name="sqlite3-more"}

These features of SQLite work in usql too:

- The JSON operators read a value out of a text column, and a generated column holds one.
- An FTS5 table searches text, and `highlight` marks what it found.
- `attach` opens a second file in the same session. `\dn` lists it as a schema.
- `pragma` and `explain query plan` print a table.
- A database in memory needs no file, and it is gone when the session ends:

```sh
usql sq::memory:
```

## Schemes and aliases

::schemes{name="sqlite3"}
