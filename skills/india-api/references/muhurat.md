# Muhurat and choghadiya API

> Choghadiya, hora, Brahma muhurta, Rahu kalam and the other named times of a day, for any place.

The named times of one day, worked out from sunrise, sunset and the moon's nakshatra at the place: choghadiya for the day and the night, the 24 planetary hours, the auspicious windows and the ones avoided. The day runs from sunrise to the next sunrise, so windows of the night carry the next date. It does not choose dates for weddings or other ceremonies. Almanacs differ in their conventions, so the one used for each window is given below. Checked against the times Drik Panchang publishes for 47 days of 2026 in Chennai, Delhi and Mumbai: every window agrees to within a minute and a quarter.

Base URL `https://api.dharun.dev`. No API key needed for most endpoints; a free key (https://api.dharun.dev/keys) raises the limits, and the endpoints marked below need one. Answers are JSON, `{ "data": ..., "meta": { ... } }`, and errors are `{ "error": { "code", "message" } }` with a matching HTTP status. Rate limit: 600 units a minute per address without a key, 3000 per key; the `RateLimit-*` headers say what is left.

## Muhurat for a date

`GET /v1/muhurat/{date}`

For a pincode, a latitude and longitude, or (by default) New Delhi. Times are in the time zone asked for. Choghadiya: day (sunrise to sunset) and night (sunset to the next sunrise) in eight equal parts each, named by the planet that rules the part. Amrit, Shubh and Labh are good, Char is neutral, Udveg, Kaal and Rog are bad. Hora: twelve equal parts of the day and twelve of the night, the first ruled by the lord of the weekday. A muhurta is a fifteenth of the day, or of the night. Brahma muhurta: the 14th muhurta of the night before, which ends one muhurta before sunrise. Pratah sandhya: the last one and a half muhurtas of that night. Abhijit: the 8th muhurta of the day; null on Wednesdays, when it is the Dur muhurtam. Vijaya: the 11th muhurta of the day. Godhuli: half a muhurta of the night, beginning when the sun's disc reaches the horizon in Hemanta and Shishira, when half of it has set in Vasanta and Grishma, and at sunset in Varsha and Sharad; some almanacs take 12 minutes either side of sunset instead. Sayahna sandhya: the first one and a half muhurtas of the night. Nishita: the 8th muhurta of the night. Rahu kalam, Yamagandam and Gulika kalam: eighths of the day by weekday, as in the panchang. Dur muhurtam, by muhurta of the day: Sunday 14, Monday 9 and 12, Tuesday 4 and the 7th of the night, Wednesday 8, Thursday 6 and 12, Friday 4 and 9, Saturday 1 and 2. Amrit kalam and Varjyam: four sixtieths of a nakshatra, from a point fixed for each nakshatra (Mula has two Varjyams). Those that begin between this sunrise and the next are listed, so a day can have none, one or two.

Parameters:

- `date` (path, required): YYYY-MM-DD, 1900 to 2100, or today.
- `pincode` (query): Indian pincode of the place.
- `lat` (query): Latitude, -66 to 66, if no pincode.
- `lng` (query): Longitude, if no pincode.
- `tz` (query): IANA time zone for the times. Default Asia/Kolkata.

Example: https://api.dharun.dev/v1/muhurat/2026-10-13?pincode=600001&utm_medium=skill
