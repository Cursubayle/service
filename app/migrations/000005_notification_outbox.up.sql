create table if not exists notification_outbox (
    id serial primary key,
    email text not null,
    message text not null,
    status text not null default 'pending'
        check (status in ('pending', 'sent')),
    created_at timestamp with time zone not null default now()
);

create index if not exists idx_notification_outbox_status on notification_outbox(status);
