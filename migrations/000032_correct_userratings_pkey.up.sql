alter table userratings drop constraint if exists userratings_pkey;
alter table userratings add constraint userratings_pkey primary key (rater, event);
alter table userratings alter column rated set not null;
