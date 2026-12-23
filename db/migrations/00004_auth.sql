-- +goose Up

-- Password sign-in uses username. Google-only users can leave it null.
-- session_version ends all sessions of a user without scanning the scs table.
alter table app_user
  add column username text unique check (username = lower(username) and username <> ''),
  add column session_version integer not null default 1 check (session_version >= 1),
  add column disabled_at timestamptz;

create table password_credentials (
  user_id       text primary key references app_user (id) on delete cascade,
  password_hash text not null,
  updated_at    timestamptz not null default now()
);

-- Exact schema for alexedwards/scs pgxstore.
create table sessions (
  token  text primary key,
  data   bytea not null,
  expiry timestamptz not null
);

create index sessions_expiry_idx on sessions (expiry);

-- Rate limit counters shared across all copies of the API.
create table auth_attempts (
  scope             text not null check (scope in ('account', 'ip')),
  key               text not null,
  window_started_at timestamptz not null,
  failures          integer not null check (failures >= 0),
  blocked_until     timestamptz,
  primary key (scope, key)
);
