---
title: usql
description: A universal command line interface for SQL databases, modeled on psql.
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install usql
hero:
  tagline: One command line
  image:
    file: ../../assets/logo.svg
  actions:
    - text: Install usql
      link: /start/install/
      variant: secondary
    - text: Take the tour
      link: /start/first-steps/
      icon: right-arrow
      variant: primary
    - text: usql on GitHub
      link: https://github.com/xo/usql
      icon: external
      variant: minimal
home:
  text: for PostgreSQL, MySQL, SQLite, SQL Server, Oracle, DuckDB and many other databases. It works like psql.
  code: |
    -- Open a SQLite file and list its tables
    \c sq:books.db
    \dt

    -- Run a query and save a chart of its rows
    select a.name, count(*) as books
    from authors a
    join books b on b.author_id = a.id
    group by a.name
    \chart type=bar file=books.svg

    -- Write the database as SQL for PostgreSQL
    \dump -target postgres books.sql
---

::cast[A first session: open a SQLite file, list its tables, run a query, and draw a chart.]{name="tour"}

usql opens a database from a URL, such as `pg://user@host/db` or `my://localhost/db`, or from a file on disk. The prompt takes SQL and psql's backslash commands, such as `\d`, `\copy`, `\set` and `\pset`. It also has commands that psql does not have: `\copy` between two databases, `\dump`, `\chart`, which draws a chart in the terminal, and `\erd`, which draws a diagram of the tables of a schema.

## Learn usql

1. [Try usql in your browser](/start/try/), with no install. The demo runs usql with SQLite, DuckDB and two sample databases.
2. [Install usql](/start/install/).
3. Take the [first steps](/start/first-steps/).
4. If you know psql, read [Coming from psql](/start/coming-from-psql/).
5. Read a guide, such as [Connect to a database](/guides/connect/) or [Copy data between databases](/guides/copy/), or a recipe, such as [Export a query to CSV](/recipes/export-csv/).
6. Look up an [option](/reference/options/), a [meta command](/reference/commands/) or a [setting](/reference/settings/).

## Signed releases

From v0.23.0, the Windows program of each release is to be signed by SignPath Foundation, and the macOS programs are to be signed with a Developer ID and notarized by Apple. v0.22.0 is not signed. Read the [Code signing policy](/project/code-signing-policy/).
