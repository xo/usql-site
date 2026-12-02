-- The sales of each month, and the cups of each hour.
select month, coffee, tea, cocoa from sales order by month_no
\chart title='Cups sold' file=sales.svg
select hour, cups from hours order by hour
\chart title='Cups by hour' file=hours.svg
