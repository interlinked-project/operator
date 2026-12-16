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

## What it does not do

- It does not stop two operators from doing the job at once when the line
  between them breaks but the first one is fine. The job must be one that the
  outside world refuses to take twice (a service that serves only one reader).
- It does not choose who is first. You give it the address.

## Layout

| Folder | What it is |
|---|---|
| `modules/service/operator` | what an app uses: `Duty`, `Standby` |
| `modules/handler/operator` | `Cover`, the watching loop |

Licence: Apache-2.0.
