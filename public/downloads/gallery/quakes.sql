select longitude, latitude, greatest(depth, 0) as depth, mag,
  case when longitude < -20 then longitude + 360 else longitude end as lon_pacific
from read_csv('https://earthquake.usgs.gov/earthquakes/feed/v1.0/summary/4.5_month.csv')
where type = 'earthquake'
order by mag desc
\chart spec=quakes file=quakes.svg
