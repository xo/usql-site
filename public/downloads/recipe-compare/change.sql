alter table products add column stock integer not null default 0;
update products set price = 3.5 where id = 2;
insert into products values (4, 'Chai', 4.75, 10);
