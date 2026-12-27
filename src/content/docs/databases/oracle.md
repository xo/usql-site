---
title: Oracle
description: Connect usql to Oracle Database, describe the database, run queries, draw a chart, copy and dump data, and use the features of Oracle.
sidebar:
  order: 5
---

## Connect

The path of the URL is the service name or the SID:

```sh
usql or://user:pass@host/sid
```

## The sample database

The recordings on this page use a small shop, with customers, products, orders and a view of the sales. The page of each database in this section uses the same shop. To follow along, download [shop.sql](/downloads/oracle-describe/shop.sql), and load it:

```sh
usql or://user:pass@host/service -f shop.sql
```

The user needs the privileges to make synonyms and materialized views.

The recordings open it with the [named connection](/guides/named-connections/) `shop`.

## Describe the database

::cast[List the tables, describe one, list the sizes and the indexes, show the statement of a view, list a function, list the schemas, and draw a diagram.]{name="oracle-describe"}

| Command | What it shows |
| --- | --- |
| `\d` | the tables, the views and the other relations |
| `\d products` | the columns, the indexes and the foreign keys of one table |
| `\dt+` | the tables, with the owner, the size and the comment |
| `\dv` | the views |
| `\di` | the indexes, each with its table |
| `\dn` | the schemas |
| `\df` | the functions |
| `\sv sales` | the statement of a view |
| `\sf order_total` | the source of a function |
| `\dm` | the materialized views |
| `\ds` | the sequences |
| `\dp` | the privileges |
| `\erd` | a diagram of the tables and their foreign keys |

A name can be a pattern, such as `\dt prod*`. When usql has no metadata for a command on Oracle, it prints an error. [Describe a database](/guides/describe/) has more about these commands.

## Run queries

::cast[Run a query over three lines, print one row and a crosstab, use a variable and a parameter, save a result in variables, time a query, and draw a chart.]{name="oracle-query"}

`\gx` prints each row on lines of its own, and `\crosstab` turns the values of a column into columns:

```sql
select * from customers where id = 1 \gx
select month, category, revenue from sales order by month \crosstab
```

`:'kind'` puts the value of a [variable](/guides/variables/) into a query as a string. `\bind` sends a value apart from the query. The mark for the value on Oracle is `:1`:

```sql
\set kind coffee
select name, price from products where category = :'kind';
select name, price from products where price > :1 \bind 5 \g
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

::cast[Copy a CSV file into the shop, copy a query to SQLite, delete rows, roll back a change, dump a table, and write a CSV file.]{name="oracle-data"}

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

[`\dump`](/guides/dump/) writes the database, or some of its tables, as a script. Oracle holds the name of a table in capital letters, so the pattern has them too.

```sql
\dump -data-only -table PRODUCTS products.sql
```

To write a result as CSV, use `--csv` and `-o`:

```sh
usql shop --csv -c 'select * from sales order by month' -o sales.csv
```

## Features of Oracle

::cast[Run a PL/SQL block over five lines, call a function of a package, print a message, list and read a sequence, list and query a materialized view, return JSON, and call a function and print its source.]{name="oracle-more"}

These features of Oracle work in usql too:

- usql reads a PL/SQL block to its last `end;`, over as many lines as you type. You do not need a `/` after it.
- A query can call a function of a package, such as `shop_api.vat`.
- usql prints the messages of `dbms_output`, such as the one of `shop_api.greet`.
- `tickets.nextval` reads a sequence.
- A query reads a materialized view or a synonym as it reads a table. `\dm` lists the materialized views.
- `json_object` returns a row as JSON.
- `\sf` prints the source of a function or a procedure.

## Schemes and aliases

::schemes{name="oracle"}
