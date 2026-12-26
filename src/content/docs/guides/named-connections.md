---
title: Named connections
description: Give a database URL a short name with \cset or in config.yaml, and open it by that name.
sidebar:
  order: 2
---

A named connection is a short name for the URL of a database. You type the name in place of the URL, on the command line, with `\c` and with `\copy`. A name set with `\cset` lasts until usql exits. A name in `config.yaml` is there each time that usql starts.

::cast[Open a SQLite file by a name from config.yaml, name a DuckDB file with \cset, and change between the two.]{name="named-connections"}

The examples on this page read the files of the recording, which you can download below it. The output of each example is below it. At the prompt, `\c` also prints the database that it opened, such as `Connected with driver sqlite3 (SQLite 3.55.0)`.

## Name a connection in the session

`\cset` takes a name and a URL. `\c` opens the connection by its name:

```sql
\cset shelf duckdb:shelf.duckdb
\c shelf
select * from shelves;
```

```output
 id | room
----+-------
  1 | study
  2 | hall
(2 rows)
```

`\cset` with no argument lists the names and their URLs. It shows a password in a URL as `xxxxx`:

```sql
\cset shelf duckdb:shelf.duckdb
\cset app pg://app:secret@localhost/app
\cset
```

```output
app   'pg://app:xxxxx@localhost/app'
books 'sq:books.db'
shelf 'duckdb:shelf.duckdb'
```

`\cset` with only a name removes that name. usql does not save a name that `\cset` sets.

## Name a connection in config.yaml

The `connections:` section of `config.yaml` holds the names that usql knows when it starts. [Configure usql](/guides/configure/) says where the file is on your system.

```yaml
connections:
  books: sq:books.db
  app:
    protocol: postgres
    username: app
    hostname: localhost
    port: 5432
    database: app
```

A name has a URL, as `books` has, or a map of the parts of a URL, as `app` has. usql makes the URL `postgres://app@localhost:5432/app` from the map of `app`.

Give the name on the command line in place of the URL:

```sh
usql books -c 'select title from books'
```

```output
    title
--------------
 Solaris
 The Cyberiad
 Kindred
(3 rows)
```

## Keep the password safe

`config.yaml` is a plain text file. If a URL in it holds a password, make sure that only you can read the file. On Linux:

```sh
chmod 600 ~/.config/usql/config.yaml
```

On another system, use the path that `\? variables` prints.

## A driver and its parameters

A name can also hold the name of a driver and its parameters, as [`\c` takes them](/guides/connect/#a-driver-and-its-parameters). `\cset` takes them after the name:

```sql
\cset ro sqlite3 file:books.db?mode=ro
\c ro
delete from books;
```

```output
error: sqlite3: 8: attempt to write a readonly database
```

In `config.yaml`, write them as a list:

```yaml
connections:
  ro: [sqlite3, "file:books.db?mode=ro"]
```

Such a name holds no URL, so `-W` does not work with it. [Passwords](/guides/passwords/) explains `-W`.

## Use a name with \copy

`\copy` takes a name in place of each URL:

```sql
\cset shop sq:shop.db
\cset warehouse dk:warehouse.duckdb
\copy shop warehouse 'select id, name, price from products' products
```

```output recording="copy"
COPY 3
```

[Copy data between databases](/guides/copy/#use-named-connections) explains `\copy`.

## When a name is also a file

usql looks for a name before it reads the argument as a path. If a file in the current directory has the same name as a connection, usql opens the connection. To open the file, give a path such as `./books`.

