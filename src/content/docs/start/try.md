---
title: Try usql in your browser
description: Run usql in your browser, with SQLite, DuckDB and two sample databases, and nothing to install.
sidebar:
  order: 2
---

This page runs usql in your browser, in WebAssembly, inside the hail shell. Press the button to start it. The page downloads usql while you read, so it starts at once.

::terminal[Run usql in your browser]

## What runs here

- The shell is hail, a bash shell written in Go. usql is one of its commands, and so are `ls`, `cat`, `grep` and the other commands of hail.
- usql has two drivers here, SQLite and DuckDB. Each opens a file of the shell. DuckDB also reads a SQLite file, as in `usql dk:northwind.db`, but it cannot change one.
- The home folder holds two SQLite databases. `northwind.db` is Microsoft's Northwind sample, with customers, orders and products. `examples.db` holds the authors and the books of the examples of this site.
- A result that does not fit on the terminal opens in `less`. Press the space bar for the next page, and `q` to go back.
- `\chart` draws in the terminal, as it does in a [terminal with graphics](/guides/terminal-graphics/).
- usql opens a file by its name, such as `usql northwind.db`, as it does on your computer.
- The files live in memory, and they end when you leave the page. They do not go to a server. A query that names a web address reads from that server. A change to a database reaches its file when usql closes the database.
- `z` jumps to a folder that you used before. Type `cd /tmp`, then `cd`, then `z tm`.
- Ctrl-C interrupts the command that runs. When the shell ends, press a key for a new one.

You can also [open the shell in the whole window](/demo/).

## Try these

Open Northwind, list its tables, and run a query:

```sh
usql northwind.db
```

```sql
\dt
select company_name, city from customers where country = 'Germany';
\d orders
\q
```

Run one query and go back to the shell:

```sh
usql examples.db -c 'select * from books'
```

Draw a chart of each kind from Northwind:

```sh
usql northwind.db
```

```sql
\i charts.sql
```

Draw the prices of a stock and the weather of New York from live data. DuckDB reads the data from the server that publishes it:

```sh
usql duckdb:
```

```sql
\i charts/stock.sql
\i charts/weather.sql
```

`ls charts` lists the other scripts of the [gallery](/charts/gallery/) that run here. A browser lets a page read only the servers that allow it, so `read_csv` with another address can fail with an error that names CORS.

Dump a SQLite database into a new DuckDB file, and read it back:

```sh
usql examples.db
```

```sql
\dump -target duckdb examples.sql
\c dk:books.duckdb
\i examples.sql
select * from books;
\q
```

```sh
ls -l books.duckdb
```
