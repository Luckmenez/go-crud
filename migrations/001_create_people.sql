create table users(
  id serial primary key,
  first_name varchar not null,
  last_name varchar not null,
  biography varchar not null
);

---- create above / drop below ----

drop table users;
