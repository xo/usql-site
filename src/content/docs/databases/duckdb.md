---
title: DuckDB
description: Connect usql to DuckDB, describe the database, run queries, draw a chart, copy and dump data, and use the features of DuckDB.
sidebar:
  order: 3
---

## Connect

A path opens a DuckDB file that exists:

```sh
usql analytics.duckdb
```

To make a new file, name the scheme, such as `dk:`:

```sh
usql dk:analytics.duckdb
```

## The sample database

The recordings on this page use a small shop, with customers, products, orders and a view of the sales. The page of each database in this section uses the same shop. To follow along, download [shop.sql](/downloads/duckdb-describe/shop.sql), and load it:

```sh
usql dk:shop.duckdb -f shop.sql
```

The recordings open it with the [named connection](/guides/named-connections/) `shop`.

## Describe the database

::cast[List the tables, describe one, list the tables with more columns and the indexes, show the statement of a view, list a function, list the schemas, and draw a diagram.]{name="duckdb-describe"}

| Command | What it shows |
| --- | --- |
| `\d` | the tables, the views and the other relations |
| `\d products` | the columns, the indexes and the foreign keys of one table |
| `\dt+` | the tables, with the comment |
| `\dv` | the views |
| `\di` | the indexes, each with its table |
| `\dn` | the schemas |
| `\df` | the functions |
| `\sv sales` | the statement of a view |
| `\sf order_total` | the source of a macro |
| `\ds` | the sequences |
| `\dT` | the types that you made, such as an enum type |
| `\dx` | the extensions |
| `\dO` | the collations |
| `\dconfig *memory*` | the settings of DuckDB whose names match |
| `\erd` | a diagram of the tables and their foreign keys |

A name can be a pattern, such as `\dt prod*`. When usql has no metadata for a command on DuckDB, it prints an error. [Describe a database](/guides/describe/) has more about these commands.

## Run queries

::cast[Run a query over three lines, print one row and a crosstab, use a variable and a parameter, save a result in variables, time a query, and draw a chart.]{name="duckdb-query"}

`\gx` prints each row on lines of its own, and `\crosstab` turns the values of a column into columns:

```sql
select * from customers where id = 1 \gx
select month, category, revenue from sales order by month \crosstab
```

`:'kind'` puts the value of a [variable](/guides/variables/) into a query as a string. `\bind` sends a value apart from the query. The mark for the value on DuckDB is `$1`:

```sql
\set kind coffee
select name, price from products where category = :'kind';
select name, price from products where price > $1 \bind 5 \g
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

::cast[Copy a CSV file into the shop, copy a query to SQLite, delete rows, roll back a change, dump a table, and write a CSV file.]{name="duckdb-data"}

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

## Features of DuckDB

::cast[Write and read a Parquet file, pivot and summarize a table, read a struct and a list, call a macro and print its source, attach a SQLite file, and list an extension.]{name="duckdb-more"}

These features of DuckDB work in usql too:

- `copy` writes a Parquet file, and a query reads a Parquet, CSV or JSON file by its name.
- `pivot` turns the values of a column into columns, and `summarize` prints statistics of each column.
- A query reads a field of a struct and an item of a list.
- `order_total` of the sample database is a macro, which DuckDB lists as a function. `\sf` prints its source.
- `attach` opens a SQLite file, and its tables work in the same query as the tables of DuckDB. DuckDB downloads the extension for this the first time.

## Schemes and aliases

::schemes{name="duckdb"}
