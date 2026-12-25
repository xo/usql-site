-- charts.sql draws a chart of each kind from the Northwind database. Run it
-- at the prompt of usql:
--
--   usql northwind.db
--   \i charts.sql
--
-- \chart help lists the options. Scroll up to see every chart.

-- bars: the first column has the labels, and the numbers are the bars
select c.category_name as category, round(sum(d.unit_price * d.quantity)) as sales
from order_details d
join products p on p.product_id = d.product_id
join categories c on c.category_id = p.category_id
group by 1 order by 2 desc
\chart title='Sales of each category' orient=horizontal size=700x340

-- a line over time
select date(o.order_date, 'start of month') as month, round(sum(d.unit_price * d.quantity)) as sales
from orders o join order_details d on d.order_id = o.order_id
group by 1 order by 1
\chart type=line title='Sales of each month' size=700x340

-- shares of a total, with one color for each year
select o.ship_country as country, strftime('%Y', o.order_date) as year, count(*) as orders
from orders o
where o.ship_country in ('USA', 'Germany', 'Brazil', 'France', 'UK')
group by 1, 2 order by 1, 2
\chart type=bar x=country y=orders color=year stack=share title='Orders of each year' size=700x340

-- a point for each product
select p.unit_price as price, p.units_in_stock as stock, c.category_name as category
from products p join categories c on c.category_id = p.category_id
\chart type=scatter title='The price and the stock of each product' size=700x400

-- how often a value occurs
select freight from orders where freight < 300
\chart type=histogram bins=30 title='What the freight of an order costs' size=700x340

-- a color for each pair of labels
select strftime('%Y', order_date) as year, strftime('%m', order_date) as month, count(*) as orders
from orders group by 1, 2 order by 1, 2
\chart type=heatmap x=month y=year value=orders title='Orders of each month' size=700x280

-- the spread of a number, for each label
select c.category_name as category, p.unit_price as price
from products p join categories c on c.category_id = p.category_id
where p.unit_price < 150
order by 1
\chart type=boxplot orient=horizontal title='The prices of each category' size=700x380
