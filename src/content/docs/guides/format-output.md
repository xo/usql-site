---
title: Format the output
description: Print a result as a table, CSV, JSON or another format, show one row at a time, use the pager, and choose how times look.
sidebar:
  order: 12
---

usql prints a result as a table by default. A print option changes how it prints. `\pset` sets a print option, and `\pset` with no name lists every print option and its value. This page explains the print options that you need most.

::cast[Print a result as a table and as CSV, show one row in expanded mode, and change the time format.]{name="format-output"}

Each example on this page shows its output below it. The examples read the table `orders` of `shop.duckdb`, a DuckDB file that you can download below the recording. To run them, open the file with `usql shop.duckdb`. With no print option set, a result looks like this:

```sql
select item, qty from orders;
```

```output
     item     | qty
--------------+-----
 Green tea    |   2
 Coffee beans |   1
 Coffee beans |   3
 Cocoa        |   1
(4 rows)
```

usql keeps a print option until you change it or quit. Each example on this page starts with the default print options.

## Choose a format

`\pset format` sets the format of the output. These are the formats that you need most:

| Format      | What it prints                                          |
| ----------- | ------------------------------------------------------- |
| `aligned`   | a table with aligned columns. This is the default       |
| `unaligned` | the values of a row on one line, with `\|` between them |
| `csv`       | comma-separated values, with a header line              |
| `json`      | an array with one object for each row                   |
| `markdown`  | a table in Markdown                                     |
| `html`      | a table in HTML                                         |

