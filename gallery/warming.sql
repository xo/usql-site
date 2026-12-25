with wide as (
  select * from read_csv('https://data.giss.nasa.gov/gistemp/tabledata_v4/GLB.Ts+dSST.csv', skip = 1, all_varchar = true)
)
select "Year"::int as year, month, try_cast(value as double) as anomaly
from (unpivot wide on "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec" into name month value value)
where try_cast(value as double) is not null
order by year
\chart spec=warming file=warming.svg
