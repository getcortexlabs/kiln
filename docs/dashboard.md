# Dashboard

```go
mux.Handle("/kiln/", dashboard.New(client, dashboard.Options{
	Prefix:    "/kiln",
	Authorize: func(r *http.Request) dashboard.Access { return dashboard.ReadOnly },
}))
```

`Authorize` runs on every request and returns `Denied`, `ReadOnly` or `ReadWrite`. Connect it to
your application's authentication. For local development, `dashboard.AllowAll` grants read/write
access only to requests addressed to `localhost` or a loopback IP.

The overview shows worker capacity, queue activity and throughput over the last hour or 24 hours.
Click a metric to hide it in both the chart and the table. Hiding successful jobs makes smaller
spikes in failures and retries easier to see.

Filter jobs by queue, kind, batch or tag. Click the eye icon to inspect a job's arguments, attempts
and errors. Use the left and right arrow keys to move through the results without losing your
filters. The full job page also shows progress, the live console, metadata and output. Use
`Options.Redact` to hide sensitive data. You can also manage jobs in bulk, review retries and
recurring schedules, and inspect queues, servers, batches and limits.

The Go binary includes the entire interface and serves it under a strict CSP. The dashboard
requires JavaScript in the browser. Scripts can use the JSON API at `<prefix>/api/...`.
`GET <prefix>/api/overview?detail=1` adds `queue_list`, `server_list` and `kinds` to the summary.

The language picker remembers each person's choice of English or Brazilian Portuguese.
`Options.Language` sets the default. If unset, the dashboard uses the browser's language.
To add a language, add a JSON file in `dashboard/locales`.
