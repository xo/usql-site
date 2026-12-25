select pl_orbsmax as distance, pl_bmasse as mass,
  case discoverymethod when 'Radial Velocity' then 'Radial velocity' else discoverymethod end as method
from read_csv('https://exoplanetarchive.ipac.caltech.edu/TAP/sync?query=select+pl_name,discoverymethod,pl_orbsmax,pl_bmasse+from+pscomppars&format=csv')
where discoverymethod in ('Transit', 'Radial Velocity', 'Microlensing', 'Imaging')
  and pl_orbsmax > 0 and pl_bmasse > 0
\chart spec=planets file=planets.svg
