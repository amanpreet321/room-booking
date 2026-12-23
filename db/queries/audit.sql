-- name: AddAuditRecord :exec
insert into audit_log (actor_id, action, target_type, target_id, details, request_id)
values (sqlc.narg(actor_id), sqlc.arg(action), sqlc.arg(target_type), sqlc.arg(target_id), sqlc.arg(details), sqlc.narg(request_id));
