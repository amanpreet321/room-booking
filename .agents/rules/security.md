---
trigger: glob
description: Rules for sign-in, roles, sessions and personal data
globs: "internal/**/*.go, cmd/**/*.go, api/**"
---

# Security rules

## Sign-in
- Use `go-oidc` and `oauth2` for Google, `scs` for sessions, and `argon2` for passwords. Do not write your own cryptography.
- For Google, use `state`, `nonce` and PKCE. Examine the signature, issuer, audience and end time of the token.
- Accept a Google user only if `email_verified` is true and the email or domain is on the allow list. If the list is empty, refuse all new users.
- Find a Google user by the `sub` value. Connect a new `sub` to an existing account only if the verified email is the same.
- Give a new user the role `employee` and grade 1. Never read a role or grade from the request.
- There is no public sign-up. An admin makes password accounts.
- Change the session token after each sign-in.
- Limit password attempts to 5 in 15 minutes for each account, and 50 in 15 minutes for each IP address (the /64 network for IPv6).
- Show the same message for an unknown user and an incorrect password.
- Read the user from the database for each request. Refuse a user that is disabled.
- Set the cookie to `Secure`, `HttpOnly` and `SameSite=Lax`. Refuse state changes from other origins.

## Permissions
- Refuse access by default. Each route names the role that it permits.
- Get the user from the session. Never accept a user ID from the request as proof.
- `employee`: search, and control own bookings.
- `room_manager`: all employee functions, room data, and cancel any booking with a reason.
- `admin`: all room manager functions, users, grades, limits and the audit log.
- Only an admin can change a grade. An admin cannot change their own role or grade.

## Data
- Examine all input on the server. Refuse fields that are not in `api/openapi.yaml`.
- Show a meeting title only to its organizer, room managers and admins.
- Write an audit record for each change to a room, a user, a role, a grade, a limit or the booking of a different person.
- Write structured JSON logs with a request ID. Do not include titles, passwords, tokens or cookies.
