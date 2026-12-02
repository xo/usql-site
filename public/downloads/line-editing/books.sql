create table authors (id integer primary key, name text not null);
create table books (
  id integer primary key,
  author_id integer not null references authors (id),
  title text not null,
  published integer not null
);
insert into authors (id, name) values (1, 'Stanisław Lem'), (2, 'Octavia E. Butler');
insert into books (author_id, title, published) values
  (1, 'Solaris', 1961), (1, 'The Cyberiad', 1965), (2, 'Kindred', 1979);
