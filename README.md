# operator

When an app is run by more than one computer, one of them does each job and
the others wait. If it stops answering, another does the job until it comes
back. This project is that waiting and taking over. It knows nothing about
what the job is.

## Use

```go
how := operator.DefaultStandby("https://first-operator.example/relay/a")
handler.Cover(ctx, how, func(ctx context.Context) {
	// the job: runs until ctx ends
})
```

The first operator must answer `GET /health` with 200 while it is up. The
second one asks every 5 seconds. After 3 failures in a row it starts the job.
When the first one answers again, it stops the job, and only then waits again.

## Taking turns, with no first operator typed in

`Rotate` needs no address of another operator. The operators are the ones the
cms lists, in the order they were appointed. Each says it is here every 5
seconds by writing a record of its own into storage (its revision is a count
that only rises). The first operator of the list whose count keeps rising does
the job; the others wait. No clock is compared, so computers that disagree on
the time still agree.

```go
turns := operator.DefaultTurns(myAddress)
roster := client.Roster{Ledger: cmsLedger}
beats := client.Beats{Storage: storageReplicas}
handler.Rotate(ctx, turns, roster, beats, duty)
```

- An operator that returns waits for 4 beats in a row before it takes the job
  back, so the one covering has seen it and stopped.
- An operator that cannot reach storage stops its job two looks before the
  others would take it over.
- Someone who is not on the list never does the job.
- `Turns.Fit` lets the app say whether this operator can do the job right
  now (for example, its public address answers). One that is not fit does not
  say it is here, so the next one takes the job.

## Saying where an operator can be reached

`client.Places` keeps one operator's web address in a record of its own in
storage, so anyone who reads storage can find it, with no list on one server.

```go
places := client.Places{Storage: storageReplicas}
places.Announce(ctx, myAddress, "https://relay.example") // when it moves too
where, _ := places.Address(ctx, someoneElse)             // "" if unknown
places.Withdraw(ctx, myAddress)                          // take it back
```

Only the storage's writers can change a record, so an address can be trusted
as far as the clan trusts its storage writers.

## What it does not do

- It does not stop two operators from doing the job at once when the line
  between them breaks but the first one is fine. The job must be one that the
  outside world refuses to take twice (a service that serves only one reader).
- `Cover` does not choose who is first: you give it the address. `Rotate`
  takes the order from the cms.

## Layout

| Folder | What it is |
|---|---|
| `modules/service/operator` | what an app uses: `Duty`, `Standby` |
| `modules/handler/operator` | `Cover` (watch one address) and `Rotate` (take turns) |
| `modules/client/operator` | the roster from the cms and the count in storage |

Licence: Apache-2.0.
