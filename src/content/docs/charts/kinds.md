---
title: The kinds of charts
description: Draw bars, lines, areas, points, histograms, heatmaps, box plots and candlesticks with \chart, and name the columns of each.
sidebar:
  order: 3
---

The option `type` of `\chart` sets the kind of the chart, and other options name its columns. `\chart help` lists all of them.

| Kind | Columns | Use it for |
| --- | --- | --- |
| `bar` | `x`, `y`, `color` | a number for each label |
| `line` | `x`, `y`, `color` | a number over time |
| `area` | `x`, `y`, `color` | the parts of a total over time |
| `scatter` | `x`, `y`, `color` | two numbers against each other |
| `histogram` | `x`, `color` | how often the values of a column occur |
| `heatmap` | `x`, `y`, `value` | a number for each pair of labels |
| `boxplot` | `x`, `y` | how the values of a column spread |
| `candlestick` | `x`, `open`, `high`, `low`, `close`, `volume` | prices |

The examples on this page read the Northwind database. To run them now, [open usql in your browser](/start/try/), type `usql northwind.db`, and then `\i charts.sql`.

## Name the columns

Write the name of a column after the option, as in `x=month y=sales`. usql finds a column that you do not name when only one column can take its place. If the choice is not clear, usql prints an error that lists the columns, and draws nothing:

```
error: \chart: type=scatter needs x and y: name them, as in x=NAME: the columns are a, b, c
```

## Bars

`orient=horizontal` draws the bars from left to right, which gives long labels their room.

```sql
select c.category_name as category, round(sum(d.unit_price * d.quantity)) as sales
from order_details d
join products p on p.product_id = d.product_id
join categories c on c.category_id = p.category_id
group by 1 order by 2 desc
\chart title='Sales of each category' orient=horizontal size=700x340
```

![A bar chart from left to right of the sales of each category. Beverages is first and Produce is near the end.](/charts/kinds/bar.svg)

`stack=on` puts the series on top of each other, and `stack=share` shows each one as a share of its label. `color` makes one series for each value of a column:

```sql
select o.ship_country as country, strftime('%Y', o.order_date) as year, count(*) as orders
from orders o
where o.ship_country in ('USA', 'Germany', 'Brazil', 'France', 'UK')
group by 1, 2 order by 1, 2
\chart type=bar x=country y=orders color=year stack=share title='Orders of each year' size=700x340
```

![A bar chart of the share of 1996, 1997 and 1998 in the orders of five countries. 1997 has the largest share.](/charts/kinds/share.svg)

## Lines and areas

A column of dates in order gives an axis of time, so the chart shows a gap in the dates with its true width.

```sql
select date(o.order_date, 'start of month') as month, round(sum(d.unit_price * d.quantity)) as sales
from orders o join order_details d on d.order_id = o.order_id
group by 1 order by 1
\chart type=line title='Sales of each month' size=700x340
```

![A line chart of the sales of each month from July 1996 to May 1998. The sales go up until April 1998.](/charts/kinds/line.svg)

`type=area` fills the space below the line. The areas of more than one series are on top of each other. `stack=off` draws each one from zero.

## Points

A scatter chart has one point for each row. This result has two numbers and one column of labels, so usql needs no names: the numbers are `x` and `y`, and the labels give the color.

```sql
select p.unit_price as price, p.units_in_stock as stock, c.category_name as category
from products p join categories c on c.category_id = p.category_id
\chart type=scatter title='The price and the stock of each product' size=700x400
```

![A scatter chart of the price and the stock of each product, with a color for each category. Most products cost less than 50.](/charts/kinds/scatter.svg)

## A histogram

A histogram puts the values of a column in steps of one size, and counts the values of each step. `bins` is the largest number of steps, and usql picks a round size.

```sql
select freight from orders where freight < 300
\chart type=histogram bins=30 title='What the freight of an order costs' size=700x340
```

![A histogram of the freight of the orders. Most orders cost less than 50, and the counts fall as the freight rises.](/charts/kinds/histogram.svg)

## A heatmap

A heatmap has one cell for each row, and a number gives its color. The query must return one row for each cell. If it returns two, usql prints an error that names the cell.

```sql
select strftime('%Y', order_date) as year, strftime('%m', order_date) as month, count(*) as orders
from orders group by 1, 2 order by 1, 2
\chart type=heatmap x=month y=year value=orders title='Orders of each month' size=700x280
```

![A heatmap of the orders of each month from 1996 to 1998. The first months of 1998 are the darkest.](/charts/kinds/heatmap.svg)

## A box plot

The box goes from the first quartile to the third, and the line in it is the median. The points are values far from the box.

```sql
select c.category_name as category, p.unit_price as price
from products p join categories c on c.category_id = p.category_id
where p.unit_price < 150
order by 1
\chart type=boxplot orient=horizontal title='The prices of each category' size=700x380
```

![A box plot of the prices of the products in each category. Meat and poultry has the widest spread.](/charts/kinds/boxplot.svg)

## Candlesticks

`type=candlestick` finds the columns `open`, `high`, `low` and `close` by their names, and `volume` when the result has it. A hollow body is a rise, and a filled body is a fall. In DuckDB:

```sql
set force_download = true;
select "timestamp" as day, open, high, low, close, volume
from read_csv('https://www.alphavantage.co/query?function=TIME_SERIES_DAILY&symbol=IBM&apikey=demo&datatype=csv')
order by day
\chart type=candlestick title=IBM
```

[Live prices](/charts/live-prices/) draws the same prices with a Vega-Lite file, and adds a moving average.

## Change more than the options do

`\chart source` prints the [Vega-Lite](/charts/vega-lite/) file of a chart, and draws nothing. Save it, change it, and draw it with `spec`:

```sql
select freight from orders
\chart type=histogram source file=freight.json
```

Move `freight.json` to your [`charts` directory](/charts/vega-lite/#the-charts-directory), and use `\chart spec=freight` with the same query.
