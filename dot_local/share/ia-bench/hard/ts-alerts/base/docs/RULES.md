# Rules

## 1. Alerts

`planAlerts(turns, settings, now)` returns the notifications to schedule.

1.1 A turn is a high or a low tide. `settings.high` and `settings.low` choose which ones matter, and `settings.leads` how
many minutes before the turn it warns: one alert per turn and lead. Repeated leads count once.
1.2 Alerts are for turns of the next 14 days (up to 14 x 24 hours, included), and must sound more than 60 seconds
after `now`.
1.3 Unless `settings.overnight` is on, nothing sounds in the quiet hours of `settings.timeZone`: from `quiet.from`
(included) to `quiet.to` (excluded), written "HH:MM". The interval can cross midnight. If both are equal there are no
quiet hours. What counts is the time the alert sounds, not the time of the turn.
1.4 An alert that would sound in the quiet hours is brought forward to the last minute before they start (22:00 becomes
21:59 of that evening), but only if that moment meets 1.2 and is less than 9 hours before the turn. Otherwise it is
dropped. If several alerts of the same turn end at the same moment, only the one with the largest lead stays.
1.5 The phone admits 56: the ones that sound first are kept. They are sorted by the moment they sound, then by the time
of the turn, and then by lead, the largest first.
1.6 The id is `turn-<seconds of the turn>-<lead>`. The text of `at` is the local time of the turn, "HH:MM".

The clock changes twice a year in Atlantic/Canary. Rules about hours follow the clock on the wall.

## 2. Pulses

`checkPulses(pulses, pattern, now)` says whether a pump follows a pattern. A pulse has a start and, when it is over, an
end. The pulses can come in any order.

2.1 Pulses marked `weak` do not count for anything.
2.2 Two pulses in a row are in the same batch if their starts are at most 10 minutes apart.
2.3 A batch with fewer than 4 pulses is neutral. Any other matches the pattern if the median of the times between
starts is at most `pattern.maxInterval` and, when the pattern has a `minDuration`, the median duration of its finished
pulses is at least that. With no finished pulse it does not match. The median of an even number of values is the mean
of the two in the middle.
2.4 A streak starts at the first pulse of a batch that matches. The following batches that match continue it, a neutral
one changes nothing, and one that does not match ends it. It also ends if more than 30 minutes pass between the last
start of a batch and the first one of the next, whatever the kind of the batches.
2.5 If more than 30 minutes have passed since the last pulse, there is no streak.
2.6 With a streak: `met` since the moment it completes `pattern.sustained`, if that has come; otherwise `building`,
with its start and that moment. Without a streak: `not-met` if the last batch is not neutral, and `collecting` if it is
or there are no pulses.
2.7 `interval` and `duration` are the means of the last 5 times between starts (also between batches) and of the last 5
finished durations; null if there are none.
