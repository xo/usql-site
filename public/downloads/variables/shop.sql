create table products (id integer primary key, name text not null, price numeric(8,2) not null);
insert into products (id, name, price) values
  (1, 'Green tea', 3.75), (2, 'Coffee beans', 12.25), (3, 'Cocoa', 5.25);
