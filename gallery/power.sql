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
