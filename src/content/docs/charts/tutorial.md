---
title: "Tutorial: draw your own chart"
description: Go from a query to a finished Vega-Lite chart in five steps, with the CO₂ in the air since 1958 as the data.
sidebar:
  order: 8
---

This tutorial makes the chart below. It starts with four lines of JSON, and each step adds one idea. You need usql, and no database server.

![Two charts. The top one shows the CO₂ in the air at Mauna Loa from 1958 to 2026, which rises from 315 to 430 parts per million, with a dashed line at 400. The bottom one shows the difference from the trend in each month, highest in May and lowest in September and October.](/charts/gallery/co2-5.svg)

[Vega-Lite](https://vega.github.io/vega-lite/) is a language for charts. A Vega-Lite file says which column goes where, and usql draws the rows of your query with it. The [page on Vega-Lite files](/charts/vega-lite/) has the rules of `\chart spec=`.

## Load the data

DuckDB reads a file from the web in a query, and usql has DuckDB inside. Start usql with a DuckDB database in memory:

```sh
usql duckdb:
```

Then make a table from the measurements of the [NOAA Global Monitoring Laboratory](https://gml.noaa.gov/ccgg/trends/):

```sql
create table co2 as
select make_date(year, month, 1) as date,
  strftime(make_date(year, month, 1), '%b') as month,
  average as co2,
  deseasonalized as trend,
  average - deseasonalized as season
from read_csv('https://gml.noaa.gov/webdata/ccgg/trends/co2/co2_mm_mlo.csv', comment = '#');
```

The query does the work that a chart must not do:

- It makes a real date from the columns `year` and `month`.
- It gives each column a short name. The Vega-Lite file uses these names.
- It calculates `season`, the difference between a month and the trend.

The table also keeps the data in memory. usql can then draw a chart many times, and downloads the file once.

## Step 1. Say what goes where

usql reads Vega-Lite files from the directory `charts`, next to its `config.yaml`. On Linux, that is `~/.config/usql/charts`. Make the directory, and save this file in it as `co2-1.json`:

```json
{
  "mark": "line",
  "encoding": {
    "x": { "field": "date", "type": "temporal" },
    "y": { "field": "co2", "type": "quantitative" }
  }
}
```

A chart has a mark and an encoding. The `mark` is the shape to draw. The `encoding` gives a column to each channel, such as `x`, `y` or `color`. Each channel has a type:

| Type | Use it for |
| --- | --- |
| `quantitative` | a number, such as a price |
| `temporal` | a date or a time |
| `ordinal` | names with an order, such as the months |
| `nominal` | names with no order, such as countries |

Now draw it:

```sql
select date, co2 from co2 order by date
\chart spec=co2-1 size=760x360
```

![A thin line that rises slowly in the top third of an empty chart.](/charts/gallery/co2-1.svg)

The chart shows in the terminal when the terminal draws images. If yours does not, add `file=co2.svg` and open the file. The [first chart](/charts/first-chart/#when-usql-draws-nothing) page says which terminals draw images.

## Step 2. Give the data the space

Two thirds of the chart are empty, because Vega-Lite starts the y axis at zero. The CO₂ in the air was never near zero, so the axis does not need it. Save this as `co2-2.json`:

```json
{
  "mark": "line",
  "encoding": {
    "x": { "field": "date", "type": "temporal", "title": null },
    "y": {
      "field": "co2",
      "type": "quantitative",
      "title": "CO₂ (parts per million)",
      "scale": { "zero": false }
    }
  }
}
```

`"zero": false` lets the axis start near the lowest value. `title` names an axis, and `null` removes the name.

`\chart` with no new query draws the last query again:

```sql
\chart spec=co2-2 size=760x360
```

![The same line fills the chart. A wave for each year shows on the rise.](/charts/gallery/co2-2.svg)

Now the line shows two things: a rise, and a wave each year.

:::caution
Keep the zero for bars. A reader compares the length of a bar, and a bar that starts at 300 shows a wrong length.
:::

## Step 3. Put one line on another

A `layer` is a list of marks that share one pair of axes. This file draws the months as a thin pale line, and the trend as a thick dark line. Save it as `co2-3.json`:

```json
{
  "encoding": { "x": { "field": "date", "type": "temporal", "title": null } },
  "layer": [
    {
      "mark": { "type": "line", "strokeWidth": 1, "color": "#9db4d6" },
      "encoding": {
        "y": {
          "field": "co2",
          "type": "quantitative",
          "title": "CO₂ (parts per million)",
          "scale": { "zero": false }
        }
      }
    },
    {
      "mark": { "type": "line", "strokeWidth": 2.5, "color": "#1f4e8c" },
      "encoding": { "y": { "field": "trend", "type": "quantitative" } }
    }
  ]
}
```

Both layers use the `x` that is outside of `layer`. Each layer has its own `y`. The later layer is on top.

```sql
select date, co2, trend from co2 order by date
\chart spec=co2-3 size=760x360
```

![A dark line for the trend on top of a pale line for the months.](/charts/gallery/co2-3.svg)

## Step 4. Add a note

A line at 400 parts per million gives the reader a mark to measure with. It is not in the data of the query, so its layers bring their own `data`. Save this as `co2-4.json`:

```json
{
  "encoding": { "x": { "field": "date", "type": "temporal", "title": null } },
  "layer": [
    {
      "mark": { "type": "line", "strokeWidth": 1, "color": "#9db4d6" },
      "encoding": {
        "y": {
          "field": "co2",
          "type": "quantitative",
          "title": "CO₂ (parts per million)",
          "scale": { "zero": false }
        }
      }
    },
    {
      "mark": { "type": "line", "strokeWidth": 2.5, "color": "#1f4e8c" },
      "encoding": { "y": { "field": "trend", "type": "quantitative" } }
    },
    {
      "data": { "values": [{ "level": 400, "text": "400 ppm" }] },
      "mark": { "type": "rule", "strokeDash": [4, 4], "color": "#c8443c" },
      "encoding": { "x": null, "y": { "field": "level", "type": "quantitative" } }
    },
    {
      "data": { "values": [{ "level": 400, "text": "400 ppm" }] },
      "mark": {
        "type": "text",
        "align": "left",
        "dy": -8,
        "color": "#c8443c",
        "fontWeight": "bold"
      },
      "encoding": {
        "x": { "value": 6 },
        "y": { "field": "level", "type": "quantitative" },
        "text": { "field": "text" }
      }
    }
  ]
}
```

usql replaces the `data` of the whole chart with your rows. A layer that has its own `data` keeps it. `"x": null` takes away the shared `x`, so the rule goes across the chart.

```sql
\chart spec=co2-4 size=760x360
```

![The same chart with a dashed red line and the label 400 ppm. The trend crosses it in 2015.](/charts/gallery/co2-4.svg)

## Step 5. Add a second chart and a title

`vconcat` puts one chart below another. The second chart shows the mean of `season` for each month. The title says what the reader sees, and the subtitle says where the data comes from. Save this as `co2-5.json`:

```json
{
  "title": {
    "text": "The air holds over a third more CO₂ than in 1958",
    "subtitle": "Mean of each month at Mauna Loa, Hawaii, and the trend without the seasons. Source: NOAA GML"
  },
  "vconcat": [
    {
      "width": 760,
      "height": 300,
      "encoding": { "x": { "field": "date", "type": "temporal", "title": null } },
      "layer": [
        {
          "mark": { "type": "line", "strokeWidth": 1, "color": "#9db4d6" },
          "encoding": {
            "y": {
              "field": "co2",
              "type": "quantitative",
              "title": "CO₂ (parts per million)",
              "scale": { "zero": false }
            }
          }
        },
        {
          "mark": { "type": "line", "strokeWidth": 2.5, "color": "#1f4e8c" },
          "encoding": { "y": { "field": "trend", "type": "quantitative" } }
        },
        {
          "data": { "values": [{ "level": 400, "text": "400 ppm" }] },
          "mark": { "type": "rule", "strokeDash": [4, 4], "color": "#c8443c" },
          "encoding": { "x": null, "y": { "field": "level", "type": "quantitative" } }
        },
        {
          "data": { "values": [{ "level": 400, "text": "400 ppm" }] },
          "mark": {
            "type": "text",
            "align": "left",
            "dy": -8,
            "color": "#c8443c",
            "fontWeight": "bold"
          },
          "encoding": {
            "x": { "value": 6 },
            "y": { "field": "level", "type": "quantitative" },
            "text": { "field": "text" }
          }
        }
      ]
    },
    {
      "width": 760,
      "height": 120,
      "title": {
        "text": "CO₂ falls each summer, while the plants of the north grow",
        "anchor": "start",
        "fontSize": 13
      },
      "mark": { "type": "bar" },
      "encoding": {
        "x": {
          "field": "month",
          "type": "ordinal",
          "sort": [
            "Jan",
            "Feb",
            "Mar",
            "Apr",
            "May",
            "Jun",
            "Jul",
            "Aug",
            "Sep",
            "Oct",
            "Nov",
            "Dec"
          ],
          "title": null,
          "axis": { "labelAngle": 0 }
        },
        "y": {
          "aggregate": "mean",
          "field": "season",
          "type": "quantitative",
          "title": "Difference from the trend (ppm)"
        },
        "color": {
          "condition": { "test": "datum.mean_season > 0", "value": "#d9622b" },
          "value": "#1f6fb2"
        }
      }
    }
  ]
}
```

This file has three new things:

- `"aggregate": "mean"` calculates one bar for each month from the rows of all years.
- `sort` gives the order of the months. Without it, they are in the order of the alphabet.
- `condition` gives a color to the bars above zero, and another to the bars below.

```sql
select date, month, co2, trend, season from co2 order by date
\chart spec=co2-5
```

This is the chart at the top of the page. To keep it, add `file=co2.svg`.

## When a chart looks wrong

- **The chart is empty.** A `field` is not the name of a column. Names are case sensitive, and DuckDB keeps the case of a name in quotes. Run the query without `\chart` to see the names.
- **The dates are in a strange order.** The type is `nominal` or `ordinal`. Use `temporal`.
- **A line goes back and forth.** The rows of several groups are in one line. Give the column of the group to `color` or `detail`.
- **A number is drawn as a name.** One value in the column is not a number, so usql gives the column as text. Convert it in the query.
- **The bars are too high.** The query and the file both add up the rows. Do it in one of them.
- **The chart is slow.** The query gives too many rows. Count or group them in the query. A chart of a million rows shows no more than a chart of a thousand.

## Next

The [gallery](/charts/gallery/) has charts with maps, small multiples and heatmaps, and [Live prices](/charts/live-prices/) draws candlesticks. Each one has its files to download. The [documentation of Vega-Lite](https://vega.github.io/vega-lite/docs/) lists every mark and channel.

The files of this page: [co2.sql](/downloads/gallery/co2.sql), [co2-1.json](/downloads/gallery/co2-1.json), [co2-2.json](/downloads/gallery/co2-2.json), [co2-3.json](/downloads/gallery/co2-3.json), [co2-4.json](/downloads/gallery/co2-4.json), [co2-5.json](/downloads/gallery/co2-5.json). `usql -f co2.sql duckdb:` draws every step to a file.

Data: Lan, X., Tans, P. and Thoning, K.W., Trends in atmospheric CO₂, NOAA Global Monitoring Laboratory. The measurements from December 2022 to July 2023 come from the Maunakea Observatories, because a volcano stopped the work at Mauna Loa.
