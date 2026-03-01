CREATE TABLE IF NOT EXISTS users (
    id serial primary key,
    name varchar(255) not null,
    email varchar(255) not null unique,
    age int not null,
    created_at timestamp with time zone default NOW(),
    deleted_at timestamp with time zone
);