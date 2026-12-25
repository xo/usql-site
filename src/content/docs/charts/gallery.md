---
title: Gallery
description: Charts of real data that usql reads from the web and draws with one script, each with its query and its Vega-Lite file.
sidebar:
  order: 10
---

Each chart on this page is one SQL script and one [Vega-Lite file](/charts/vega-lite/). usql reads the data from the web, with DuckDB in memory, and draws the chart itself. There is no server, no browser and no other program.

To draw one, download its two files. Put the `.json` file in your [`charts` directory](/charts/vega-lite/#the-charts-directory), and run the script:

```sh
usql -f quakes.sql duckdb:
```

usql writes `quakes.svg`. To see the chart in a terminal that draws images, remove `file=quakes.svg` from the script and run it at the prompt with `\i quakes.sql`.

The pictures show the data of 26 December 2026. A script reads the data of today, so your chart can differ. The [tutorial](/charts/tutorial/) shows how to write such a file, and [Live prices](/charts/live-prices/) has candlesticks.

## A map of the earthquakes of the last month

Where the plates of the earth meet, the ground moves. The map puts each earthquake in its place, and the chart below it shows the same earthquakes from the side. The deepest ones are near Fiji, where one plate goes down below another.

![A map of the world with the Pacific in the center. The earthquakes follow the edge of the Pacific. Below it, a chart of the depth shows most of them near the surface, and a group 600 kilometers down.](/charts/gallery/quakes.svg)

```sql
select longitude, latitude, greatest(depth, 0) as depth, mag,
  case when longitude < -20 then longitude + 360 else longitude end as lon_pacific
from read_csv('https://earthquake.usgs.gov/earthquakes/feed/v1.0/summary/4.5_month.csv')
where type = 'earthquake'
order by mag desc
\chart spec=quakes file=quakes.svg
```

The [US Geological Survey](https://earthquake.usgs.gov/earthquakes/feed/v1.0/csv.php) writes the file again each minute. The Vega-Lite file holds the outlines of the land from [Natural Earth](https://www.naturalearthdata.com/), and draws the points with `longitude` and `latitude`. Both are in the public domain.

Download [quakes.sql](/downloads/gallery/quakes.sql) and [quakes.json](/downloads/gallery/quakes.json).

## The spread of the temperatures of each month

Each hill shows how often the afternoons of a month reach a temperature. The hills of the summer are narrow and high, because one July day is much like another. The winter can bring anything.

![Twelve overlapping hills, one for each month, in blue for the winter and red for the summer. They move right to the summer and back.](/charts/gallery/ridges.svg)

```sql
select month("DATE") as month, strftime("DATE", '%b') as name, "TMAX" as high,
  avg("TMAX") over (partition by month("DATE")) as mean
from read_csv('https://www.ncei.noaa.gov/access/services/data/v1?dataset=daily-summaries&stations=USW00094728&startDate=1996-01-01&endDate=2025-12-31&dataTypes=TMAX&format=csv&units=metric',
  types = {'DATE': 'DATE', 'TMAX': 'DOUBLE'})
where "TMAX" is not null
order by "DATE"
\chart spec=ridges file=ridges.svg
```

The Vega-Lite file calculates the curves with the transform `density`. The query gives one row for each of 10,958 days. The data is from [NOAA](https://www.ncei.noaa.gov/products/land-based-station/global-historical-climatology-network-daily), in the public domain.

Download [ridges.sql](/downloads/gallery/ridges.sql) and [ridges.json](/downloads/gallery/ridges.json).

## A year against thirty others

The red bars are the days of 2026. The bands behind them are the usual days and the records of the thirty years before. A dot marks each day that broke a record.

![The range of the temperature of each day of 2026 in New York as red bars over two bands, and the rain of the year as an area below.](/charts/gallery/weather.svg)

```sql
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
```

The script reads thirty years of days once, into a table. The query then compares each day with the same day of the other years. The data is from [NOAA](https://www.ncei.noaa.gov/products/land-based-station/global-historical-climatology-network-daily), in the public domain.

Download [weather.sql](/downloads/gallery/weather.sql) and [weather.json](/downloads/gallery/weather.json).

## Six countries, six ways to make power

France kept its nuclear power, Brazil its rivers, and the United Kingdom stopped burning coal. The same chart for each country makes them easy to compare.

![Six small charts of the share of each source of electricity since 1990, for Brazil, France, Germany, India, the United Kingdom and the United States.](/charts/gallery/power.svg)

```sql
with wide as (
  select country, year,
    coal_electricity as "Coal", oil_electricity as "Oil", gas_electricity as "Gas",
    nuclear_electricity as "Nuclear", hydro_electricity as "Hydro",
    wind_electricity as "Wind", solar_electricity as "Solar",
    other_renewable_electricity as "Other renewables"
  from read_csv('https://raw.githubusercontent.com/owid/energy-data/master/owid-energy-data.csv')
  where year >= 1990 and country in
    ('France', 'Germany', 'Brazil', 'India', 'United Kingdom', 'United States')
)
select country, year, source, twh,
  list_position(['Coal','Oil','Gas','Nuclear','Hydro','Wind','Solar','Other renewables'], source) as rank
from (unpivot wide on columns(* exclude (country, year)) into name source value twh)
order by country, year, rank
\chart spec=power file=power.svg
```

`unpivot` turns eight columns into rows, `facet` makes one chart for each country, and `"stack": "normalize"` shows shares. The data is from [Our World in Data](https://github.com/owid/energy-data), with the license CC BY 4.0. It comes from Ember and from the Statistical Review of World Energy of the Energy Institute.

Download [power.sql](/downloads/gallery/power.sql) and [power.json](/downloads/gallery/power.json).

## Every month since 1880

Each cell is one month. Blue is colder than the mean of 1951 to 1980, and red is warmer. The last year has only the months that are over.

![A grid with a row for each month and a column for each year since 1880. It goes from blue on the left to red on the right. A line below shows the mean of each year.](/charts/gallery/warming.svg)

```sql
with wide as (
  select * from read_csv('https://data.giss.nasa.gov/gistemp/tabledata_v4/GLB.Ts+dSST.csv', skip = 1, all_varchar = true)
)
select "Year"::int as year, month, try_cast(value as double) as anomaly
from (unpivot wide on "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec" into name month value value)
where try_cast(value as double) is not null
order by year
\chart spec=warming file=warming.svg
```

The scale has a neutral color at zero, so that the color says on which side a month is. The data is [GISTEMP v4](https://data.giss.nasa.gov/gistemp/) of the NASA Goddard Institute for Space Studies, in the public domain.

Download [warming.sql](/downloads/gallery/warming.sql) and [warming.json](/downloads/gallery/warming.json).

## One line for each year

Forty-eight lines are too many colors to read. So one color goes from pale to dark with the years, and only two years have a color of their own.

![The extent of the sea ice of the Arctic through the year, with a line for each year since 1979. The later years are lower. 2012 has the lowest point, at 3.3 million square kilometers.](/charts/gallery/ice.svg)

```sql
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
```

The query puts every year on the same calendar, and keeps each third day. The labels are a column of the query. The data is the [Sea Ice Index](https://nsidc.org/data/g02135) of the National Snow and Ice Data Center. Cite it when you use it.

Download [ice.sql](/downloads/gallery/ice.sql) and [ice.json](/downloads/gallery/ice.json).

## Three million taxi trips

New York takes a taxi home from work, and home from a party. The query counts the trips of January 2024 for each hour of the week.

![A grid with a row for each day of the week and a column for each hour. The darkest cells are on Thursday at 18 hours, and Saturday is dark until midnight.](/charts/gallery/taxi.svg)

```sql
select strftime(tpep_pickup_datetime, '%a') as day,
  hour(tpep_pickup_datetime) as hour,
  count(*) / count(distinct tpep_pickup_datetime::date) as trips
from read_parquet('https://d37ci6vzurychx.cloudfront.net/trip-data/yellow_tripdata_2024-01.parquet')
where tpep_pickup_datetime >= '2024-01-01' and tpep_pickup_datetime < '2024-02-01'
group by all
order by hour
\chart spec=taxi file=taxi.svg
```

DuckDB reads only one column of the Parquet file, so the query takes a few seconds. The chart gets 168 rows and not three million. The data is from the [NYC Taxi and Limousine Commission](https://www.nyc.gov/site/tlc/about/tlc-trip-record-data.page).

Download [taxi.sql](/downloads/gallery/taxi.sql) and [taxi.json](/downloads/gallery/taxi.json).

## What a telescope can find

Each point is a planet of another star. Each method finds planets of its own kind, and no method finds many like the Earth. The chart shows the methods as much as the planets.

![Four charts of the mass and the distance of planets, one for each method that found them. Each method fills another part of the chart. The Earth is outside of all of them, or at the edge.](/charts/gallery/planets.svg)

```sql
select pl_orbsmax as distance, pl_bmasse as mass,
  case discoverymethod when 'Radial Velocity' then 'Radial velocity' else discoverymethod end as method
from read_csv('https://exoplanetarchive.ipac.caltech.edu/TAP/sync?query=select+pl_name,discoverymethod,pl_orbsmax,pl_bmasse+from+pscomppars&format=csv')
where discoverymethod in ('Transit', 'Radial Velocity', 'Microlensing', 'Imaging')
  and pl_orbsmax > 0 and pl_bmasse > 0
\chart spec=planets file=planets.svg
```

Both axes are logarithmic, and the points are pale so that a crowd shows as a dark cloud. The Earth and Jupiter are a layer with its own data. This chart used the [NASA Exoplanet Archive](https://exoplanetarchive.ipac.caltech.edu/), which the California Institute of Technology operates under contract with NASA.

Download [planets.sql](/downloads/gallery/planets.sql) and [planets.json](/downloads/gallery/planets.json).
