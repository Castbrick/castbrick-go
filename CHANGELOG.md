# Changelog

## 0.6.0 — 2026-12-17

Additive release — no public signatures changed.

### New Features
- **Sender IDs (`SendersResource`, `cb.Senders`)** — request and track SMS Sender IDs by API (for example a
  reseller requesting one for a client): `List`, `Get`, `Create`, `Update`, `Delete`, `UploadDocument`,
  `ListDocuments`, `DownloadDocument`, `DeleteDocument`.
- New types: `Sender`, `CreateSenderParams` (optional `PartnerClientID`), `UpdateSenderParams`, `SenderDocument`
  and status constants `SenderStatusPending`, `SenderStatusApproved`, `SenderStatusRejected`.
- **Webhooks** — constants `WebhookEventSenderApproved`, `WebhookEventSenderRejected` and payload
  `SenderReviewedPayload`.

### Notes
- `UploadDocument` sends the part `Content-Type` (the API accepts only PDF, PNG and JPEG); an empty content type
  is inferred from the file extension. Control characters are rejected in the content type and replaced in the
  file name. `Partner.AssignSender` is unchanged.

---

## 0.5.0 — 2026-12-10

Additive release — no public signatures changed.

### New Features
- **Live interactions (`LiveResource`, `cb.Live`)** — polls, votes, word clouds, audience Q&A and quizzes:
  `ListSessions`, `CreateSession`, `GetSession`, `UpdateSession`, `DeleteSession`, `StartSession`,
  `EndSession`, `GetResults`, `CreateActivity`, `UpdateActivity`, `DeleteActivity`, `OpenActivity`,
  `CloseActivity`, `ApproveResponse`, `RejectResponse`, `SetWordHidden`.
- New types: `LiveSession`, `LiveSessionListItem`, `LiveActivity`, `LiveOption`, `SaveLiveSessionRequest`,
  `SaveLiveActivityRequest`, `LiveOptionInput`, `LiveSessionResults`, `LiveActivityResults`,
  `LiveOptionResult`, `LiveWordResult`, `LiveTextResult`, `LiveLeaderboardEntry`, `ListLiveSessionsOptions`
  and activity type constants `LiveActivityPoll`, `LiveActivityVote`, `LiveActivityWordCloud`,
  `LiveActivityQnA`, `LiveActivityQuiz`.
- **Webhooks** — constants `WebhookEventLiveSessionStarted`, `WebhookEventLiveSessionEnded`,
  `WebhookEventLiveActivityClosed` and payloads `LiveSessionStartedPayload`, `LiveActivityClosedPayload`,
  `LiveSessionEndedPayload`.

### Notes
- `/live` routes need an API key with full permission (SMS-only keys get 403). IDs go through the same
  validation/escaping as every other resource.

---

## 0.4.0 — 2026-12-08

Partner API (additive — no public signatures changed) plus the 0.3.1 fixes and security hardening below,
which were never tagged separately.

### New Features
- **Partner API (`PartnerResource`, `cb.Partner`)** — manage the clients of a partner (reseller) account:
  `ListClients`, `ExportClients` (xlsx), `GetClient`, `CreateClient`, `UpdateClient`, `DeleteClient`,
  `SuspendClient`, `ResumeClient`, `Allocate`, `CreateClientKey`, `RevokeClientKey`, `EnablePortal`,
  `DisablePortal`, `GetStatement` (JSON), `GetStatementFile` (xlsx/html), `ImportClients` (CSV upload),
  `AssignKey`, `AssignSender`.
- New types: `PartnerClient`, `PartnerClientsReport`, `PartnerClientDetail`, `SavePartnerClientRequest`,
  `PartnerClientStatement`, `PartnerClientImportResult`, `CreatedPartnerClientKey` and related.
- **`ListSmsOptions.PartnerClientID`** — filter `SMS.List` by partner client.
- **`SmsMessage.PartnerClientID`** — optional (`*string`, omitempty).
- **Webhooks** — `WebhookEnvelope`, `SmsWebhookPayload` (optional `PartnerClientID`, present only for partner-client messages),
  `PartnerClientLimitReachedPayload`, constant `WebhookEventPartnerClientLimitReached` and reason constants
  `PartnerLimitReasonMonthlyLimit` / `PartnerLimitReasonAllocationExhausted`.

