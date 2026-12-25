with ice as (
  select "Year"::int as year, make_date(2024, "Month"::int, "Day"::int) as day, "Extent"::double as extent
  from read_csv('https://noaadata.apps.nsidc.org/NOAA/G02135/north/daily/data/N_seaice_extent_daily_v4.0.csv',
    skip = 2, header = false, names = ['Year', 'Month', 'Day', 'Extent', 'Missing', 'Source'], all_varchar = true)
)
select year, day::varchar as day, extent,
  case when (year = 2012 and extent = min(extent) over (partition by year))
      or (year = 2026 and day = '2024-03-01')
    then year || ': ' || extent::decimal(4, 1) else '' end as label
from ice where year >= 1979 and day(day) % 3 = 1
order by year, day
\chart spec=ice file=ice.svg
