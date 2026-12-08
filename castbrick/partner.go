package castbrick

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// PartnerResource manages the clients of a partner (reseller) account.
//
// All routes live under /partner. They accept a session JWT or an API key;
// API keys must have Full permission, must not be sandbox keys and must not
// be linked to a partner client, otherwise the API answers 403
// (Partner.ApiKeyNotAllowed). The tenant must be a partner account.
type PartnerResource struct{ c *Client }

// ── Models ───────────────────────────────────────────────────────────────────

// PartnerClient is a row of the partner clients report.
type PartnerClient struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	ContactName       *string    `json:"contactName,omitempty"`
	ContactEmail      *string    `json:"contactEmail,omitempty"`
	ContactPhone      *string    `json:"contactPhone,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
	MonthlySmsLimit   *int       `json:"monthlySmsLimit,omitempty"`
	UsedThisMonth     int        `json:"usedThisMonth"`
	Sent              int        `json:"sent"`
	Delivered         int        `json:"delivered"`
	Failed            int        `json:"failed"`
	Cost              float64    `json:"cost"`
	Keys              int        `json:"keys"`
	Senders           int        `json:"senders"`
	LastSentAt        *time.Time `json:"lastSentAt,omitempty"`
	VerificationsSent int        `json:"verificationsSent"`
	SuspendedAt       *time.Time `json:"suspendedAt,omitempty"`
	UsesAllocation    bool       `json:"usesAllocation"`
	AllocationBalance *int       `json:"allocationBalance,omitempty"`
	ResalePricePerSms *float64   `json:"resalePricePerSms,omitempty"`
}

// PartnerClientsTotals aggregates the report period across all clients.
type PartnerClientsTotals struct {
	Clients   int     `json:"clients"`
	Sent      int     `json:"sent"`
	Delivered int     `json:"delivered"`
	Failed    int     `json:"failed"`
	Cost      float64 `json:"cost"`
	AtLimit   int     `json:"atLimit"`
}

// PartnerClientsReport is returned by Partner.ListClients.
type PartnerClientsReport struct {
	From   time.Time            `json:"from"`
	To     time.Time            `json:"to"`
	Totals PartnerClientsTotals `json:"totals"`
	Items  []PartnerClient      `json:"items"`
}

// PartnerClientKey is an API key linked to a partner client (key is masked).
type PartnerClientKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Key        string     `json:"key"`
	Permission string     `json:"permission"`
	IsActive   bool       `json:"isActive"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// PartnerClientSender is a sender ID linked to a partner client.
type PartnerClientSender struct {
	ID        string `json:"id"`
	SenderID  string `json:"senderId"`
	Status    string `json:"status"`
	IsDefault bool   `json:"isDefault"`
}

// PartnerClientMonth is the usage/billing summary of one month (period "yyyy-MM").
type PartnerClientMonth struct {
	Period            string   `json:"period"`
	Sent              int      `json:"sent"`
	Delivered         int      `json:"delivered"`
	Failed            int      `json:"failed"`
	Cost              float64  `json:"cost"`
	AmountKz          *float64 `json:"amountKz,omitempty"`
	VerificationsSent int      `json:"verificationsSent"`
	ResaleAmountKz    *float64 `json:"resaleAmountKz,omitempty"`
	MarginKz          *float64 `json:"marginKz,omitempty"`
}

