package castbrick

import (
	"encoding/json"
	"time"
)

// PagedResult is a generic paginated response.
type PagedResult[T any] struct {
	Items           []T  `json:"items"`
	TotalCount      int  `json:"totalCount"`
	PageNumber      int  `json:"pageNumber"`
	TotalPages      int  `json:"totalPages"`
	HasNextPage     bool `json:"hasNextPage"`
	HasPreviousPage bool `json:"hasPreviousPage"`
}

// ── SMS ──────────────────────────────────────────────────────────────────────

type SendSmsResponse struct {
	MessageID      string `json:"messageId"`
	Status         string `json:"status"`
	RecipientCount int    `json:"recipientCount"`
	Error          string `json:"error,omitempty"`
	Timestamp      string `json:"timestamp"`
}

type SmsMessage struct {
	ID             string     `json:"id"`
	ContactName    *string    `json:"contactName,omitempty"`
	RecipientPhone string     `json:"recipientPhone"`
	Message        string     `json:"message"`
	CampaignName   *string    `json:"campaignName,omitempty"`
	CampaignID     *string    `json:"campaignId,omitempty"`
	SenderID       *string    `json:"senderId,omitempty"`
	Status         string     `json:"status"`
	ErrorMessage   *string    `json:"errorMessage,omitempty"`
	RetryCount     int        `json:"retryCount"`
	ScheduledAt    *time.Time `json:"scheduledAt,omitempty"`
	SentAt         *time.Time `json:"sentAt,omitempty"`
	DeliveredAt    *time.Time `json:"deliveredAt,omitempty"`
	// PartnerClientID is set only when the message belongs to a partner client.
	PartnerClientID *string `json:"partnerClientId,omitempty"`
}

// ── Contacts ─────────────────────────────────────────────────────────────────

type Contact struct {
	ID          string    `json:"id"`
	Name        string    `json:"name,omitempty"`
	PhoneNumber string    `json:"phoneNumber,omitempty"`
	Email       string    `json:"email,omitempty"`
	TenantID    string    `json:"tenantId"`
	CreatedAt   time.Time `json:"createdAt"`
}

type ContactList struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	TenantID     string    `json:"tenantId"`
	ContactCount int       `json:"contactCount"`
	CreatedAt    time.Time `json:"createdAt"`
}

// ── Broadcasts ───────────────────────────────────────────────────────────────

type Broadcast struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Status        string     `json:"status"`
	Message       string     `json:"message"`
	SenderID      string     `json:"senderId,omitempty"`
	ContactListID string     `json:"contactListId,omitempty"`
	ScheduledAt   *time.Time `json:"scheduledAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// ── Templates ────────────────────────────────────────────────────────────────

type Template struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	Subject   *string   `json:"subject,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateTemplateRequest struct {
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Subject *string `json:"subject,omitempty"`
}

type UpdateTemplateRequest struct {
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Subject *string `json:"subject,omitempty"`
}

// ── Webhooks ─────────────────────────────────────────────────────────────────

