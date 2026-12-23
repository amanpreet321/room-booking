---
trigger: glob
description: Rules for React screens, data loading and accessibility
globs: "web/**/*.tsx, web/**/*.ts, web/**/*.css"
---

# Screen rules

- Use DaisyUI components and theme names. Do not write color values in components.
- Use React Query for all server data. Do not copy server data into a different state.
- Make a mobile layout first. Then make the tablet and desktop layouts.
- Give each screen four states: loading, empty, error and complete.
- Use the types from `api/openapi.yaml`. Do not write API types by hand.
- Show the maximum time for the grade of the user on each room card.
- After a booking, check-in, check-out or cancellation, get the room search again.
- If the server returns `ROOM_TAKEN`, keep the form and show other free rooms.
- Do not show a booking as complete before the server confirms it.
- Show the time zone name when it is not the time zone of the user.
- Show equipment with an icon and text. Do not use color alone.
- Make all functions possible with a keyboard. Make touch targets at least 44 pixels.
- Keep all text for the user in one file for each language.
