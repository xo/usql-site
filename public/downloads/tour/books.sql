create table authors (id integer primary key, name text not null);
create table books (
  id integer primary key,
  author_id integer not null references authors (id),
  title text not null,
  published integer not null
);
insert into authors (id, name) values
  (1, 'Ursula K. Le Guin'), (2, 'Octavia E. Butler'), (3, 'Stanisław Lem');
insert into books (author_id, title, published) values
  (1, 'A Wizard of Earthsea', 1968), (1, 'The Left Hand of Darkness', 1969),
  (1, 'The Dispossessed', 1974), (2, 'Kindred', 1979),
  (2, 'Parable of the Sower', 1993), (3, 'Solaris', 1961),
  (3, 'The Cyberiad', 1965);