type Webhook struct {
	ID        string    `json:"id"`
	Endpoint  string    `json:"endpoint"`
	EventType string    `json:"eventType"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
}

// WebhookEnvelope is the body CastBrick POSTs to webhook endpoints. Decode
// Data into the payload type that matches Event (e.g. SmsWebhookPayload or
// PartnerClientLimitReachedPayload).
type WebhookEnvelope struct {
	Event     string          `json:"event"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// Webhook event types introduced for partner accounts.
const (
	// WebhookEventPartnerClientLimitReached fires when a partner client hits its
	// monthly SMS limit or runs out of allocated balance.
	WebhookEventPartnerClientLimitReached = "PartnerClientLimitReached"
)

// Webhook event types of live interactions. They are never sent per vote.
const (
	// WebhookEventLiveSessionStarted fires when a session goes live (LiveSessionStartedPayload).
	WebhookEventLiveSessionStarted = "LiveSessionStarted"
	// WebhookEventLiveSessionEnded fires when a session ends, with a summary of
	// its results (LiveSessionEndedPayload).
	WebhookEventLiveSessionEnded = "LiveSessionEnded"
	// WebhookEventLiveActivityClosed fires when an activity closes, with its
	// final results (LiveActivityClosedPayload).
	WebhookEventLiveActivityClosed = "LiveActivityClosed"
)

// LiveSessionStartedPayload is the payload of the LiveSessionStarted webhook event.
type LiveSessionStartedPayload struct {
	SessionID string     `json:"sessionId"`
	Title     string     `json:"title"`
	Code      string     `json:"code"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
}

// LiveActivityClosedPayload is the payload of the LiveActivityClosed webhook event.
type LiveActivityClosedPayload struct {
	SessionID string               `json:"sessionId"`
	Title     string               `json:"title"`
	Code      string               `json:"code"`
	Activity  *LiveActivityResults `json:"activity,omitempty"`
}

// LiveSessionEndedPayload is the payload of the LiveSessionEnded webhook event.
type LiveSessionEndedPayload struct {
	SessionID string             `json:"sessionId"`
	Title     string             `json:"title"`
	Code      string             `json:"code"`
	StartedAt *time.Time         `json:"startedAt,omitempty"`
	EndedAt   *time.Time         `json:"endedAt,omitempty"`
	Results   LiveSessionResults `json:"results"`
}

// Webhook event types of Sender ID reviews.
const (
	// WebhookEventSenderApproved fires when a Sender ID request is approved (SenderReviewedPayload).
	WebhookEventSenderApproved = "SenderApproved"
	// WebhookEventSenderRejected fires when a Sender ID request is rejected (SenderReviewedPayload).
	WebhookEventSenderRejected = "SenderRejected"
)

// SenderReviewedPayload is the payload of the SenderApproved and
// SenderRejected webhook events. RejectionReason is set only on rejection;
// PartnerClientID only when the Sender ID belongs to a partner client.
type SenderReviewedPayload struct {
	ID              string     `json:"id"`
	SenderID        string     `json:"senderId"`
	Status          string     `json:"status"`
	RejectionReason *string    `json:"rejectionReason,omitempty"`
	PartnerClientID *string    `json:"partnerClientId,omitempty"`
	ReviewedAt      *time.Time `json:"reviewedAt,omitempty"`
}

// Reasons carried by PartnerClientLimitReachedPayload.Reason.
const (
	PartnerLimitReasonMonthlyLimit        = "monthly_limit"
	PartnerLimitReasonAllocationExhausted = "allocation_exhausted"
)

// PartnerClientLimitReachedPayload is the payload of the
// PartnerClientLimitReached webhook event. Used and Limit are nil when
// Reason is "allocation_exhausted". Period is "yyyy-MM".
type PartnerClientLimitReachedPayload struct {
	PartnerClientID string `json:"partnerClientId"`
	Name            string `json:"name"`
	Reason          string `json:"reason"`
	Used            *int   `json:"used,omitempty"`
	Limit           *int   `json:"limit,omitempty"`
	Period          string `json:"period"`
}

// SmsWebhookPayload is the payload of the SMS webhook events (sent, delivered,
// failed). Only the fields relevant to the event are present.
// PartnerClientID is present only when the message belongs to a partner client.
type SmsWebhookPayload struct {
	MessageID       string     `json:"messageId"`
	To              string     `json:"to"`
	SentAt          *time.Time `json:"sentAt,omitempty"`
	DeliveredAt     *time.Time `json:"deliveredAt,omitempty"`
	Error           *string    `json:"error,omitempty"`
	Status          *string    `json:"status,omitempty"`
	PartnerClientID *string    `json:"partnerClientId,omitempty"`
}

type CreateWebhookRequest struct {
	Endpoint  string `json:"endpoint"`
	EventType string `json:"eventType"`
}

type WebhookLog struct {
	ID          string    `json:"id"`
	WebhookID   string    `json:"webhookId"`
	EventType   string    `json:"eventType"`
	StatusCode  int       `json:"statusCode"`
	Attempt     int       `json:"attempt"`
	DeliveredAt time.Time `json:"deliveredAt"`
}

// ── Segments ─────────────────────────────────────────────────────────────────

type Segment struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   *string   `json:"description,omitempty"`
	RulesOperator *string   `json:"rulesOperator,omitempty"`
	ContactCount  int       `json:"contactCount"`
	CreatedAt     time.Time `json:"createdAt"`
}

type CreateSegmentRequest struct {
	Name          string  `json:"name"`
	Description   *string `json:"description,omitempty"`
	RulesOperator *string `json:"rulesOperator,omitempty"`
	Rules         *string `json:"rules,omitempty"`
}

type UpdateSegmentRequest struct {
	Name          string  `json:"name"`
	Description   *string `json:"description,omitempty"`
	RulesOperator *string `json:"rulesOperator,omitempty"`
	Rules         *string `json:"rules,omitempty"`
}

// ── Billing ──────────────────────────────────────────────────────────────────

type BillingBalance struct {
	Balance             float64    `json:"balance"`
	LowBalanceThreshold float64    `json:"lowBalanceThreshold"`
	AlertEmail          string     `json:"alertEmail"`
	LastAlertSentAt     *time.Time `json:"lastAlertSentAt,omitempty"`
}

type CreditPack struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Credits     int     `json:"credits"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	PricePerSms float64 `json:"pricePerSms"`
}

type InitiatePaymentRequest struct {
	PackageID  string `json:"packageId"`
	Provider   string `json:"provider"`
	Method     string `json:"method"`
	Currency   string `json:"currency"`
	ReturnURL  string `json:"returnUrl"`
	CancelURL  string `json:"cancelUrl"`
	SuccessURL string `json:"successUrl"`
	FailureURL string `json:"failureUrl"`
}

type InitiatePaymentResponse struct {
	PaymentURL  string `json:"paymentUrl"`
	ProviderRef string `json:"providerRef"`
	PaymentID   string `json:"paymentId"`
}

type PaymentInfo struct {
	ID             string    `json:"id"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	ProviderRef    string    `json:"providerRef"`
	CreditsGranted int       `json:"creditsGranted"`
	CreatedAt      time.Time `json:"createdAt"`
}

type CreditLedgerEntry struct {
	ID          string    `json:"id"`
	Amount      int       `json:"amount"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

type PaymentListResponse struct {
	Items      []PaymentInfo `json:"items"`
	NextCursor *string       `json:"nextCursor,omitempty"`
}

type TransactionListResponse struct {
	Items      []CreditLedgerEntry `json:"items"`
	NextCursor *string             `json:"nextCursor,omitempty"`
}
