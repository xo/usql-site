create table central_park as
select "DATE"::date as date, "TMAX"::double as high, "TMIN"::double as low, "PRCP"::double as rain
from read_csv('https://www.ncei.noaa.gov/access/services/data/v1?dataset=daily-summaries&stations=USW00094728&startDate=1996-01-01&endDate=2026-12-31&dataTypes=TMAX,TMIN,PRCP&format=csv&units=metric');

with past as (
  select strftime(date, '%m-%d') as md, max(high) as record_high, min(low) as record_low,
    avg(high) as usual_high, avg(low) as usual_low
  from central_park where date < '2026-01-01' group by md
)
select date::varchar as day, high, low, record_high, record_low, usual_high, usual_low,
  sum(rain) over (order by date) as rain_total,
  (high > record_high or low < record_low)::int as is_record,
  case when high > record_high then high when low < record_low then low end as record_mark,
  case when high = max(high) over () then high || ' °C' else '' end as note
from central_park join past on md = strftime(date, '%m-%d')
where date >= '2026-01-01'
order by date
\chart spec=weather file=weather.svg
