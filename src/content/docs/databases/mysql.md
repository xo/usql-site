---
title: MySQL
description: Connect usql to MySQL and MariaDB, describe the database, run queries, draw a chart, copy and dump data, and use the features of MySQL.
sidebar:
  order: 4
---

## Connect

```sh
usql my://user:pass@host/dbname
```

Without a host, usql connects to the server on `localhost`:

```sh
usql my://
```

## The sample database

The recordings on this page use a small shop, with customers, products, orders and a view of the sales. The page of each database in this section uses the same shop. To follow along, download [shop.sql](/downloads/mysql-describe/shop.sql), and load it:

```sh
usql my://user:pass@host -c 'create database shop'
usql my://user:pass@host/shop -f shop.sql
```

The recordings open it with the [named connection](/guides/named-connections/) `shop`.

## Describe the database

::cast[List the tables, describe one, list the sizes and the indexes, show the statement of a view, list a function, list the schemas, and draw a diagram.]{name="mysql-describe"}

| Command | What it shows |
| --- | --- |
| `\d` | the tables, the views and the other relations |
| `\d products` | the columns, the indexes and the foreign keys of one table |
| `\dt+` | the tables, with the storage engine, the size and the comment |
| `\dv` | the views |
| `\di` | the indexes, each with its table |
| `\dn` | the schemas |
| `\df` | the functions |
| `\sv sales` | the statement of a view |
| `\sf order_total` | the source of a function |
| `\dP` | the partitioned tables |
| `\dA` | the storage engines |
| `\dx` | the plugins of the server |
| `\du` | the users, each with its host |
| `\l` | the databases that you can use, with the character set |
| `\dconfig innodb*` | the system variables whose names match |
| `\erd` | a diagram of the tables and their foreign keys |

A name can be a pattern, such as `\dt prod*`. When usql has no metadata for a command on MySQL, it prints an error. [Describe a database](/guides/describe/) has more about these commands.

## Run queries

::cast[Run a query over three lines, print one row and a crosstab, use a variable and a parameter, save a result in variables, time a query, and draw a chart.]{name="mysql-query"}

`\gx` prints each row on lines of its own, and `\crosstab` turns the values of a column into columns:

```sql
select * from customers where id = 1 \gx
select month, category, revenue from sales order by month \crosstab
```

`:'kind'` puts the value of a [variable](/guides/variables/) into a query as a string. `\bind` sends a value apart from the query. The mark for the value on MySQL is `?`:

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

::cast[Copy a CSV file into the shop, copy a query to SQLite, delete rows, roll back a change, dump a table, and write a CSV file.]{name="mysql-data"}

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

## Features of MySQL

::cast[Query a generated column and a full-text index, show the statement and the partitions of a table, print a query plan, the source of a function, a system variable and the users, and show the warnings after an error.]{name="mysql-more"}

These features of MySQL work in usql too:

- A generated column reads a value out of a JSON column. `\d reviews` prints its expression as the default.
- `match ... against` searches a full-text index.
- `show create table` prints the statement that makes a table, and usql keeps its lines.
- `explain format=tree` prints the plan of a query.
- `\sf` prints the source of a function or a procedure.
- After an error, `show warnings` prints what the server recorded.

## Schemes and aliases

::schemes{name="mysql"}
