
alter table notification_outbox
    drop constraint notification_outbox_status_check;

update notification_outbox
    set status = 'pending'
    where status = 'processing';

alter table notification_outbox
    add constraint notification_outbox_status_check
        check (status in ('pending', 'sent'));
        
