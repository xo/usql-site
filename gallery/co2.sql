create table co2 as
select make_date(year, month, 1) as date,
  strftime(make_date(year, month, 1), '%b') as month,
  average as co2,
  deseasonalized as trend,
  average - deseasonalized as season
from read_csv('https://gml.noaa.gov/webdata/ccgg/trends/co2/co2_mm_mlo.csv', comment = '#');

select date, co2 from co2 order by date
\chart spec=co2-1 size=760x360 file=co2-1.svg
\chart spec=co2-2 size=760x360 file=co2-2.svg
select date, co2, trend from co2 order by date
\chart spec=co2-3 size=760x360 file=co2-3.svg
\chart spec=co2-4 size=760x360 file=co2-4.svg
select date, month, co2, trend, season from co2 order by date
\chart spec=co2-5 file=co2-5.svg
