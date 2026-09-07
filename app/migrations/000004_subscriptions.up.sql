create table if not exists subscriptions (
    house_id integer not null references house(id) on delete cascade,
    email text not null,

    primary key (house_id, email)
);
