select strftime(tpep_pickup_datetime, '%a') as day,
  hour(tpep_pickup_datetime) as hour,
  count(*) / count(distinct tpep_pickup_datetime::date) as trips
from read_parquet('https://d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_2024-01.parquet')
where tpep_pickup_datetime >= '2024-01-01' and tpep_pickup_datetime < '2024-02-01'
group by all
order by hour
\chart spec=taxi file=taxi.svg
