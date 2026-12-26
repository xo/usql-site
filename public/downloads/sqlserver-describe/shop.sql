-- The sample shop of the SQL Server page of usql.app.
create table customers (
  id integer primary key,
  name nvarchar(40) not null,
  city nvarchar(40) not null,
  country nvarchar(40) not null
);

create table products (
  id integer primary key,
  name nvarchar(40) not null unique,
  category nvarchar(10) not null check (category in ('tea', 'coffee', 'cocoa')),
  price decimal(8,2) not null
);

create table orders (
  id integer primary key,
  customer_id integer not null references customers (id),
  ordered date not null
);

create index orders_customer on orders (customer_id);

create table order_items (
  order_id integer not null references orders (id),
  product_id integer not null references products (id),
  qty integer default 1 not null,
  primary key (order_id, product_id)
);

insert into customers (id, name, city, country) values
  (1, 'Ana Silva', 'Lisbon', 'Portugal'),
  (2, 'Ben Okafor', 'Lagos', 'Nigeria'),
  (3, 'Chen Wei', 'Taipei', 'Taiwan'),
  (4, 'Dana Levi', 'Haifa', 'Israel'),
  (5, 'Emil Novak', 'Prague', 'Czechia'),
  (6, 'Farah Aziz', 'Penang', 'Malaysia');

insert into products (id, name, category, price) values
  (1, 'Green tea', 'tea', 3.75),
  (2, 'Black tea', 'tea', 3.25),
  (3, 'Espresso beans', 'coffee', 12.50),
  (4, 'Filter coffee', 'coffee', 9.00),
  (5, 'Cocoa powder', 'cocoa', 5.25),
  (6, 'Dark chocolate', 'cocoa', 4.50);

insert into orders (id, customer_id, ordered) values
  (1, 6, '2026-01-05'), (2, 3, '2026-01-11'), (3, 4, '2026-01-13'),
  (4, 5, '2026-02-02'), (5, 5, '2026-02-14'), (6, 4, '2026-02-18'),
  (7, 6, '2026-03-10'), (8, 3, '2026-03-18'), (9, 5, '2026-03-19'),
  (10, 4, '2026-03-27'), (11, 6, '2026-04-06'), (12, 5, '2026-04-08'),
  (13, 1, '2026-04-10'), (14, 1, '2026-04-26'), (15, 1, '2026-05-03'),
  (16, 6, '2026-05-15'), (17, 4, '2026-05-19'), (18, 1, '2026-05-26'),
  (19, 6, '2026-05-27'), (20, 5, '2026-06-03'), (21, 3, '2026-06-06'),
  (22, 2, '2026-06-13'), (23, 1, '2026-06-15'), (24, 5, '2026-06-16');

insert into order_items (order_id, product_id, qty) values
  (1, 1, 1), (2, 1, 1), (2, 2, 1), (2, 5, 4), (3, 2, 1), (4, 2, 1), (5, 1, 1), (5, 2, 2),
  (5, 4, 3), (6, 5, 1), (7, 1, 2), (8, 5, 1), (9, 5, 2), (10, 3, 4), (10, 4, 4), (10, 5, 3),
  (11, 1, 4), (12, 3, 4), (12, 4, 2), (13, 2, 3), (13, 3, 5), (13, 4, 5), (14, 1, 4), (14, 3, 4),
  (14, 5, 5), (15, 1, 2), (15, 4, 4), (16, 3, 5), (16, 4, 4), (16, 6, 2), (17, 2, 2), (17, 5, 5),
  (18, 3, 3), (19, 4, 5), (20, 2, 4), (20, 4, 5), (21, 2, 2), (21, 4, 3), (21, 5, 3), (22, 1, 3),
  (22, 2, 4), (22, 4, 4), (23, 4, 4), (24, 1, 5), (24, 2, 5), (24, 3, 5);

create view sales as
  select format(o.ordered, 'yyyy-MM') as month, p.category, sum(i.qty * p.price) as revenue
  from orders o
  join order_items i on i.order_id = o.id
  join products p on p.id = i.product_id
  group by format(o.ordered, 'yyyy-MM'), p.category;

create function order_total(@order_number integer) returns decimal(10,2) as
begin
  return (select sum(i.qty * p.price) from order_items i join products p on p.id = i.product_id where i.order_id = @order_number);
end;

-- objects that SQL Server has and many databases do not
create schema audit;

create sequence audit.ticket start with 1000 increment by 1;

create table prices (
  product_id integer primary key references products (id),
  price decimal(8,2) not null,
  valid_from datetime2 generated always as row start hidden not null,
  valid_to datetime2 generated always as row end hidden not null,
  period for system_time (valid_from, valid_to)
) with (system_versioning = on (history_table = dbo.prices_history));

create synonym goods for products;

create procedure restock @product integer, @qty integer as
begin
  print concat('Ordering ', @qty, ' of product ', @product);
  select id, name, category from products where id = @product;
  select count(*) as orders from order_items where product_id = @product;
end;
