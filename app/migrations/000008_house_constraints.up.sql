alter table house
    add constraint house_year_check check (year >= 0);
