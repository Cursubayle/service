alter table notification_outbox
    drop constraint notification_outbox_status_check;

alter table notification_outbox
    add constraint notification_outbox_status_check
        check (status in ('pending', 'processing', 'sent'));
