create table books (
  id integer primary key,
  title text not null,
  subtitle text,
  published integer not null
);
insert into books (title, subtitle, published) values
  ('Solaris', null, 1961),
  ('The Cyberiad', 'Fables for the Cybernetic Age', 1965),
  ('Kindred', null, 1979);
