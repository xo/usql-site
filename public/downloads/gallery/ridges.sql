select month("DATE") as month, strftime("DATE", '%b') as name, "TMAX" as high,
  avg("TMAX") over (partition by month("DATE")) as mean
from read_csv('https://www.ncei.noaa.gov/access/services/data/v1?dataset=daily-summaries&stations=USW00094728&startDate=1996-01-01&endDate=2025-12-31&dataTypes=TMAX&format=csv&units=metric',
  types = {'DATE': 'DATE', 'TMAX': 'DOUBLE'})
where "TMAX" is not null
order by "DATE"
\chart spec=ridges file=ridges.svg
