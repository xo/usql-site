create table orders (id integer primary key, item varchar not null, qty integer not null, placed_at timestamp not null);
insert into orders values
  (1, 'Green tea', 2, '2026-11-02 09:15:00'), (2, 'Coffee beans', 1, '2026-11-02 10:40:00'),
  (3, 'Coffee beans', 3, '2026-11-03 08:05:00'), (4, 'Cocoa', 1, '2026-11-04 16:30:00');
