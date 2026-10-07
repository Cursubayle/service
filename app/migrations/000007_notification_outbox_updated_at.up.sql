alter table notification_outbox
    add column updated_at timestamp with time zone not null default now();
