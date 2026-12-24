# Places, balance and payments

## 1. Places

1.1 A session has a capacity and, if it is balanced, a margin between climbers and belayers. `rules.Check` says whether
one more person fits. At no moment can the active places of a session break what `rules.Check` allowed.
1.2 A person has at most one place or one turn in the waiting list of each session. Trying again returns ErrDuplicate.
1.3 If there is no place for that role, `Book` puts the person at the end of the waiting list: status Waiting.

## 2. Freed places

2.1 When somebody leaves, the waiting list is gone through from the first to the last and everybody who fits gets a
place, in that order. Somebody who does not fit is skipped and keeps the turn. After giving a place the list is gone
through again from the start, because the balance has changed, until nobody else fits.
2.2 Leaving the waiting list frees no place. Cancelling something already cancelled is ErrNotFound.

## 3. Moves

3.1 `Move` takes an active place to another session. If it does not fit there, or the person is already there (also
waiting), the error says why and nothing changes: nobody sees the person without a place, or with two.
3.2 After a move, the waiting list of the first session advances (section 2).
3.3 Two crossed moves (A to B and B to A at the same time) must not block each other forever.

## 4. Payments

4.1 The payment provider repeats notifications and sends them out of order. Each one has an id, and a sequence number
that grows with every change of the same booking.
4.2 A notification with a known id changes nothing and is not an error. One with a sequence number lower than the last
one applied to that booking is remembered but changes nothing.
4.3 `Paid` says whether the booking is paid. A notification about an unknown booking returns ErrNotFound and is not
remembered: the provider will send it again.

## 5. Notices

5.1 Whoever gets a place from the waiting list receives one notice, exactly one, and after the place is theirs.
5.2 The notifier can take seconds and can call the service back. It must never be called with something locked:
meanwhile, other people can use any session, also the same one.
5.3 The notices have been sent when the call that caused them returns.
