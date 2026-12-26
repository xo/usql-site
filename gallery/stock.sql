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
