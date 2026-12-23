-- name: GetUserByID :one
select id, email, username, name, role, grade, session_version, disabled_at
from app_user
where id = $1;

-- name: GetPasswordUserByUsername :one
select u.id, u.email, u.username, u.name, u.role, u.grade, u.session_version, u.disabled_at, c.password_hash
from app_user u
join password_credentials c on c.user_id = u.id
where u.username = $1;

-- name: CreateUser :one
insert into app_user (id, email, username, name, role, grade)
values ($1, $2, sqlc.narg(username), $3, $4, $5)
returning id, email, username, name, role, grade, session_version, disabled_at;

-- name: SetPasswordCredential :exec
with upserted as (
  insert into password_credentials (user_id, password_hash)
  values ($1, $2)
  on conflict (user_id) do update
  set password_hash = excluded.password_hash, updated_at = now()
  returning user_id
)
update app_user
set session_version = session_version + 1
where id in (select user_id from upserted);

-- name: DisableUser :one
update app_user
set disabled_at = now(), session_version = session_version + 1
where id = $1 and disabled_at is null
returning id, email, username, name, role, grade, session_version, disabled_at;

-- name: EnableUser :one
update app_user
set disabled_at = null, session_version = session_version + 1
where id = $1 and disabled_at is not null
returning id, email, username, name, role, grade, session_version, disabled_at;

-- name: UpdateUserRole :one
update app_user
set role = $2
where id = $1
returning id, email, username, name, role, grade, session_version, disabled_at;

-- name: UpdateUserGrade :one
update app_user
set grade = $2
where id = $1
returning id, email, username, name, role, grade, session_version, disabled_at;

-- name: RecordAuthAttempt :one
insert into auth_attempts (scope, key, window_started_at, failures, blocked_until)
values (
  sqlc.arg(scope),
  sqlc.arg(key),
  now(),
  1,
  case when sqlc.arg(max_attempts)::integer <= 1
    then now() + make_interval(secs => sqlc.arg(block_seconds)::double precision)
    else null
  end
)
on conflict (scope, key) do update
set
  window_started_at = case
    when auth_attempts.blocked_until > now() then auth_attempts.window_started_at
    when auth_attempts.blocked_until is not null then now()
    when auth_attempts.window_started_at <= now() - make_interval(secs => sqlc.arg(window_seconds)::double precision) then now()
    else auth_attempts.window_started_at
  end,
  failures = case
    when auth_attempts.blocked_until > now() then auth_attempts.failures + 1
    when auth_attempts.blocked_until is not null then 1
    when auth_attempts.window_started_at <= now() - make_interval(secs => sqlc.arg(window_seconds)::double precision) then 1
    else auth_attempts.failures + 1
  end,
  blocked_until = case
    when auth_attempts.blocked_until > now() then auth_attempts.blocked_until
    when auth_attempts.blocked_until is not null then
      case when sqlc.arg(max_attempts)::integer <= 1
        then now() + make_interval(secs => sqlc.arg(block_seconds)::double precision)
        else null
      end
    when auth_attempts.window_started_at <= now() - make_interval(secs => sqlc.arg(window_seconds)::double precision) then
      case when sqlc.arg(max_attempts)::integer <= 1
        then now() + make_interval(secs => sqlc.arg(block_seconds)::double precision)
        else null
      end
    when auth_attempts.failures + 1 >= sqlc.arg(max_attempts)::integer
      then now() + make_interval(secs => sqlc.arg(block_seconds)::double precision)
    else null
  end
returning
  scope,
  key,
  window_started_at,
  failures,
  blocked_until,
  (failures <= sqlc.arg(max_attempts)::integer)::boolean as allowed;

-- name: RefundAuthAttempt :one
update auth_attempts
set
  failures = greatest(failures - 1, 0),
  blocked_until = case
    when greatest(failures - 1, 0) < sqlc.arg(max_attempts)::integer then null
    else blocked_until
  end
where scope = sqlc.arg(scope) and key = sqlc.arg(key)
returning scope, key, window_started_at, failures, blocked_until;

-- name: ClearAuthAttempt :exec
delete from auth_attempts
where scope = $1 and key = $2;
