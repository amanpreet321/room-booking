# Specification: room booking platform

## Problem
Employees cannot see which rooms are free. Some rooms are booked, but nobody uses them.

## Result
An employee finds a free room, books it, checks in and leaves. The room becomes free for other employees immediately.

## In the scope
- Sign-in with Google, or with a username and password
- Towers, floors and room types
- A grade for each user, which sets the maximum booking time
- Room search that hides booked rooms
- Booking, check-in, extension, check-out and cancellation
- Automatic release when nobody checks in
- Screens for room managers and admins
- Reports of room use, and a demand forecast
- Phones, tablets and computers

## Not in the scope of version 1
- Synchronization with Google Calendar or Outlook
- Repeated bookings, such as each Monday
- Screens at the door, and occupancy sensors
- Booking by spoken command
- Visitors, food and payments

This is a portfolio project. All towers, rooms and people are dummy data.

## Towers, floors and rooms
There are many towers. Each tower has many floors, and each floor has many rooms. The dummy data has 3 towers, 15 floors and 90 rooms.

## Room data

| Field | Example | Rule |
| --- | --- | --- |
| Tower | Tower B | Each floor is in one tower |
| Floor | Floor 2 | Each room is on one floor |
| Type | War room | From the table below |
| Name and code | War room, B-02-03 | The code is unique. It shows tower, floor and room |
| Chairs | 10 | 1 or more |
| Capacity | 10 | Always equal to the number of chairs. Nobody types it |
| Monitors and TVs | 3 | 0 or more, with a description |
| Voice equipment | Yes | A microphone and speaker for calls |
| Video equipment | Yes | A camera for calls |
| Status | Active | Active, maintenance or retired |

## Room types

| Type | Maximum time for one booking |
| --- | --- |
| Conference room | 8 hours |
| War room | 8 hours to 14 days, from the grade |
| Huddle room | 2 hours |
| Interview room | 3 hours |
| Training room | 10 hours |
| Phone booth | 1 hour |

These are the limits for all grades, except for the war room. The table below shows its limits.

## Grades

A grade is a number from 1 to 99. It shows seniority, not a job title. A new user has grade 1. Only an admin can change a grade.

| Grade | Example | Maximum time for a war room |
| --- | --- | --- |
| 1 to 23 | Developer | 8 hours |
| 24 to 27 | Senior developer | 3 days |
| 28 and above | Lead, architect or manager | 14 days |

- An admin can add a room type, or set a limit for each type and grade. This does not need new code.
- An admin can also set a minimum grade for a room type.
- If a grade decreases, the bookings that exist do not change.
- A role is a different thing. It sets what a user can change in the app.

## Booking rules

| Rule | Start value |
| --- | --- |
| Minimum time | 15 minutes |
| Time step on the screen | 15 minutes |
| Earliest start | 5 minutes before now |
| Latest start | 60 days from now |
| Check-in opens | 10 minutes before the start |
| Room release without check-in | 10 minutes after the start |
| Reminder before the release | 5 minutes after the start |
| Reminder before the end | 10 minutes before the end |

If an employee books a room after its start time, the 10 minutes start when the employee books.

## Check-in methods

| Method | How it works | Version |
| --- | --- | --- |
| Button | The employee opens the booking and presses "Check in" | 1 |
| QR code | The employee scans the code on the door and signs in if necessary | 1 |
| Door screen | A screen shows a QR code that changes each minute | Later |

A printed QR code does not prove that the employee is at the room. A person can scan a photo of it. If you need this proof, use the door screen.

## Check-out
- The employee presses "Leave room" when the meeting ends early. The remaining time becomes free immediately.
- The app reminds the employee 10 minutes before the end. The employee can leave or extend.
- An extension is possible only if the room is free after the booking.
- If the employee does nothing, the worker completes the booking at the end time.
- The app keeps the booked time and the actual time, so that you can compare them.

## Screens

| Screen | User | Main contents |
| --- | --- | --- |
| Sign in | All | Google button first, then username and password |
| Find a room | Employee | Time, people, tower, floor tabs, filters and free rooms |
| Book | Employee | Room, time, title and number of people |
| My bookings | Employee | Next booking first, with the one correct button for its state |
| QR check-in | Employee | Room, current booking and "Check in" |
| Rooms | Room manager | Rooms, equipment, status and printed QR codes |
| Users | Admin | Accounts, roles, grades and "Disable" |
| Limits | Admin | Maximum time for each room type and grade |
| Insights | Room manager | Room use, no-shows and the next 7 days |
| Audit log | Admin | Who changed what, and when |

