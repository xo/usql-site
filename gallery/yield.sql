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
