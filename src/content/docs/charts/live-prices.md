---
title: Live prices
description: Read the prices of a stock from the web in a query, and draw them as candlesticks with the volume and a moving average.
sidebar:
  order: 9
---

A candlestick shows the prices of one period. The thin line goes from the lowest price to the highest. The body goes from the first price to the last. usql can read the prices from the web and draw them with one script, and no other program.

## The prices of a stock

![Candlesticks of the daily prices of IBM from August to December, with a line for the mean of 20 sessions and bars for the volume below.](/charts/gallery/stock.svg)

[Alpha Vantage](https://www.alphavantage.co/documentation/#daily) gives the daily prices of a stock as CSV. This script reads them, and draws up to 100 sessions with the volume and the mean of 20 sessions:

```sql
\set symbol IBM
\set key demo
set force_download = true;
with prices as (
  select "timestamp" as day, open, high, low, close, volume
  from read_csv('https://www.alphavantage.co/query?function=TIME_SERIES_DAILY&symbol='
    || :'symbol' || '&apikey=' || :'key' || '&datatype=csv')
  where volume > 0
), sessions as (
  select *, avg(close) over (order by day rows 19 preceding) as mean,
    row_number() over (order by day) as session
  from prices
)
select :'symbol' as symbol, day as date, open, high, low, close, volume,
  case when session >= 20 then mean end as average,
  case when close >= open then 'up' else 'down' end as move
from sessions
order by day
\chart spec=stock file=stock.svg
```

Download [stock.json](/downloads/gallery/stock.json) to your `charts` directory, and [stock.sql](/downloads/gallery/stock.sql) to the current directory. The key `demo` works only for `IBM`:

```sh
usql -f stock.sql duckdb:
```

The picture shows the data of 26 December 2026. Your chart has the data of today.

For another stock, [get a free key](https://www.alphavantage.co/support/#api-key), and change `symbol` and `key` in the script. Do not share a script that has your key in it. The [terms of Alpha Vantage](https://www.alphavantage.co/terms_of_service/) say how you can use its data.

In a terminal that draws images, remove `file=stock.svg` from the script and run it at the prompt with `\i stock.sql`.

The service can send a row for a holiday, with a volume of 0. `where volume > 0` leaves it out.

`set force_download = true` makes DuckDB read the file with one request. Without it, DuckDB sends several requests, and a service with a limit can refuse them.

If the query says that the column `timestamp` does not exist, the service sent a message in place of the prices. To read the message, use `read_text` with the same address:

```sql
select content from read_text('https://www.alphavantage.co/query?function=TIME_SERIES_DAILY&symbol=IBM&apikey=demo&datatype=csv');
```

## What makes the chart easy to read

```json
{
  "title": {
    "text": "Daily prices, with the volume below",
    "subtitle": "Hollow: up. Filled: down. The line is the mean of 20 sessions. Source: Alpha Vantage"
  },
  "spacing": 6,
  "vconcat": [
    {
      "width": 860,
      "height": 330,
      "encoding": {
        "x": {
          "field": "date",
          "type": "ordinal",
          "title": null,
          "axis": {
            "labels": false,
            "ticks": false,
            "grid": false,
            "labelAngle": 0,
            "labelOverlap": "greedy",
            "labelSeparation": 26,
            "labelExpr": "utcFormat(toDate(datum.value), '%b %d')"
          },
          "scale": { "paddingInner": 0.3 }
        },
        "color": {
          "field": "move",
          "type": "nominal",
          "legend": null,
          "scale": { "domain": ["up", "down"], "range": ["#1f6fb2", "#d9622b"] }
        }
      },
      "layer": [
        {
          "transform": [{ "aggregate": [], "groupby": ["symbol"] }],
          "mark": { "type": "text", "align": "left", "baseline": "top", "fontSize": 22, "fontWeight": "bold" },
          "encoding": {
            "x": { "value": 8 },
            "y": { "value": 8 },
            "color": { "value": "#5f6b7d" },
            "text": { "field": "symbol" }
          }
        },
        {
          "mark": { "type": "rule", "strokeWidth": 1.2 },
          "encoding": {
            "y": {
              "type": "quantitative",
              "scale": { "zero": false },
              "field": "low",
              "title": "US dollars",
              "axis": { "orient": "right" }
            },
            "y2": { "field": "high" }
          }
        },
        {
          "transform": [{ "filter": "datum.move == 'up'" }],
          "mark": {
            "type": "bar",
            "fill": "#ffffff",
            "strokeWidth": 1.4,
            "cornerRadius": 0,
            "minBandSize": 3
          },
          "encoding": {
            "y": { "type": "quantitative", "scale": { "zero": false }, "field": "open" },
            "y2": { "field": "close" },
            "stroke": {
              "field": "move",
              "type": "nominal",
              "legend": null,
              "scale": { "domain": ["up", "down"], "range": ["#1f6fb2", "#d9622b"] }
            }
          }
        },
        {
          "transform": [{ "filter": "datum.move == 'down'" }],
          "mark": { "type": "bar", "strokeWidth": 1.4, "cornerRadius": 0 },
          "encoding": {
            "y": { "type": "quantitative", "scale": { "zero": false }, "field": "open" },
            "y2": { "field": "close" },
            "stroke": {
              "field": "move",
              "type": "nominal",
              "legend": null,
              "scale": { "domain": ["up", "down"], "range": ["#1f6fb2", "#d9622b"] }
            }
          }
        },
        {
          "mark": { "type": "line", "strokeWidth": 2, "color": "#414a5b", "interpolate": "linear" },
          "encoding": {
            "y": { "type": "quantitative", "scale": { "zero": false }, "field": "average" },
            "color": { "value": "#414a5b" }
          }
        }
      ]
    },
    {
      "width": 860,
      "height": 80,
      "mark": { "type": "bar", "cornerRadius": 0 },
      "encoding": {
        "x": {
          "field": "date",
          "type": "ordinal",
          "title": null,
          "axis": {
            "labels": true,
            "ticks": true,
            "grid": false,
            "labelAngle": 0,
            "labelOverlap": "greedy",
            "labelSeparation": 26,
            "labelExpr": "utcFormat(toDate(datum.value), '%b %d')"
          },
          "scale": { "paddingInner": 0.3 }
        },
        "y": {
          "field": "volume",
          "type": "quantitative",
          "title": "Volume",
          "axis": { "orient": "right", "format": "~s", "tickCount": 2 }
        },
        "color": {
          "field": "move",
          "type": "nominal",
          "legend": null,
          "scale": { "domain": ["up", "down"], "range": ["#1f6fb2", "#d9622b"] }
        }
      }
    }
  ]
}
```

- **No gaps for weekends.** The dates are `ordinal`, so each session has the same width. A `temporal` axis has a hole for each weekend.
- **Two signs for the direction.** A body is hollow when the price goes up, and filled when it goes down. Blue and orange differ for a reader who cannot tell red from green.
- **The axis does not start at zero.** `"zero": false` gives the space to the prices. The volume is a bar, so it does start at zero.
- **The volume has its own chart.** Two scales in one chart suggest a relation that the data does not have.
- **The mean starts late.** The first 19 sessions have no mean of 20 sessions, so the query gives NULL and the line starts after them.

## A chart with no key

This chart shows the yield of the 10-year bond of the United States, with one candlestick for each week. The [US Department of the Treasury](https://home.treasury.gov/resource-center/data-chart-center/interest-rates/TextView?type=daily_treasury_yield_curve) publishes one value for each day, and the data needs no key.

![Candlesticks of the 10-year US Treasury yield for 80 weeks, with a line for the mean of 10 weeks.](/charts/gallery/yield.svg)

```sql
with days as (
  select "Date"::date as day, "10 Yr" as yield
  from read_csv([
    'https://home.treasury.gov/resource-center/data-chart-center/interest-rates/daily-treasury-rates.csv/2025/all?type=daily_treasury_yield_curve&field_tdr_date_value=2025&_format=csv',
    'https://home.treasury.gov/resource-center/data-chart-center/interest-rates/daily-treasury-rates.csv/2026/all?type=daily_treasury_yield_curve&field_tdr_date_value=2026&_format=csv'
  ], union_by_name = true, dateformat = '%m/%d/%Y')
), weeks as (
  select date_trunc('week', day) as week, arg_min(yield, day) as open,
    max(yield) as high, min(yield) as low, arg_max(yield, day) as close
  from days group by all
)
select week::date::varchar as date, open, high, low, close,
  avg(close) over (order by week rows 9 preceding) as average,
  case when close >= open then 'up' else 'down' end as move
from weeks qualify row_number() over (order by week desc) <= 80
order by week
\chart spec=yield file=yield.svg
```

The query turns the values of the days into weeks. `arg_min(yield, day)` gives the value of the first day, and `arg_max(yield, day)` gives the value of the last day.

To draw it, download [yield.json](/downloads/gallery/yield.json) to your [`charts` directory](/charts/vega-lite/#the-charts-directory) and [yield.sql](/downloads/gallery/yield.sql) to the current directory. Then run the script:

```sh
usql -f yield.sql duckdb:
```

The picture shows the data of 26 December 2026. Your chart has the data of today.
