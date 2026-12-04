alter table userratings drop constraint if exists userratings_pkey;
alter table userratings alter column rated drop not null;
alter table userratings add constraint userratings_pkey primary key (rater, rated, event);