usql has more formats. `\? variables` lists them with the other print options, and the [print options](/reference/settings/#print) of the reference describe each one.

### CSV

```sql
\pset format csv
select item, qty from orders;
```

```output
Output format is csv.
item,qty
"Green tea",2
"Coffee beans",1
"Coffee beans",3
Cocoa,1
```

### JSON

```sql
\pset format json
select item, qty from orders;
```

```output
Output format is json.
[{"item":"Green tea","qty":2},{"item":"Coffee beans","qty":1},{"item":"Coffee beans","qty":3},{"item":"Cocoa","qty":1}]
```

### Markdown

```sql
\pset format markdown
select item, qty from orders;
```

```output
Output format is markdown.
|     item     | qty |
|:-------------|----:|
| Green tea    |   2 |
| Coffee beans |   1 |
| Coffee beans |   3 |
| Cocoa        |   1 |
```

### HTML

```sql
\pset format html
select item, qty from orders where id = 3;
```

```output
Output format is html.
<table border="1">
  <tr>
    <th align="center">item</th>
    <th align="center">qty</th>
  </tr>
  <tr valign="top">
    <td align="left">Coffee beans</td>
    <td align="right">3</td>
  </tr>
</table>
<p>(1 row)<br />
</p>
```

### Unaligned

`\a` switches between `aligned` and `unaligned`, as `\pset format` does:

```sql
\a
select item, qty from orders;
```

```output
Output format is unaligned.
item|qty
Green tea|2
Coffee beans|1
Coffee beans|3
Cocoa|1
(4 rows)
```

## Show one row at a time

`\x` turns expanded mode on and off. In expanded mode, usql prints each row as a list of its columns, one column on each line. A wide row is easier to read this way:

```sql
\x
select * from orders where id = 3;
```

```output
Expanded display is on.
-[ RECORD 1 ]------------------
id        | 3
item      | Coffee beans
qty       | 3
placed_at | 2026-11-03 08:05:00
```

`\x auto` uses expanded mode only when a result is too wide for the terminal.

To print only one result in expanded mode, end the query with `\gx` in place of the semicolon:

```sql
select item, qty from orders where id = 3 \gx
select item, qty from orders where id = 3;
```

```output
-[ RECORD 1 ]------
item | Coffee beans
qty  | 3

     item     | qty
--------------+-----
 Coffee beans |   3
(1 row)
```

## Print the rows only

`\t` turns off the names of the columns and the row count at the end, and turns them on again. It helps when another program reads the output:

```sql
\t
select item, qty from orders;
```

```output
Tuples only is on.
 Green tea    |   2
 Coffee beans |   1
 Coffee beans |   3
 Cocoa        |   1
```

## Show NULL values

usql prints a `NULL` value as an empty cell. To tell a `NULL` value from an empty string, set the text that it prints:

```sql
select 1 as id, null as note, '' as empty;
\pset null '(null)'
select 1 as id, null as note, '' as empty;
```

```output
 id | note | empty
----+------+-------
  1 |      |
(1 row)

Null display is "(null)".
 id |  note  | empty
----+--------+-------
  1 | (null) |
(1 row)
```

## Lines and borders

`\pset border` sets the border of a table: `0`, `1` or `2`. The default is `1`. This is a table with no border:

```sql
\pset border 0
select item, qty from orders;
```

```output
Border style is 0.
    item     qty
------------ ---
Green tea      2
Coffee beans   1
Coffee beans   3
Cocoa          1
(4 rows)
```

`\pset border 2` draws a line around the table too:

```sql
\pset border 2
select item, qty from orders;
```

```output
Border style is 2.
+--------------+-----+
|     item     | qty |
+--------------+-----+
| Green tea    |   2 |
| Coffee beans |   1 |
| Coffee beans |   3 |
| Cocoa        |   1 |
+--------------+-----+
(4 rows)
```

`\pset linestyle unicode` draws the lines with box characters in place of `-`, `|` and `+`:

```sql
\pset border 2
\pset linestyle unicode
select item, qty from orders;
```

```output
Border style is 2.
Line style is unicode.
┌──────────────┬─────┐
│     item     │ qty │
├──────────────┼─────┤
│ Green tea    │   2 │
│ Coffee beans │   1 │
│ Coffee beans │   3 │
│ Cocoa        │   1 │
└──────────────┴─────┘
(4 rows)
```

## The pager

A pager is a program, such as `less`, that shows long text one screen at a time. If a result is taller or wider than the terminal, usql sends it to the pager.

The `pager` print option controls this:

| Value    | What usql does                                           |
| -------- | -------------------------------------------------------- |
| `on`     | uses the pager when the result does not fit the terminal |
| `off`    | never uses the pager                                     |
| `always` | uses the pager for every result                          |

```sql
\pset pager off
```

```output
Pager usage is off.
```

The pager program is a setting of usql. Its default comes from the `PAGER` environment variable. If `PAGER` is not set, usql uses `less` or `more`. To use another program, set it with `\uset`:

```sql
\uset pager 'less -S'
```

```output
pager is "less -S"
```

## Time formats

usql prints a date or a time as `psql` does by default:

```sql
select id, placed_at from orders;
```

```output
 id |      placed_at
----+---------------------
  1 | 2026-11-02 09:15:00
  2 | 2026-11-02 10:40:00
  3 | 2026-11-03 08:05:00
  4 | 2026-11-04 16:30:00
(4 rows)
```

`\pset time` sets another format:

```sql
\pset time '2006-01-02 15:04'
select id, placed_at from orders;
```

```output
Time display is "2006-01-02 15:04" ("2006-01-02 15:04").
 id |    placed_at
----+------------------
  1 | 2026-11-02 09:15
  2 | 2026-11-02 10:40
  3 | 2026-11-03 08:05
  4 | 2026-11-04 16:30
(4 rows)
```

The format is a layout of the Go programming language. You write the reference time, Monday, January 2, 2006 at 15:04:05, in the form that you want to see. For example, `'Jan 2, 2006'` prints `Nov 2, 2026`.

`\pset time` also takes the name of a format of Go, such as `RFC1123` or `Kitchen`. `\pset time` prints the layout of the name:

```sql
\pset time Kitchen
select id, placed_at from orders;
```

```output
Time display is "Kitchen" ("3:04PM").
 id | placed_at
----+-----------
  1 | 9:15AM
  2 | 10:40AM
  3 | 8:05AM
  4 | 4:30PM
(4 rows)
```

These are all of the names. This loop of the shell prints the same time in each of them:

```sh
for name in ANSIC UnixDate RubyDate RFC822 RFC822Z RFC850 RFC1123 RFC1123Z \
  RFC3339 RFC3339Nano Kitchen Stamp StampMilli StampMicro StampNano; do
  usql -A -t -P time=$name -c "select '$name', placed_at from orders where id = 1" shop.duckdb
done
```

```output
ANSIC|Mon Nov  2 09:15:00 2026
UnixDate|Mon Nov  2 09:15:00 UTC 2026
RubyDate|Mon Nov 02 09:15:00 +0000 2026
RFC822|02 Nov 26 09:15 UTC
RFC822Z|02 Nov 26 09:15 +0000
RFC850|Monday, 02-Nov-26 09:15:00 UTC
RFC1123|Mon, 02 Nov 2026 09:15:00 UTC
RFC1123Z|Mon, 02 Nov 2026 09:15:00 +0000
RFC3339|2026-11-02T09:15:00Z
RFC3339Nano|2026-11-02T09:15:00Z
Kitchen|9:15AM
Stamp|Nov  2 09:15:00
StampMilli|Nov  2 09:15:00.000
StampMicro|Nov  2 09:15:00.000000
StampNano|Nov  2 09:15:00.000000000
```

`\pset timezone` sets the time zone that usql prints a time in, such as `UTC` or `Europe/Berlin`. It changes only a value that has a time zone, such as a `timestamptz`:

```sql
\pset timezone UTC
select timestamptz '2026-11-02 09:15:00+00' as placed_at;
\pset timezone Europe/Berlin
select timestamptz '2026-11-02 09:15:00+00' as placed_at;
```

```output
Time zone is "UTC".
       placed_at
------------------------
 2026-11-02 09:15:00+00
(1 row)

Time zone is "Europe/Berlin".
       placed_at
------------------------
 2026-11-02 10:15:00+01
(1 row)
```

## Formats on the command line

Options of the command line set the format for one run, as `\pset` does. They help when a script or another program reads the output:

| Option | What it does |
| --- | --- |
| `-C` (`--csv`) | prints CSV |
| `-J` (`--json`) | prints JSON |
| `-A` (`--no-align`) | prints the `unaligned` format |
| `-t` (`--tuples-only`) | prints the rows only, as `\t` does |
| `-x` (`--expanded`) | turns on expanded mode, as `\x` does |
| `-P NAME=VALUE` | sets any print option, as `\pset` does |

```sh
usql -C -c 'select item, qty from orders' shop.duckdb
```

```output
item,qty
"Green tea",2
"Coffee beans",1
"Coffee beans",3
Cocoa,1
```

```sh
usql -A -t -c 'select count(*) from orders' shop.duckdb
```

```output
4
```

```sh
usql -P border=2 -c 'select item, qty from orders' shop.duckdb
```

```output
+--------------+-----+
|     item     | qty |
+--------------+-----+
| Green tea    |   2 |
| Coffee beans |   1 |
| Coffee beans |   3 |
| Cocoa        |   1 |
+--------------+-----+
(4 rows)
```

`usql --help` lists every option. [Export a query to CSV](/recipes/export-csv/) shows a full example.

## Set the print options at each start

To use the same print options in each session, put the `\pset` commands in the startup script `init.sql`. [Configure usql](/guides/configure/#where-the-files-are) says where the file is.
