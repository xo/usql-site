---
title: Syntax highlighting
description: Choose the colors of the SQL that you type, or turn them off.
sidebar:
  order: 7
---

usql colors the SQL and the meta commands as you type them. It reads each statement in the grammar of the database that it is connected to. A style sets the colors. The default style is `onedark`.

::cast[The same statement in the styles onedark, dracula and catppuccin-mocha, and then with no highlighting.]{name="syntax-highlighting"}

## Choose a style

`\? styles` lists the names of the styles, and names the style in use. `\config editor.style` changes the style at once:

```sql
\config editor.style dracula
```

To keep a style, put it in the `editor` section of `config.yaml`:

```yaml
editor:
  style: dracula
```

[Configure usql](/guides/configure/) says where `config.yaml` is. A style can also be the path of a style file of transit. A relative path is relative to the directory of `config.yaml`.

## Change the color of one kind of word

`editor.styles` holds the style of one kind of word, by the capture name of the grammar, such as `keyword`, `string` or `comment`. It wins over the style:

```yaml
editor:
  style: dracula
  styles:
    keyword: 'bold #ff79c6'
    comment: 'italic #6272a4'
```

A value is a color and the words `bold`, `italic` and `underline`. An empty value takes the color off. `\config editor.styles.NAME` changes one of them in a session:

```sql
\config editor.styles.keyword 'bold #ff0000'
```

## The keys

| Key | What it does |
| --- | --- |
| `editor.color` | turns highlighting on or off. The default is `true` |
| `editor.style` | the name of the style, or the path of a style file. The default is `onedark` |
| `editor.styles` | the style of one kind of word, over `editor.style` |

The terminal decides how many colors usql draws. `\p`, `\sv` and `\sf` print in the same colors.

## Turn highlighting off

```sql
\config editor.color off
```

The `NO_COLOR` environment variable also turns the colors off.
