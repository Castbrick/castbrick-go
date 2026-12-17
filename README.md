# castbrick-go

Official Go SDK for the [CastBrick](https://castbrick.co) API — send SMS, manage contacts and run broadcasts.

## Installation

```bash
go get github.com/IldySilva/castbrick-go
```

## Quick start

```go
import "github.com/IldySilva/castbrick-go/castbrick"

cb := castbrick.New("your_api_key")

result, err := cb.SMS.Send(ctx, castbrick.SendSmsOptions{
    To:      []string{"+244923000000"},
    Content: "Hello from CastBrick!",
})
```

## SMS

```go
// Send
fallback := true
result, err := cb.SMS.Send(ctx, castbrick.SendSmsOptions{
    To:       []string{"+244923000000"},
    Content:  "Your OTP is 1234",
    SenderID: "MyApp",     // optional — your approved Sender ID
    Fallback: &fallback,   // optional — fall back to CastBrick sender if SenderID unavailable
})

// List (simple)
page, err := cb.SMS.List(ctx, castbrick.ListSmsOptions{Page: 1, PageSize: 20})
fmt.Println(page.TotalCount)

// List with filters
from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
page, err = cb.SMS.List(ctx, castbrick.ListSmsOptions{
    Page:     1,
    PageSize: 20,
    Status:   "delivered",        // pending | sent | delivered | failed | scheduled
    Phone:    "+244923000000",
    From:     &from,
})

// Cancel a scheduled SMS
err = cb.SMS.CancelScheduled(ctx, "message-id")
```

## Contacts

```go
// List (with optional search)
page, err := cb.Contacts.List(ctx, 1, 20, "john")

// Get
contact, err := cb.Contacts.Get(ctx, "contact-id")

// Create — comma or newline-separated phone numbers
err = cb.Contacts.Create(ctx, "+244923000000,+244912000000")

// Delete
err = cb.Contacts.Delete(ctx, "contact-id")

// Contact lists — CreateList returns the new list ID (string)
listID, err := cb.Contacts.CreateList(ctx, "VIP Customers")
err = cb.Contacts.AddToList(ctx, listID, contact.ID)
err = cb.Contacts.RemoveFromList(ctx, listID, contact.ID)
```

## Broadcasts

```go
// Create and send immediately
id, err := cb.Broadcasts.Create(ctx, castbrick.CreateBroadcastOptions{
    Name:          "Black Friday",
    Message:       "50% off everything today!",
    ContactListID: "list-id", // optional
    SenderID:      "MyApp",   // optional
})
err = cb.Broadcasts.Send(ctx, id)

// Schedule for later
t := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
_, err = cb.Broadcasts.Update(ctx, id, castbrick.UpdateBroadcastOptions{
    Name:       "Black Friday",
    Message:    "50% off everything today!",
    ScheduleAt: &t,
})
err = cb.Broadcasts.Send(ctx, id)

// Other operations
err = cb.Broadcasts.Cancel(ctx, id)
newID, err := cb.Broadcasts.Duplicate(ctx, id)
err = cb.Broadcasts.Delete(ctx, id)
```

## Billing

```go
// Get current credit balance
balance, err := cb.Billing.GetBalance(ctx)

// List available credit packages
packages, err := cb.Billing.ListPackages(ctx)

// List credit consumption/transaction history
history, err := cb.Billing.ListTransactions(ctx, "")
```

## Segments, Templates & Webhooks

The SDK also provides native access to `cb.Segments`, `cb.Templates`, and `cb.Webhooks`.

```go
// Example: Create a Webhook
err = cb.Webhooks.Create(ctx, castbrick.CreateWebhookOptions{
    Url:    "https://yourapp.com/webhooks/castbrick",
    Events: []string{"sms.delivered", "sms.failed"},
})
```

## Sender IDs

Request a Sender ID by API, follow its review and attach supporting documents.
New (or renamed) Sender IDs start as `Pending` and can only send once approved.

```go
desc := "Notificações da Loja Sol"
id, err := cb.Senders.Create(ctx, castbrick.CreateSenderParams{
    SenderID:    "LOJASOL",
    Description: &desc,
    // PartnerClientID: &clientID, // partner accounts: request it for one of your clients
})

// Supporting documents: PDF, PNG or JPEG, up to 5 MB, max 5 per Sender ID.
f, _ := os.Open("alvara.pdf")
defer f.Close()
doc, err := cb.Senders.UploadDocument(ctx, id, "alvara.pdf", "application/pdf", f) // "" infers from the extension
docs, err := cb.Senders.ListDocuments(ctx, id)
data, err := cb.Senders.DownloadDocument(ctx, doc.ID)
err = cb.Senders.DeleteDocument(ctx, doc.ID)

// Follow the review
s, err := cb.Senders.Get(ctx, id)
switch s.Status {
case castbrick.SenderStatusApproved:
case castbrick.SenderStatusRejected:
    fmt.Println(*s.RejectionReason)
}

senders, err := cb.Senders.List(ctx)
err = cb.Senders.Update(ctx, id, castbrick.UpdateSenderParams{SenderID: "LOJASOL", IsDefault: true}) // renaming goes back to Pending
err = cb.Senders.Delete(ctx, id)
```

Validation errors (`Sender.Required`, `Sender.InvalidFormat`, `SenderIdAlreadyExists`) come back as a
400 `*castbrick.APIError`; an unknown ID as 404 `Sender.NotFound`.

Instead of polling, subscribe to the `SenderApproved` / `SenderRejected` webhook events:

```go
case castbrick.WebhookEventSenderApproved, castbrick.WebhookEventSenderRejected:
    var p castbrick.SenderReviewedPayload
    _ = json.Unmarshal(env.Data, &p)
    // p.Status, p.RejectionReason (rejections), p.PartnerClientID (partner clients)
```

## Partner accounts (resellers)

Partner accounts manage their own clients: monthly limits, allocated SMS balance,
client API keys, sender IDs, a read-only client portal and monthly statements.
Use a session or a **Full** API key that is not sandbox and not linked to a client.

```go
// Report for the current month (or pass From/To)
report, err := cb.Partner.ListClients(ctx, castbrick.ListPartnerClientsOptions{Search: "loja"})

// Create / update / delete
limit := 1000
id, err := cb.Partner.CreateClient(ctx, castbrick.SavePartnerClientRequest{
    Name:            "Loja A",
    MonthlySmsLimit: &limit, // nil = no limit
})
price := 12.5
err = cb.Partner.UpdateClient(ctx, id, castbrick.SavePartnerClientRequest{
    Name:              "Loja A",
    MonthlySmsLimit:   &limit,
    ResalePricePerSms: &price, // nil keeps the current value; ClearResalePrice: true removes it
})
detail, err := cb.Partner.GetClient(ctx, id, 6) // last 6 months
err = cb.Partner.DeleteClient(ctx, id)

// Pause / resume all sends of a client
err = cb.Partner.SuspendClient(ctx, id, "Pagamento em atraso")
err = cb.Partner.ResumeClient(ctx, id)

// Allocated balance (negative amount removes SMS)
balance, err := cb.Partner.Allocate(ctx, id, 500, "Pack dezembro")

// SMS-only API key for the client (Key is shown only once)
key, err := cb.Partner.CreateClientKey(ctx, id, "Integração")
err = cb.Partner.RevokeClientKey(ctx, id, key.ID)

// Link existing keys / senders to a client ("" unlinks)
err = cb.Partner.AssignKey(ctx, "key-id", id)
err = cb.Partner.AssignSender(ctx, "sender-id", id)

// Read-only client portal (GET /public/partner-portal/{token})
token, err := cb.Partner.EnablePortal(ctx, id)
err = cb.Partner.DisablePortal(ctx, id)

// Monthly statement
stmt, err := cb.Partner.GetStatement(ctx, id, "2026-11")
html, err := cb.Partner.GetStatementFile(ctx, id, "2026-11", "html") // or "xlsx"
xlsx, err := cb.Partner.ExportClients(ctx, castbrick.ListPartnerClientsOptions{})

// Import clients from CSV (header: name;contactName;email;phone;limit;notes — "," or ";")
f, _ := os.Open("clientes.csv")
defer f.Close()
res, err := cb.Partner.ImportClients(ctx, "clientes.csv", f)
fmt.Println(res.Created, res.Skipped, res.Errors)

// SMS sent by one client
page, err := cb.SMS.List(ctx, castbrick.ListSmsOptions{PartnerClientID: id})
```

### Partner webhooks

```go
var env castbrick.WebhookEnvelope
_ = json.Unmarshal(body, &env)
switch env.Event {
case castbrick.WebhookEventPartnerClientLimitReached:
    var p castbrick.PartnerClientLimitReachedPayload
    _ = json.Unmarshal(env.Data, &p)
    // p.Reason: castbrick.PartnerLimitReasonMonthlyLimit | castbrick.PartnerLimitReasonAllocationExhausted
case "SmsDelivered", "SmsSent", "SmsFailed":
    var p castbrick.SmsWebhookPayload
    _ = json.Unmarshal(env.Data, &p)
    // p.PartnerClientID is non-nil only for messages of a partner client
}
```

Sends with a key linked to a client may fail with `PartnerClient.Suspended`,
`PartnerClient.MonthlyLimitReached` or `PartnerClient.InsufficientBalance` (returned as `*castbrick.APIError`).

## Live interactions

`cb.Live` runs live polls, votes, word clouds, audience Q&A and quizzes. Participants answer
on the web (link or QR code) at `https://castbrick.co/e/{code}`; the presenter screen is
`https://castbrick.co/present/{presenterToken}` — treat the presenter token like a secret.
Needs an API key with full permission (SMS-only keys get `403`).

```go
id, err := cb.Live.CreateSession(ctx, castbrick.SaveLiveSessionRequest{Title: "Town hall"})
session, err := cb.Live.GetSession(ctx, id) // session.Code, session.PresenterToken, session.Activities
page, err := cb.Live.ListSessions(ctx, castbrick.ListLiveSessionsOptions{Page: 1, PageSize: 20, Search: "town"})

pollID, err := cb.Live.CreateActivity(ctx, id, castbrick.SaveLiveActivityRequest{
    Type:          castbrick.LiveActivityPoll,
    Title:         "Which topic next?",
    Options:       []castbrick.LiveOptionInput{{Label: "Pricing"}, {Label: "Roadmap"}, {Label: "Hiring"}},
    AllowMultiple: true,
    MaxChoices:    2,
})
quizID, err := cb.Live.CreateActivity(ctx, id, castbrick.SaveLiveActivityRequest{
    Type:    castbrick.LiveActivityQuiz,
    Title:   "Capital of Angola?",
    Options: []castbrick.LiveOptionInput{{Label: "Luanda", IsCorrect: true}, {Label: "Benguela"}},
})

err = cb.Live.StartSession(ctx, id)
err = cb.Live.OpenActivity(ctx, pollID) // one open activity at a time
err = cb.Live.CloseActivity(ctx, pollID)

results, err := cb.Live.GetResults(ctx, id) // options (count/percent), words, texts, Leaderboard

// Moderation
err = cb.Live.ApproveResponse(ctx, responseID)         // Q&A question → shown on screen
err = cb.Live.RejectResponse(ctx, responseID)
n, err := cb.Live.SetWordHidden(ctx, cloudID, "spam", true) // false shows it again

err = cb.Live.EndSession(ctx, id) // closes the open activity; cannot be undone
```

Webhook events `WebhookEventLiveSessionStarted`, `WebhookEventLiveActivityClosed` and
`WebhookEventLiveSessionEnded` (payloads `LiveSessionStartedPayload`, `LiveActivityClosedPayload`,
`LiveSessionEndedPayload`) carry the session and its results. They are never sent per vote.

## Error handling

```go
_, err := cb.SMS.Send(ctx, castbrick.SendSmsOptions{...})

var apiErr *castbrick.APIError
switch {
case errors.As(err, &apiErr):
    // apiErr.Message holds the API error message, apiErr.Body the raw body (max 64 KiB).
    fmt.Printf("%d: %s\n", apiErr.StatusCode, apiErr.Message)
    // 401 → invalid or revoked API key
    // 402 → insufficient credits
    // 422 → validation error
case errors.Is(err, castbrick.ErrInvalidID):
    // An ID was empty or contained characters such as "/", "?", "#" or "..".
case errors.Is(err, castbrick.ErrInvalidConfig):
    // Empty API key or an unsafe base URL (see "Security").
}
```

On error, methods return a `nil` result together with the error.

## Custom HTTP client

```go
// An empty base URL selects the production API.
cb := castbrick.NewWithOptions("your_api_key", "", &http.Client{
    Timeout: 10 * time.Second,
})
```

A custom client is used as-is: always set a `Timeout`.

## Security

The SDK applies these safeguards by default:

- **Resource IDs are validated and escaped.** IDs that are empty, longer than 256 characters, or contain `/`, `\`, `?`, `#`, `%`, control characters, `.` or `..` are rejected with `ErrInvalidID` before any request is sent. This means an ID taken from user input cannot redirect a call to another endpoint.
- **HTTPS is required.** The base URL must use `https`. Plain `http` is only accepted for `localhost`, `127.0.0.1` and `::1`. URLs with credentials, a query or a fragment are rejected.
- **The API key stays on its origin.** The default HTTP client refuses redirects that change scheme or host (including the port).
- **Requests are bounded.** The default client times out after 30 seconds, and responses over 10 MiB are rejected with `ErrResponseTooLarge`.
- **Errors are safe to log.** `APIError.Error()` is truncated to 512 bytes and has control characters removed.

Recommendations for applications that use the SDK:

- Keep the API key in a secret manager or environment variable, never in source code.
- Validate the format of IDs that come from your own users (for example as UUIDs) before passing them to the SDK, and check that they belong to the current user.
- Never fill `InitiatePaymentRequest` redirect URLs from user input without an allowlist.
- Pass a `context` with a deadline to every call.
- Build your application with a supported, patched Go release, because security fixes in `net/http` and `crypto/tls` come from your toolchain.

To report a vulnerability, see [SECURITY.md](SECURITY.md).

## License

MIT
