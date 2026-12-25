---
title: Entity relationship diagrams
description: Draw the tables of a schema and the foreign keys between them with \erd, and write the diagram to a PNG or SVG file.
sidebar:
  order: 11
---

`\erd` draws an entity relationship diagram of the tables of a schema. Each table is a box with its columns, their types and their keys. Each foreign key is a line between two tables. usql draws the diagram with the same renderer as `\chart`.

::cast[Draw the diagram of a small library database, write it to a PNG file and to SVG files, and print its Mermaid source.]{name="erd"}

The examples use a SQLite database of a small library, with four tables: `authors`, `books`, `members` and `loans`. A book has an author, and a loan is a book that a member took. Download `library.sql` or `library.db` under the recording, and open the database:

```sh
usql library.db
```

## Draw the diagram

`\erd` takes no query. It reads the tables of the schema that the connection uses by default, such as `main` on SQLite or the first schema of the search path on PostgreSQL. In a terminal that draws images, it draws the diagram in place:

```sql
\erd
```

![An entity relationship diagram of four tables. loans has a line to members and a line to books, and books has a line to authors. Each box lists the columns, their types, and PK or FK for the keys.](/charts/erd/library.svg)

`PK` marks a column of the primary key, and `FK` marks a column of a foreign key. The end of a line shows how many rows of each table it joins. In the diagram, an author has zero or more books, and each book has one author.

To draw the tables of another schema, name it with `schema`, as in `\erd schema=sales`. If the schema does not exist, or has no tables, `\erd` stops with an error, such as `\erd: no schema "sales"`.

## Save the diagram to a file

`file=NAME` writes the diagram to a file, and usql draws nothing in the terminal. The name chooses the format. A name that ends with `.png` gets a PNG image, and any other name gets SVG:

```sql
\erd file=library.png
\erd file=library.svg
```

usql writes the file, then prints `Wrote diagram to file "library.png".` This is the PNG file:

![The same diagram of the four tables of the library, as a PNG image.](/charts/erd/library.png)

`file=` needs no terminal graphics, as for a [chart](/charts/save-to-file/), so it also works in a script of `-f`.

## Mermaid and DOT

usql writes the diagram as text first, then draws the text. The text is a Mermaid `erDiagram` by default. `syntax=dot` writes a graph of Graphviz DOT instead, which has another layout:

```sql
\erd syntax=dot file=library-dot.svg
```

![The diagram of the library as a DOT graph, from left to right. Each table is a box with a row for each column, and each line starts at the row of the column of the foreign key.](/charts/erd/library-dot.svg)

## Write the source

`source` writes the text of the diagram, and does not draw it. With `file=`, the file holds the text:

```sql
\erd source
\erd syntax=dot source file=library.dot
```

A program that reads Mermaid or DOT, such as a Markdown page that shows Mermaid diagrams or the `dot` command of Graphviz, can draw the text. `source` needs no terminal graphics and no chart renderer.

## The options

The [reference of the meta commands](/reference/commands/#erd) lists `\erd`, and `\erd help` lists every option. `title`, `size`, `bg` and `file` work as for `\chart`. [Size, colors and titles](/charts/size-colors-titles/) shows them on a chart.

## Where the tables come from

usql reads the tables, the columns, the keys and the foreign keys with the library dbmeta, as the [describe commands](/guides/describe/#where-the-metadata-comes-from) do. `\erd` works only where dbmeta has the metadata for that database. If it does not, usql prints an error:

```txt
error: describe commands not supported by csvq driver
```
