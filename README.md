# supdesk-go

Official Go client for the [SupDesk API](https://docs.supdesk.app/en/api/authentication).

Zero runtime dependencies. Standard library only — `net/http`, `encoding/json`,
`crypto/hmac` — so it builds for any platform Go 1.23+ supports, including
Cloudflare Workers via `GOOS=wasip1` and Linux/arm64 servers.

> [!WARNING]
> **Server-side only. Never ship your API key to a browser.**
>
> A SupDesk API key authenticates as your entire project. Anything that reaches
> a browser is public — bundlers inline it, DevTools shows it, and users can
> read it straight out of the network tab. Use this SDK from a backend you
> control (an API route, a server, a cron job) and let your frontend talk to
> that.

```bash
go get github.com/rabinapps/supdesk-go
```

## Quick start

```go
import "github.com/rabinapps/supdesk-go/supdesk"

client, err := supdesk.New(os.Getenv("SUPDESK_API_KEY"))
if err != nil {
    log.Fatal(err)
}

page, err := client.Submissions.List(ctx, supdesk.SubmissionsListParams{
    Status: ptr("open"),
})
if err != nil {
    return err
}
// Auto-pages: All walks every page for you.
for sub, err := range page.All(ctx) {
    if err != nil {
        return err
    }
    fmt.Println(sub.Title)
}

_, err = client.Submissions.Create(ctx, supdesk.SubmissionsCreateParams{
    Type:  supdesk.SubmissionTypeBug,
    Title: "Export button does nothing",
    Email: "user@example.com",
    Body:  "Clicking Export on the reports page has no effect.",
})
```

API keys come from **Workspace Settings → API Keys** in the SupDesk console and
are scoped to a single project. Reads and writes (`POST`/`PATCH`/`DELETE`) both
work on every plan; creating a submission or feedback item is metered against
the monthly submission quota (250 on Free), which raises an `APIError` with
`Code == CodeLimitReached` once exhausted.

## Security

**The API key is a server-side secret.** It is project-scoped, and it can
create, edit and delete submissions, feedback, changelog entries, help center
articles, message threads, waitlist signups and beta programs — and read every
end-user email address in your project. It is not a publishable key, and
SupDesk has no browser-safe equivalent.

Two habits worth keeping: give each environment its own key so one can be
revoked without downtime elsewhere, and store the **webhook signing secret**
server-side too, since it is what proves a delivery actually came from SupDesk.

## Client options

```go
client, err := supdesk.New("sd_live_…",
    supdesk.WithBaseURL("https://api.supdesk.app/v1"), // default
    supdesk.WithTimeout(30*time.Second),               // default; 0 disables
    supdesk.WithMaxRetries(2),                         // retries after the first attempt
    supdesk.WithRetryUnsafeMethods(),                  // opt-in; see Retries
    supdesk.WithDefaultHeaders(http.Header{"x-app": {"my-service"}}),
    supdesk.WithHTTPClient(myHTTPClient),
    supdesk.WithUserAgent("my-app/1.0"),
)
```

Every method also takes per-call options as variadic arguments:

```go
client.Submissions.Create(ctx, params,
    supdesk.WithRequestTimeout(10*time.Second),
    supdesk.WithRequestHeaders(http.Header{"Idempotency-Key": {"abc"}}),
)
```

`New` returns an error only for a missing API key, and the returned `*Client`
is safe for concurrent use.

## Resources

| Accessor            | Methods                                                  |
| ------------------- | -------------------------------------------------------- |
| `Submissions`       | `List` `Get` `Create`                                    |
| `Feedback`          | `List` `Get` `Create`                                    |
| `Changelog`         | `List` `Get` `Create` `Update` `Delete`                  |
| `Messages`          | `List` `Get` `Create` `Update` `Delete` `AddMessage`     |
| `Waitlist`          | `List` `Get` `Create` `Update` `Delete`                  |
| `Beta.Programs`     | `List` `Get` `Create` `Update` `Delete`                  |
| `Beta.Testers`      | `List` `Get` `Create` `Delete`                           |
| `Articles`          | `List` `Search` `Get` `Create` `Update` `Delete`         |
| `ArticleCategories` | `List` `Get` `Create` `Update` `Delete`                  |

Each `List`/`Get` method takes its own `…Params` struct; pointer fields are
omitted from the request when nil, so they double as optional query or body
parameters.

## Pagination

`List` returns a `Page`, which is both the current page and an iterator over
everything after it.

```go
page, err := client.Articles.List(ctx, supdesk.ArticleListParams{
    Status: ptr(supdesk.ArticleStatusPublished),
})
if err != nil {
    return err
}

page.Data        // just this page
page.Pagination  // { Limit, Offset, HasMore }

page.HasNextPage()
next, err := page.Next(ctx) // ErrNoNextPage at the end

for art, err := range page.All(ctx) { /* every page */ }
all, err := page.ToSlice(ctx)        // everything, in memory
```

`Articles.Search` is the exception — it returns a plain ranked slice, not a page.

## Errors

Every failure is an `error`; the interesting ones unwrap to typed values you can
match with `errors.As` / `errors.Is`.

```go
_, err := client.Articles.Create(ctx, params)
if err != nil {
    var apiErr *supdesk.APIError
    if errors.As(err, &apiErr) {
        switch apiErr.Code {
        case supdesk.CodeLimitReached:
            // Monthly submission quota exhausted.
        }
    } else if errors.Is(err, supdesk.ErrConfiguration) {
        // Bad client setup.
    }
}
```

> `CodeForbidden` was removed in 0.2.0 — SupDesk no longer returns a `forbidden`
> code, since write access is available on every plan now. A 403 from
> elsewhere (a proxy, a WAF) still surfaces as an `*APIError` with its `Status`
> and `Body` intact, just without a recognised `Code`.

| Code                  | Status | Meaning                                    |
| --------------------- | ------ | ------------------------------------------ |
| `CodeInvalidRequest`  | 400    | `invalid_request`                          |
| `CodeUnauthorized`    | 401    | `unauthorized`                             |
| `CodeNotFound`        | 404    | `not_found`                                |
| `CodeRateLimited`     | 429    | `rate_limited`                             |
| `CodeLimitReached`    | 429    | `limit_reached`                            |
| `CodeInternalError`   | 5xx    | `internal_error`                           |

Helpers: `supdesk.IsCode(err, code)`, `supdesk.AsAPIError(err)`,
`supdesk.IsRetryable(err)`, sentinels `ErrConfiguration`,
`ErrSignatureVerification`, `ErrNoNextPage`.

Plus `*ConnectionError` (no response ever came back), `*TimeoutError` (the
configured deadline elapsed), `*RequestTooLargeError` (the API caps requests at
1 MB, checked before sending) and `*SignatureError` (webhook mismatch).

## Retries

The client retries with exponential backoff (`500ms · 2^n`), full jitter,
capped at 8 seconds, honouring `Retry-After` when a proxy supplies one. Two
behaviours are worth knowing about:

- **`limit_reached` is never retried.** It shares HTTP 429 with `rate_limited`,
  but a monthly quota will not clear inside a backoff window — retrying just
  burns more of your 120-requests-per-minute budget. The two are told apart by
  `Code`, not status.
- **`POST` is not replayed** on network errors or 5xx by default. SupDesk has
  no idempotency key, and `Submissions.Create` / `Feedback.Create` are metered,
  so a request that failed _after_ the server accepted it would double-charge
  your quota and file the end user's ticket twice. A 429 `rate_limited` is
  still retried on any method, because the server states it did not process the
  request. Opt in with `WithRetryUnsafeMethods()`.

## Webhooks

```go
event, err := supdesk.ConstructEvent(rawBody, r.Header.Get(supdesk.SignatureHeader), secret)
if err != nil {
    // Not from SupDesk, or the body was re-serialized.
    http.Error(w, "bad signature", http.StatusUnauthorized)
    return
}

switch event.Event {
case supdesk.EventWaitlistSignupJoined:
    var data map[string]any
    _ = json.Unmarshal(event.Data, &data)
    fmt.Println(data["email"])
}
```

> **Pass the raw body.** The signature covers the exact bytes SupDesk sent.
> Frameworks that parse JSON for you (Express's `express.json()`, Go's
> `json.Decoder` on the request body) break verification, because re-serializing
> will not reproduce the original whitespace and key order. Capture the raw
> bytes first: `body, _ := io.ReadAll(r.Body)`.

Lower-level helpers: `VerifyWebhookSignature(payload, signature, secret)`
returns `(bool, error)`, `ComputeWebhookSignature(payload, secret)` builds
fixtures, and `ConstructEvent` throws on mismatch. Comparison is constant-time
via `hmac.Equal`. SupDesk does not publish per-event data schemas, so `Event.Data`
stays as `json.RawMessage` — annotated rather than invented.

## Post-quantum TLS

Connections to SupDesk can use hybrid post-quantum key exchange (X25519 with ML-KEM-768) in
TLS 1.3. There is nothing to configure: it is negotiated when your runtime supports it, and
older runtimes fall back to classical key exchange and keep working.

It needs Go 1.24 or later **and** `go 1.24` or later in the `go.mod` of your main module. With
an older `go` line there, Go keeps the old defaults even on a newer toolchain. This module
still supports Go 1.23. A custom `http.Client` whose `tls.Config` sets `CurvePreferences`
must include `tls.X25519MLKEM768`.

## Development

```bash
go test ./...
go test -race -coverprofile=coverage.out ./...   # suite enforces ≥80%
go vet ./...
gofmt -l .
```

The suite runs against an in-process `httptest` server — no network, no mocks
library, and deterministic backoff via injected jitter.

## License

MIT
