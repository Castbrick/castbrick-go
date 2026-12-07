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

## Error handling

```go
_, err := cb.SMS.Send(ctx, castbrick.SendSmsOptions{...})
var apiErr *castbrick.APIError
if errors.As(err, &apiErr) {
    fmt.Printf("%d: %s\n", apiErr.StatusCode, apiErr.Body)
    // 401 → invalid or revoked API key
    // 402 → insufficient credits
    // 422 → validation error
}
```

## Custom HTTP client

```go
cb := castbrick.NewWithOptions("your_api_key", "https://api.castbrick.co", &http.Client{
    Timeout: 10 * time.Second,
})
```

## License

MIT
