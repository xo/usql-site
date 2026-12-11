create table authors (id integer primary key, name text not null);
create table books (
  id integer primary key,
  author_id integer not null references authors (id),
  title text not null,
  published integer not null
);
create table members (id integer primary key, name text not null, joined date not null);
create table loans (
  book_id integer not null references books (id),
  member_id integer not null references members (id),
  loaned date not null,
  returned date,
  primary key (book_id, member_id, loaned)
);
insert into authors (id, name) values
  (1, 'Ursula K. Le Guin'), (2, 'Octavia E. Butler'), (3, 'Stanisław Lem');
insert into books (author_id, title, published) values
  (1, 'A Wizard of Earthsea', 1968), (1, 'The Left Hand of Darkness', 1969),
  (1, 'The Dispossessed', 1974), (2, 'Kindred', 1979),
  (2, 'Parable of the Sower', 1993), (3, 'Solaris', 1961),
  (3, 'The Cyberiad', 1965);
insert into members (id, name, joined) values
  (1, 'Ana', '2025-03-01'), (2, 'Ben', '2025-09-14');
insert into loans values
  (1, 1, '2026-11-02', '2026-11-20'), (6, 2, '2026-11-25', null);