// PartnerClientAllocation is an allocation movement (positive = given, negative = removed).
type PartnerClientAllocation struct {
	ID        string    `json:"id"`
	Amount    int       `json:"amount"`
	Note      *string   `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// PartnerClientDetail is returned by Partner.GetClient.
type PartnerClientDetail struct {
	ID                string                    `json:"id"`
	Name              string                    `json:"name"`
	ContactName       *string                   `json:"contactName,omitempty"`
	ContactEmail      *string                   `json:"contactEmail,omitempty"`
	ContactPhone      *string                   `json:"contactPhone,omitempty"`
	Notes             *string                   `json:"notes,omitempty"`
	CreatedAt         time.Time                 `json:"createdAt"`
	MonthlySmsLimit   *int                      `json:"monthlySmsLimit,omitempty"`
	UsedThisMonth     int                       `json:"usedThisMonth"`
	LastSentAt        *time.Time                `json:"lastSentAt,omitempty"`
	UnitPriceKz       *float64                  `json:"unitPriceKz,omitempty"`
	Keys              []PartnerClientKey        `json:"keys"`
	Senders           []PartnerClientSender     `json:"senders"`
	Months            []PartnerClientMonth      `json:"months"`
	SuspendedAt       *time.Time                `json:"suspendedAt,omitempty"`
	SuspendedReason   *string                   `json:"suspendedReason,omitempty"`
	ResalePricePerSms *float64                  `json:"resalePricePerSms,omitempty"`
	UsesAllocation    bool                      `json:"usesAllocation"`
	AllocatedTotal    *int                      `json:"allocatedTotal,omitempty"`
	AllocationBalance *int                      `json:"allocationBalance,omitempty"`
	Allocations       []PartnerClientAllocation `json:"allocations,omitempty"`
	NotifyContact     bool                      `json:"notifyContact"`
	PortalToken       *string                   `json:"portalToken,omitempty"`
}

// SavePartnerClientRequest is the body of Partner.CreateClient and Partner.UpdateClient.
//
// On update, Name, the contact fields, Notes and MonthlySmsLimit are always
// written (nil clears them; nil MonthlySmsLimit = no limit). ResalePricePerSms,
// UsesAllocation and NotifyContact keep their current value when nil. Set
// ClearResalePrice to remove the resale price.
type SavePartnerClientRequest struct {
	Name              string   `json:"name"`
	ContactName       *string  `json:"contactName,omitempty"`
	ContactEmail      *string  `json:"contactEmail,omitempty"`
	ContactPhone      *string  `json:"contactPhone,omitempty"`
	Notes             *string  `json:"notes,omitempty"`
	MonthlySmsLimit   *int     `json:"monthlySmsLimit,omitempty"`
	ResalePricePerSms *float64 `json:"resalePricePerSms,omitempty"`
	UsesAllocation    *bool    `json:"usesAllocation,omitempty"`
	NotifyContact     *bool    `json:"notifyContact,omitempty"`
	ClearResalePrice  bool     `json:"clearResalePrice,omitempty"`
}

// CreatedPartnerClientKey is returned by Partner.CreateClientKey. Key is the
// full secret and is only returned once.
type CreatedPartnerClientKey struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Key  string `json:"key"`
}

// PartnerClientImportError describes a CSV line that could not be imported.
type PartnerClientImportError struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// PartnerClientImportResult is returned by Partner.ImportClients.
type PartnerClientImportResult struct {
	Created int                        `json:"created"`
	Skipped int                        `json:"skipped"`
	Errors  []PartnerClientImportError `json:"errors"`
}

// PartnerStatementDay is one day of a monthly statement.
type PartnerStatementDay struct {
	Date              string `json:"date"`
	Sms               int    `json:"sms"`
	VerificationsSent int    `json:"verificationsSent"`
}

// PartnerStatementSender is the per-sender breakdown of a statement.
type PartnerStatementSender struct {
	SenderID string `json:"senderId"`
	Sms      int    `json:"sms"`
}

// PartnerClientStatement is the monthly statement of a client (JSON format).
type PartnerClientStatement struct {
	PartnerName       string                   `json:"partnerName"`
	PartnerLogoURL    *string                  `json:"partnerLogoUrl,omitempty"`
	ClientID          string                   `json:"clientId"`
	ClientName        string                   `json:"clientName"`
	ContactName       *string                  `json:"contactName,omitempty"`
	ContactEmail      *string                  `json:"contactEmail,omitempty"`
	Period            string                   `json:"period"`
	Sent              int                      `json:"sent"`
	Delivered         int                      `json:"delivered"`
	Failed            int                      `json:"failed"`
	VerificationsSent int                      `json:"verificationsSent"`
	Billable          int                      `json:"billable"`
	ResalePricePerSms *float64                 `json:"resalePricePerSms,omitempty"`
	ResaleAmountKz    *float64                 `json:"resaleAmountKz,omitempty"`
	Days              []PartnerStatementDay    `json:"days"`
	Senders           []PartnerStatementSender `json:"senders"`
}

// ListPartnerClientsOptions contains optional filters for Partner.ListClients.
// From/To default to the current month (Angola time) on the server.
type ListPartnerClientsOptions struct {
	From   *time.Time
	To     *time.Time
	Search string
}

func (o ListPartnerClientsOptions) query() string {
	q := url.Values{}
	if o.From != nil {
		q.Set("from", o.From.UTC().Format(time.RFC3339))
	}
	if o.To != nil {
		q.Set("to", o.To.UTC().Format(time.RFC3339))
	}
	if o.Search != "" {
		q.Set("search", o.Search)
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

// ── Clients ──────────────────────────────────────────────────────────────────

// ListClients returns the partner clients with usage for the period, limits and balances.
func (r *PartnerResource) ListClients(ctx context.Context, opts ListPartnerClientsOptions) (*PartnerClientsReport, error) {
	var out PartnerClientsReport
	if err := r.c.get(ctx, "/partner/clients"+opts.query(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ExportClients downloads the clients report for the period as an .xlsx file.
func (r *PartnerResource) ExportClients(ctx context.Context, opts ListPartnerClientsOptions) ([]byte, error) {
	req, err := r.c.newRequest(ctx, http.MethodGet, "/partner/clients/export"+opts.query(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	return r.c.doRaw(req)
}

// GetClient returns the client detail with keys, senders, allocations and the
// last months of usage. months <= 0 uses the server default (6).
func (r *PartnerResource) GetClient(ctx context.Context, id string, months int) (*PartnerClientDetail, error) {
	path, err := pathf("/partner/clients/%s", id)
	if err != nil {
		return nil, err
	}
	if months > 0 {
		path += "?months=" + strconv.Itoa(months)
	}
	var out PartnerClientDetail
	if err := r.c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateClient creates a client and returns its ID.
func (r *PartnerResource) CreateClient(ctx context.Context, data SavePartnerClientRequest) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := r.c.post(ctx, "/partner/clients", data, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

// UpdateClient updates a client. See SavePartnerClientRequest for field semantics.
func (r *PartnerResource) UpdateClient(ctx context.Context, id string, data SavePartnerClientRequest) error {
	path, err := pathf("/partner/clients/%s", id)
	if err != nil {
		return err
	}
	return r.c.put(ctx, path, data, nil)
}

// DeleteClient deletes a client. Its keys and senders stay in the account, unlinked.
func (r *PartnerResource) DeleteClient(ctx context.Context, id string) error {
	path, err := pathf("/partner/clients/%s", id)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, path)
}

// SuspendClient pauses every send of the client without revoking its keys.
// reason is optional (empty = none).
func (r *PartnerResource) SuspendClient(ctx context.Context, id, reason string) error {
	body := map[string]any{}
	if reason != "" {
		body["reason"] = reason
	}
	path, err := pathf("/partner/clients/%s/suspend", id)
	if err != nil {
		return err
	}
	return r.c.post(ctx, path, body, nil)
}

// ResumeClient resumes the sends of a suspended client.
func (r *PartnerResource) ResumeClient(ctx context.Context, id string) error {
	path, err := pathf("/partner/clients/%s/resume", id)
	if err != nil {
		return err
	}
	return r.c.post(ctx, path, map[string]any{}, nil)
}

// Allocate gives (positive amount) or removes (negative amount) SMS from the
// client's allocated balance and returns the new balance. note is optional.
func (r *PartnerResource) Allocate(ctx context.Context, id string, amount int, note string) (int, error) {
	body := map[string]any{"amount": amount}
	if note != "" {
		body["note"] = note
	}
	var out struct {
		Balance int `json:"balance"`
	}
	path, err := pathf("/partner/clients/%s/allocations", id)
	if err != nil {
		return 0, err
	}
	if err := r.c.post(ctx, path, body, &out); err != nil {
		return 0, err
	}
	return out.Balance, nil
}

// CreateClientKey creates an SMS-only API key linked to the client. The full
// key is only returned in this response. name is optional.
func (r *PartnerResource) CreateClientKey(ctx context.Context, clientID, name string) (*CreatedPartnerClientKey, error) {
	body := map[string]any{}
	if name != "" {
		body["name"] = name
	}
	var out CreatedPartnerClientKey
	path, err := pathf("/partner/clients/%s/keys", clientID)
	if err != nil {
		return nil, err
	}
	if err := r.c.post(ctx, path, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeClientKey revokes an API key of the client.
func (r *PartnerResource) RevokeClientKey(ctx context.Context, clientID, keyID string) error {
	path, err := pathf("/partner/clients/%s/keys/%s", clientID, keyID)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, path)
}

// EnablePortal creates (or renews) the read-only portal link of the client and
// returns its token. Any previous token stops working. The public portal is
// served at GET /public/partner-portal/{token}.
func (r *PartnerResource) EnablePortal(ctx context.Context, clientID string) (string, error) {
	var out struct {
		Token string `json:"token"`
	}
	path, err := pathf("/partner/clients/%s/portal", clientID)
	if err != nil {
		return "", err
	}
	if err := r.c.post(ctx, path, map[string]any{}, &out); err != nil {
		return "", err
	}
	return out.Token, nil
}

// DisablePortal disables the client's portal link.
func (r *PartnerResource) DisablePortal(ctx context.Context, clientID string) error {
	path, err := pathf("/partner/clients/%s/portal", clientID)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, path)
}

// GetStatement returns the monthly statement of the client as JSON.
// period is "yyyy-MM"; empty uses the server default (current month).
func (r *PartnerResource) GetStatement(ctx context.Context, clientID, period string) (*PartnerClientStatement, error) {
	path, err := statementPath(clientID, period, "")
	if err != nil {
		return nil, err
	}
	var out PartnerClientStatement
	if err := r.c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetStatementFile downloads the monthly statement rendered as "xlsx" or
// "html" (white-label, print-ready). period is "yyyy-MM" or empty.
func (r *PartnerResource) GetStatementFile(ctx context.Context, clientID, period, format string) ([]byte, error) {
	if format != "xlsx" && format != "html" {
		return nil, fmt.Errorf("castbrick: unsupported statement format %q (use \"xlsx\" or \"html\")", format)
	}
	path, err := statementPath(clientID, period, format)
	if err != nil {
		return nil, err
	}
	req, err := r.c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	return r.c.doRaw(req)
}

func statementPath(clientID, period, format string) (string, error) {
	q := url.Values{}
	if period != "" {
		q.Set("period", period)
	}
	if format != "" {
		q.Set("format", format)
	}
	path, err := pathf("/partner/clients/%s/statement", clientID)
	if err != nil {
		return "", err
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return path, nil
}

// ImportClients imports clients from a CSV file (max 2 MB). The header must
// contain "name" (or "nome"); optional columns: contactName, email/contactEmail,
// phone/telefone/contactPhone, limit/limite/monthlySmsLimit, notes/notas.
// Separator is "," or ";".
func (r *PartnerResource) ImportClients(ctx context.Context, fileName string, csv io.Reader) (*PartnerClientImportResult, error) {
	if fileName == "" {
		fileName = "clients.csv"
	}
	var out PartnerClientImportResult
	if err := r.c.postMultipartFile(ctx, "/partner/clients/import", "file", fileName, csv, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ── Assignments ──────────────────────────────────────────────────────────────

// AssignKey links an existing API key to a client. An empty clientID unlinks it.
func (r *PartnerResource) AssignKey(ctx context.Context, keyID, clientID string) error {
	path, err := pathf("/partner/keys/%s/client", keyID)
	if err != nil {
		return err
	}
	return r.c.put(ctx, path, assignBody(clientID), nil)
}

// AssignSender links an existing sender ID to a client. An empty clientID unlinks it.
func (r *PartnerResource) AssignSender(ctx context.Context, senderID, clientID string) error {
	path, err := pathf("/partner/senders/%s/client", senderID)
	if err != nil {
		return err
	}
	return r.c.put(ctx, path, assignBody(clientID), nil)
}

func assignBody(clientID string) map[string]any {
	if clientID == "" {
		return map[string]any{"clientId": nil}
	}
	return map[string]any{"clientId": clientID}
}
