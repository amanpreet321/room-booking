-- +goose Up

-- How a user signs in with an external provider, such as Google.
-- The subject never changes at the provider, but an email address can change.
create table identities (
  provider   text not null check (provider in ('google')),
  subject    text not null,
  user_id    text not null references app_user (id) on delete cascade,
  created_at timestamptz not null default now(),
  primary key (provider, subject),
  unique (provider, user_id)
);

-- Who changed what, and when. The app only adds rows. The worker deletes old rows.
create table audit_log (
  id          bigint generated always as identity primary key,
  occurred_at timestamptz not null default now(),
  actor_id    text references app_user (id) on delete set null,   -- null: the system
  action      text not null,                                     -- for example 'user.grade_changed'
  target_type text not null,
  target_id   text not null,
  details     jsonb not null default '{}',
  request_id  text
);

create index audit_log_by_time on audit_log (occurred_at desc, id desc);
create index audit_log_by_target on audit_log (target_type, target_id, occurred_at desc);

-- +goose StatementBegin
create function refuse_audit_change() returns trigger language plpgsql as $$
begin
  -- The only permitted change: the user is deleted, and "on delete set null" removes the reference.
  if new.actor_id is null
     and not exists (select 1 from app_user where id = old.actor_id)
     and to_jsonb(new) - 'actor_id' = to_jsonb(old) - 'actor_id' then
    return new;
  end if;
  raise exception 'An audit record cannot change' using errcode = '23514', constraint = 'audit_log_no_change';
end $$;
-- +goose StatementEnd

create trigger audit_log_no_change before update on audit_log
  for each row execute function refuse_audit_change();
