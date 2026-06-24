create table if not exists flat (
    id serial primary key,
    house_id integer not null references house(id) on delete cascade,
    price integer not null,
    rooms integer not null,
    status text not null default 'created'
        check (status in ('created', 'approved', 'declined', 'on moderation'))
);

create index if not exists idx_flat_house_id on flat(house_id);
