create table products (id integer primary key, name varchar not null, price decimal(8,2) not null);
create table orders (
  id integer primary key,
  product_id integer not null references products (id),
  qty integer not null
);
create index orders_product on orders (product_id);
create view sales as
  select p.name, sum(o.qty) as sold from orders o join products p on p.id = o.product_id group by p.name;
create macro with_tax(price) as price * 1.2;