## Examples
- Input: Tower A, Floor 1, 10:00 to 11:00, 8 people, voice equipment. Output: all free rooms on Floor 1 of Tower A with 8 or more chairs and voice equipment.
- Input: a booking for 5 people in a room with 4 chairs. Message: "This room has 4 chairs. Select a larger room."
- Input: a user with grade 20 books a war room for 2 days. Message: "Your grade can book this room for a maximum of 8 hours."
- Input: a booking for a room that a different employee booked one second before. Message: "This room was booked a moment ago. These rooms are free."

## Limits
The load numbers are targets that this project must prove in a load test.

| Value | Calculation | Result |
| --- | --- | --- |
| Average requests | 5,000 employees × 40 requests ÷ 28,800 seconds (8 hours) | 7 each second |
| Peak requests | Average × 10 | 70 each second |

- Speed: p95 of 300 ms or less for search and booking, at the peak load
- Data: 500 rooms and 1,000,000 bookings
- Availability: 99.9% during office hours
- Security: only signed-in employees can see rooms
- Privacy: delete the title and organizer of a booking after 12 months

## Acceptance tests

### Search
- **AT-01** If a room has a booking from 10:00 to 11:00, then a search from 10:30 to 11:30 does not show it.
- **AT-02** For the same booking, a search from 11:00 to 12:00 shows the room.
- **AT-03** If the employee selects a floor, then only rooms on that floor show.
- **AT-04** If the employee enters 8 people, then each room has 8 or more chairs.
- **AT-05** If the employee selects 2 displays and voice equipment, then each room has both.
- **AT-06** If a room is in maintenance, then the search does not show it.

### Booking
- **AT-07** If 20 employees book the same room and time together, then only one booking is made.
- **AT-08** If the number of people is more than the number of chairs, then the booking fails with a clear message.
- **AT-09** If the time is more than the maximum of the room type for this grade, then the booking fails with a clear message.
- **AT-10** If the app sends the same request two times, then there is one booking, and both answers show it.
- **AT-11** If the start is more than 5 minutes ago or more than 60 days from now, then the booking fails.
- **AT-12** If the room is taken after the search, then the screen keeps the form and shows other free rooms.

### Check-in and release
- **AT-13** If the employee checks in more than 10 minutes before the start, then the check-in fails.
- **AT-14** If the organizer scans the QR code of the correct room, then the booking changes to checked in.
- **AT-15** If a different employee tries to check in, then the check-in fails.
- **AT-16** If nobody checks in for 10 minutes, then the room shows in the search in 1 minute or less.

### Check-out
- **AT-17** If the employee leaves early, then the next search shows the room immediately.
- **AT-18** If the employee does nothing, then the booking completes at its end time.
- **AT-19** If a later booking exists, then the employee cannot extend into it.
- **AT-20** If the organizer cancels, then the room is free immediately. A different employee cannot cancel.

### Sign-in and roles
- **AT-21** If a new user on the allow list signs in with Google, then the account has the role `employee` and grade 1.
- **AT-22** If a person tries to make a password account without an admin, then the request fails.
- **AT-23** If there are 5 incorrect passwords in 15 minutes, then the account is blocked for 15 minutes.
- **AT-24** If an admin disables a user, then the next request of that user fails.
- **AT-25** If a request has no session, then each API except sign-in and the health check returns 401.

### Administration
- **AT-26** If a room manager changes the number of chairs, then the capacity changes also.
- **AT-27** If an employee tries to change a room, then the API returns 403.
- **AT-28** If an admin changes a role or a grade, then the audit log shows who, what and when.

### Grades and towers
- **AT-32** A user with grade 28 can book a war room for 14 days. A user with grade 24 can book it for 3 days, but not for 4 days.
- **AT-33** If a Google user is not on the allow list, then the app makes no account and shows a clear message.
- **AT-34** If the employee selects a tower, then only rooms in that tower show.
- **AT-35** If a user who is not an admin tries to change a grade, then the API returns 403.

### Insights
- **AT-36** Two runs of `simulate` with the same seed make the same data, with no overlap.
- **AT-37** The report finds the room types and hours that the simulated data made busy.
- **AT-38** If the forecast is not better than the baseline, then the app uses the baseline.

### Quality
- **AT-29** If the user and the tower are in different time zones, then the screen shows the tower time and its zone.
- **AT-30** The speed and data limits above are correct in a load test.
- **AT-31** An employee can find, book, check in and leave with only a keyboard.

## Release and rollback
Release a public demo with dummy data. To go back, deploy the version before this one. The database must operate with both versions.

## Measurements
These values come from the simulated data. They show that the reports operate, not that real people use the rooms well.

| Value | First target |
| --- | --- |
| Bookings without check-in | Less than 10% |
| Booked time that employees use | More than 80% |
| Time from search to booking | Less than 60 seconds |
| Double bookings | 0 |

The first three targets are assumptions.
