---
title: PostgreSQL
description: Connect usql to PostgreSQL, describe the database, run queries, draw a chart, copy and dump data, and use the features of PostgreSQL.
sidebar:
  order: 1
---

## Connect

```sh
usql pg://user:pass@host/dbname
```

Without a host, usql connects as the local user, through the Unix domain socket of the local server:

```sh
usql pg://
```

To connect without TLS, add `sslmode=disable`:

```sh
usql "pg://user:pass@host/dbname?sslmode=disable"
```

The driver also reads the password from the `PGPASSWORD` environment variable, and from the `~/.pgpass` file or the file that `PGPASSFILE` names, as `psql` does. [Passwords](/guides/passwords/) shows the ways that usql itself takes a password.

## The sample database

The recordings on this page use a small shop, with customers, products, orders and a view of the sales. The page of each database in this section uses the same shop. To follow along, download [shop.sql](/downloads/postgres-describe/shop.sql), and load it:

```sh
usql pg://user:pass@host/postgres -c 'create database shop'
usql pg://user:pass@host/shop -f shop.sql
```

The recordings open it with the [named connection](/guides/named-connections/) `shop`.

## Describe the database

::cast[List the tables, describe one, list the sizes and the indexes, show the statement of a view, list a function, list the schemas, and draw a diagram.]{name="postgres-describe"}

| Command | What it shows |
| --- | --- |
| `\d` | the tables, the views and the other relations |
| `\d products` | the columns, the indexes and the foreign keys of one table |
| `\dt+` | the tables, with the owner, the access method, the size and the comment |
| `\dv` | the views |
| `\di` | the indexes, each with its table |
| `\dn` | the schemas |
| `\df` | the functions |
| `\sv sales` | the statement of a view |
| `\sf order_total` | the source of a function |
| `\dm` | the materialized views |
| `\dP` | the partitioned tables |
| `\ds` | the sequences |
| `\dT+` | the types, with the values of each enum type |
| `\dx` | the extensions |
| `\du` | the roles |
| `\dp` | the privileges on each table |
| `\db` | the tablespaces |
| `\dconfig work_mem` | a configuration parameter of the server |
| `\erd` | a diagram of the tables and their foreign keys |

A name can be a pattern, such as `\dt prod*`. When usql has no metadata for a command on PostgreSQL, it prints an error. [Describe a database](/guides/describe/) has more about these commands.

## Run queries

::cast[Run a query over three lines, print one row and a crosstab, use a variable and a parameter, save a result in variables, time a query, and draw a chart.]{name="postgres-query"}

`\gx` prints each row on lines of its own, and `\crosstab` turns the values of a column into columns:

```sql
select * from customers where id = 1 \gx
select month, category, revenue from sales order by month \crosstab
```

`:'kind'` puts the value of a [variable](/guides/variables/) into a query as a string. `\bind` sends a value apart from the query. The mark for the value on PostgreSQL is `$1`:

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

::cast[Copy a CSV file into the shop, copy a query to SQLite, delete rows, roll back a change, dump a table, and write a CSV file.]{name="postgres-data"}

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

## Features of PostgreSQL

::cast[List an enum type, query an array and JSON, list the partitioned tables and the materialized views, refresh one, show the source of a function and a parameter, and print a notice and a notification.]{name="postgres-more"}

PostgreSQL has the most describe commands, because usql follows psql. These also work:

- An enum type, an array and a `jsonb` column print as PostgreSQL writes them. `\dT+` lists the values of the enum type.
- `\dP` lists the partitioned tables, and `\dm` the materialized views.
- usql prints a message of the server, such as one of `raise notice`, when it arrives.
- After `listen`, usql prints each notification of `notify` with its payload.
- `copy ... from stdin` reads the rows that follow it, up to a line with `\.`, as in psql:

```sql
copy customers from stdin with (format csv);
9,Ivy Chan,Hue,Vietnam
\.
```

## Schemes and aliases

::schemes{name="postgres"}
