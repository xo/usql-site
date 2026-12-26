---
title: Run queries and scripts
description: The query buffer, the meta commands that run a query, and scripts that usql runs from a file or from the command line.
sidebar:
  order: 10
---

This page explains how usql collects a statement, the meta commands that run it, and how usql runs a script. A meta command is a command that starts with a backslash, such as `\g`. usql runs a meta command itself, and does not send it to the database.

::cast[Run a query on two lines, print the query buffer, show a row in expanded mode, keep a result in variables, run a query each second, and run one query from the shell.]{name="run-queries"}

The examples on this page read the files of the recording, which you can download below it. The output of each example is below it.

## The query buffer

usql keeps the statement that you type in the query buffer. A statement can span lines. While the buffer holds text, the prompt ends with `->` in place of `=>`.

usql runs the statement when a line ends with a semicolon. It also runs it when you type `\g`:

```sql
select name, price from products
where price > 5
\g
```

```output
     name     | price
--------------+-------
 Coffee beans | 12.25
 Cocoa        |  5.25
(2 rows)
```

A semicolon inside a string, a quoted name or a comment does not end the statement.

These meta commands work on the query buffer:

| Command | What it does                                                     |
| ------- | ---------------------------------------------------------------- |
| `\p`    | prints the query buffer, or the last query that ran              |
| `\r`    | clears the query buffer                                          |
| `\e`    | opens the query buffer, or the last query that ran, in an editor |

```sql
select name, price from products
where price > 5
\p
\r
\p
```

```output
select name, price from products
where price > 5
Query buffer reset (cleared).
Query buffer is empty.
```

## Edit a query

`\e` writes the query to a temporary file and opens the file in your editor. When you close the editor, usql reads the file again. If the text ends with a semicolon, usql runs it. If it does not, the text stays in the query buffer.

usql uses the `editor` setting. Its default comes from the `EDITOR` or the `VISUAL` environment variable. If neither is set, usql uses `vi`. To use another editor, set it with `\uset`:

```sql
\uset editor 'code --wait'
```

```output
editor is "code --wait"
```

## Run a query in another way

`\g` can send the result to a file, or to a command after `|`. `\!` runs a command in the shell, here to show the file:

```sql
select name from products order by name \g names.txt
\! cat names.txt
select name from products \g |wc -l
```

```output
     name
--------------
 Cocoa
 Coffee beans
 Green tea
(3 rows)

7
```

`\gx` runs the query and prints the result in expanded mode. Expanded mode prints each row as a list of its columns, one column on each line. It helps when a row is too wide for the terminal:

```sql
select * from products where id = 2 \gx
```

```output
-[ RECORD 1 ]-------
id    | 2
name  | Coffee beans
price | 12.25
```

`\gset` runs a query that returns one row. It keeps each column in a variable with the name of the column. Add a prefix after `\gset` to put it before each name:

```sql
select count(*) as n, sum(qty) as items from orders \gset
\echo :n orders, :items items
select count(*) as n from orders \gset orders_
\echo :orders_n
```

```output
4 orders, 7 items
4
```

If the query returns no row, or more than one row, `\gset` prints an error and sets no variable. [Variables and conditionals](/guides/variables/) explains the variables.

## Run a query again and again

`\watch` runs the query again and again, and prints the time before each result. Give the interval in seconds. The default is 2 seconds:

```sql
select count(*) as orders from orders \watch 1
```

```output static
Sat, 26 Dec 2026 14:36:03 UTC (every 1s)

 orders
--------
      4
(1 row)

Sat, 26 Dec 2026 14:36:04 UTC (every 1s)

 orders
--------
      4
(1 row)
```

To stop it, press Ctrl-C.

## Run a script

A script is a file of SQL statements and meta commands. This is the script `report.sql`:

```sql title="report.sql"
\echo Items sold
select p.name, sum(o.qty) as items from orders o
  join products p on p.id = o.product_id
  group by p.name order by p.name;
```

In usql, `\i` runs a script in the open session:

```sql
\i report.sql
```

```output
Items sold
     name     | items
--------------+-------
 Cocoa        |     1
 Coffee beans |     4
 Green tea    |     2
(3 rows)
```

On the command line, `-f` runs a script and then exits. `-c` runs one command and then exits:

```sh
usql -f report.sql shop.db
usql -c 'select sum(qty) from orders' shop.db
```

```output
Items sold
     name     | items
--------------+-------
 Cocoa        |     1
 Coffee beans |     4
 Green tea    |     2
(3 rows)

 sum(qty)
----------
        7
(1 row)
```

usql also reads a script from a pipe:

```sh
echo 'select count(*) from orders' | usql shop.db
```

```output
 count(*)
----------
        4
(1 row)
```

In a script, the last statement runs even when it has no semicolon.

You can give `-c` and `-f` more than once. usql runs them in the order that you give them.

`-v` sets a variable before the script runs, as `\set` does. The script reads it as `:name`:

```sh
usql -v id=2 -c 'select name from products where id = :id' shop.db
```

```output
     name
--------------
 Coffee beans
(1 row)
```

`-o` sends the results to a file in place of the terminal, as `\o` does. `\echo` still writes to the terminal:

```sh
usql -o names.txt -c '\echo Writing the names' -c 'select name from products' shop.db
cat names.txt
```

```output
Writing the names
     name
--------------
 Green tea
 Coffee beans
 Cocoa
(3 rows)
```

`-1` runs all of the `-c` and `-f` in one transaction. [Transactions](/guides/transactions/#run-a-script-in-one-transaction) explains it.

usql runs the startup script `init.sql` before a script, if the file exists. To start usql without it, add `-X`:

```sh
usql -X -f report.sql shop.db
```

## Errors in a script

If a statement fails, usql prints the error and runs the rest of the script. In this script, the first statement fails, because the database has no table `customers`:

```sql title="errors.sql"
select * from customers;
select count(*) from products;
```

```sh
usql -f errors.sql shop.db
```

```output
error: sqlite3: 1: no such table: customers
 count(*)
----------
        3
(1 row)
```

To stop the script at the first error, put this line at the top of the script:

```sql
\uset on_error_stop on
```

Or turn the setting on from the command line with `-U`:

```sh
usql -U on_error_stop=on -f errors.sql shop.db
echo "status $?"
```

```output
error: sqlite3: 1: no such table: customers
status 3
```

## The exit status

usql exits with a status that a shell or a CI job can test, as `psql` does:

| Status | When |
| ------ | ---- |
| `0` | usql ran everything. A statement that fails in a file of `-f` or in a pipe does not change the status |
| `1` | a `-c` failed, or usql did not connect or did not read a file |
| `3` | `on_error_stop` stopped a script at an error |

A `-c` fails when one of its statements or meta commands fails. The next `-c` or `-f` still runs, unless `on_error_stop` is on. To make a script fail on its first error, turn on `on_error_stop`.

## More commands

`\?` lists every meta command, and so does the [meta commands](/reference/commands/) page. The [command line options](/reference/options/) page lists the options of the command line.
