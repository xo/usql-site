---
title: SQL Server
description: Connect usql to Microsoft SQL Server, describe the database, run queries, draw a chart, copy and dump data, and use the features of SQL Server.
sidebar:
  order: 6
---

## Connect

```sh
usql ms://user:pass@host/dbname
```

To connect to a named instance, put the instance before the database:

```sh
usql ms://user:pass@host/instancename/dbname
```

## The sample database

The recordings on this page use a small shop, with customers, products, orders and a view of the sales. The page of each database in this section uses the same shop. To follow along, download [shop.sql](/downloads/sqlserver-describe/shop.sql), and load it:

```sh
usql ms://user:pass@host/master -c 'create database shop'
usql ms://user:pass@host/shop -f shop.sql
```

The recordings open it with the [named connection](/guides/named-connections/) `shop`.

## Describe the database

::cast[List the tables, describe one, list the sizes and the indexes, show the statement of a view, list a function, list the schemas, and draw a diagram.]{name="sqlserver-describe"}

| Command | What it shows |
| --- | --- |
| `\d` | the tables, the views and the other relations |
| `\d products` | the columns, the indexes and the foreign keys of one table |
| `\dt+` | the tables, with the owner, the access method and the size |
| `\dv` | the views |
| `\di` | the indexes, each with its table |
| `\dn` | the schemas |
| `\df` | the functions |
| `\sv sales` | the statement of a view |
| `\sf order_total` | the source of a function |
| `\ds audit.*` | the sequences of one schema |
| `\ss orders` | the statistics of the columns of a table |
| `\db` | the filegroups, each with its file |
| `\du` | the users of the database |
| `\drg` | the members of each role |
| `\dconfig max*` | the configuration options of the server whose names match |
| `\erd` | a diagram of the tables and their foreign keys |

A name can be a pattern, such as `\dt prod*`. When usql has no metadata for a command on SQL Server, it prints an error. [Describe a database](/guides/describe/) has more about these commands.

## Run queries

::cast[Run a query over three lines, print one row and a crosstab, use a variable and a parameter, save a result in variables, time a query, and draw a chart.]{name="sqlserver-query"}

`\gx` prints each row on lines of its own, and `\crosstab` turns the values of a column into columns:

```sql
select * from customers where id = 1 \gx
select month, category, revenue from sales order by month \crosstab
```

`:'kind'` puts the value of a [variable](/guides/variables/) into a query as a string. `\bind` sends a value apart from the query. The mark for the value on SQL Server is `@p1`:

```sql
\set kind coffee
select name, price from products where category = :'kind';
select name, price from products where price > @p1 \bind 5 \g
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

::cast[Copy a CSV file into the shop, copy a query to SQLite, delete rows, roll back a change, dump a table, and write a CSV file.]{name="sqlserver-data"}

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

A dump for DuckDB can need `-allow-lossy`. A `datetime2` column of SQL Server keeps seven digits of a second by default, and DuckDB keeps six. Without the option, usql writes no dump and names the columns:

```sql
\dump -target duckdb -allow-lossy shop-duckdb.sql
```

To write a result as CSV, use `--csv` and `-o`:

```sh
usql shop --csv -c 'select * from sales order by month' -o sales.csv
```

## Features of SQL Server

::cast[Run a procedure that prints a message and returns two results, read the history of a temporal table, list and read a sequence, return JSON, show the source of a function, and list the users.]{name="sqlserver-more"}

These features of SQL Server work in usql too:

- `exec` runs a procedure, and usql prints every result that the procedure returns, and the messages of its `print` statements.
- `for system_time all` reads the history of a temporal table, which is a table that keeps its old rows.
- `next value for` reads a sequence.
- `for json path` returns a result as JSON.
- `\sf` prints the source of a function or a procedure.

## Schemes and aliases

::schemes{name="sqlserver"}