### Notes
- Partner routes require a session or a Full, non-sandbox API key not linked to a client (otherwise 403 `Partner.ApiKeyNotAllowed`).
- Send/verify may now return `PartnerClient.Suspended`, `PartnerClient.MonthlyLimitReached` or `PartnerClient.InsufficientBalance` (as `*APIError`) for keys linked to a partner client.

---

## 0.3.1 — not tagged separately (shipped in 0.4.0)

### Bug Fixes
- **Build** — `v0.3.0` was tagged from a commit where `billing.go`, `segments.go`, `templates.go` and `webhooks.go` called `Client.newRequest` and `Client.do(req, out)`, which did not exist yet. The module did not compile for any consumer. `v0.3.0` is now retracted in `go.mod`.
- **Results on error** — methods now return a `nil` result together with the error, instead of a pointer to an empty value.

### Security
- **Path injection** — resource IDs are validated and escaped with `url.PathEscape` before being added to the request path. Values such as `../webhooks/abc` or `id?status=all` used to reach the API as a different endpoint or query. They are now rejected with `ErrInvalidID`.
- **Unbounded response reads** — response bodies are capped at 10 MiB (`ErrResponseTooLarge`). `APIError.Body` is capped at 64 KiB, and `APIError.Error()` at 512 bytes with control characters removed.
- **No default timeout** — the default HTTP client now has a 30 second timeout.
- **API key forwarded on redirects** — the default HTTP client refuses redirects that change scheme, host or port, so the `Authorization` header is never sent to another origin.
- **Insecure base URL** — the base URL must use `https` (plain `http` is only allowed for loopback hosts) and must not contain credentials, a query or a fragment. An empty API key is rejected. Invalid settings make every call fail with `ErrInvalidConfig`.

### Improvements
- `APIError.Message` — the error message parsed from the JSON body (`message`, `error`, `detail` or `title`).
- A `User-Agent: castbrick-go` header is sent with every request.
- Query strings are built with `url.Values` in every resource.
- CI runs on every push and pull request: `gofmt`, `go build`, `go vet` and `go test -race` on the `go.mod` version and on stable Go, plus `govulncheck`. GitHub Actions are pinned to commit SHAs and use read-only permissions.

### Migration notes
- No public signatures changed.
- Code that read fields from the result of a failed call must check `err` first. The result is now `nil`.
- Code that used `http://` against a non-local host, or an empty API key, now gets `ErrInvalidConfig`.

---

## 0.2.0 — 2026-07-18

### New Features
- **Billing API (`BillingResource`)** — access credit balance, list packages, initiate payments, and view transactions.
- **Segments API (`SegmentsResource`)** — list, create, update, and delete dynamic audience segments.
- **Templates API (`TemplatesResource`)** — list, create, update, and delete message templates.
- **Webhooks API (`WebhooksResource`)** — register endpoints, toggle status, test delivery, list logs, and retry failed webhooks.
- **`models.go`** — added structs required for `Template`, `Webhook`, `Segment`, and `Billing` payloads and responses.

---

## 0.1.3 — 2026-06-01

### Bug Fixes
- **`SMS.CancelScheduled()`** — fixed endpoint from `POST /sms/cancel-scheduled` to `DELETE /sms/{id}` (was completely broken)
- **`Contacts.CreateList()`** — now correctly returns `(string, error)` (the new list ID) instead of trying to deserialize a `*ContactList` object
- **`Contacts.Create()`** — removed unsupported `emails` parameter; API only accepts `phoneNumbers`. Signature changed from `Create(ctx, emails, phoneNumbers string)` to `Create(ctx, phoneNumbers string)`
- **`defaultBaseURL`** — corrected to `https://api.castbrick.co` (was `https://api.castbrick.co/v1`, causing all requests to 404)

### New Features
- **`SMS.Send()`** — added `Fallback *bool` field to `SendSmsOptions` to control sender ID fallback behaviour
- **`SMS.List()`** — signature changed to accept `ListSmsOptions` struct with optional `Status`, `Phone`, `From` and `To` filter fields
- **`ListSmsOptions`** — new exported type for `SMS.List()` parameters

### Breaking Changes
- `SMS.List(ctx, page, pageSize int)` → `SMS.List(ctx, ListSmsOptions{Page, PageSize, ...})`
- `Contacts.Create(ctx, emails, phoneNumbers string)` → `Contacts.Create(ctx, phoneNumbers string)`
- `Contacts.CreateList(ctx, name string) (*ContactList, error)` → `Contacts.CreateList(ctx, name string) (string, error)`

---

## 0.1.2

- Initial release.
