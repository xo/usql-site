create table sales (
  month_no integer primary key,
  month text not null,
  coffee integer not null,
  tea integer not null,
  cocoa integer not null
);
insert into sales values
  (1, 'Jan', 1240, 860, 610), (2, 'Feb', 1180, 820, 560),
  (3, 'Mar', 1310, 790, 420), (4, 'Apr', 1360, 740, 280),
  (5, 'May', 1420, 700, 150), (6, 'Jun', 1490, 680, 90);
