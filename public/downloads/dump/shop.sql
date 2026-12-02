create table products (id integer primary key, name text not null, price numeric(8,2) not null);
create table orders (
  id integer primary key,
  product_id integer not null references products (id),
  qty integer not null
);
insert into products (id, name, price) values
  (1, 'Green tea', 3.75), (2, 'Coffee beans', 12.25), (3, 'Cocoa', 5.25);
insert into orders (product_id, qty) values (1, 2), (2, 1), (2, 3), (3, 1);
