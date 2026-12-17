package castbrick

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"
)

// SendersResource manages the SMS Sender IDs of the account: request a new
// Sender ID, follow its review status, attach supporting documents and pick
// the default one.
//
// A new or renamed Sender ID starts as SenderStatusPending and can only be
// used to send once CastBrick approves it. Subscribe to the SenderApproved and
// SenderRejected webhook events to be notified of the review.
type SendersResource struct{ c *Client }

// Sender ID review statuses (Sender.Status).
const (
	SenderStatusPending  = "Pending"
	SenderStatusApproved = "Approved"
	SenderStatusRejected = "Rejected"
)

// Sender is an SMS Sender ID of the account.
type Sender struct {
	ID       string `json:"id"`
	SenderID string `json:"senderId"`
	// Description is the reason/use given when the Sender ID was requested.
	Description *string `json:"description,omitempty"`
	// Status is SenderStatusPending, SenderStatusApproved or SenderStatusRejected.
	Status    string    `json:"status"`
	IsDefault bool      `json:"isDefault"`
	CreatedAt time.Time `json:"createdAt"`
	// PartnerClientID and PartnerClientName are set when the Sender ID belongs
	// to a client of a partner (reseller) account.
	PartnerClientID   *string `json:"partnerClientId,omitempty"`
	PartnerClientName *string `json:"partnerClientName,omitempty"`
	// RejectionReason is set when Status is SenderStatusRejected.
	RejectionReason *string    `json:"rejectionReason,omitempty"`
	ReviewedAt      *time.Time `json:"reviewedAt,omitempty"`
}

// CreateSenderParams is the body of Senders.Create.
type CreateSenderParams struct {
	// SenderID is the requested name shown to recipients.
	SenderID string `json:"senderId"`
	// Description explains who uses the name and why (helps the review).
	Description *string `json:"description,omitempty"`
	// PartnerClientID links the request to a client of a partner account.
	PartnerClientID *string `json:"partnerClientId,omitempty"`
}

// UpdateSenderParams is the body of Senders.Update. Changing SenderID sends
// the Sender ID back to review (SenderStatusPending).
type UpdateSenderParams struct {
	SenderID    string  `json:"senderId"`
	Description *string `json:"description,omitempty"`
	IsDefault   bool    `json:"isDefault"`
}

// SenderDocument is a supporting document attached to a Sender ID request.
type SenderDocument struct {
	ID          string    `json:"id"`
	FileName    string    `json:"fileName"`
	ContentType string    `json:"contentType"`
	Size        int64     `json:"size"`
	UploadedAt  time.Time `json:"uploadedAt"`
}

// List returns every Sender ID of the account.
func (r *SendersResource) List(ctx context.Context) ([]Sender, error) {
	var out []Sender
	if err := r.c.get(ctx, "/sms/senders", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get returns one Sender ID, e.g. to follow the status of a request.
// An unknown ID returns a 404 *APIError (Sender.NotFound).
func (r *SendersResource) Get(ctx context.Context, id string) (*Sender, error) {
	p, err := pathf("/sms/senders/%s", id)
	if err != nil {
		return nil, err
	}
	var out Sender
	if err := r.c.get(ctx, p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create requests a new Sender ID and returns its ID. It starts as
// SenderStatusPending. Validation errors (Sender.Required,
// Sender.InvalidFormat, SenderIdAlreadyExists, partner client errors) are
// returned as a 400 *APIError.
func (r *SendersResource) Create(ctx context.Context, params CreateSenderParams) (string, error) {
	var id string
	if err := r.c.post(ctx, "/sms/senders", params, &id); err != nil {
		return "", err
	}
	return id, nil
}

// Update changes a Sender ID. Renaming it sends it back to review.
func (r *SendersResource) Update(ctx context.Context, id string, params UpdateSenderParams) error {
	p, err := pathf("/sms/senders/%s", id)
	if err != nil {
		return err
	}
	return r.c.put(ctx, p, params, nil)
}

// Delete removes a Sender ID.
func (r *SendersResource) Delete(ctx context.Context, id string) error {
	p, err := pathf("/sms/senders/%s", id)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, p)
}

// UploadDocument attaches a supporting document to a Sender ID request.
// Accepted types are application/pdf, image/png and image/jpeg, up to 5 MB,
// at most 5 documents per Sender ID. An empty contentType is inferred from the
// file name extension (.pdf, .png, .jpg, .jpeg).
func (r *SendersResource) UploadDocument(ctx context.Context, id, fileName, contentType string, file io.Reader) (*SenderDocument, error) {
	p, err := pathf("/sms/senders/%s/documents", id)
	if err != nil {
		return nil, err
	}
	if file == nil {
		return nil, fmt.Errorf("castbrick: UploadDocument: file is nil")
	}
	if fileName == "" {
		fileName = "document"
	}
	if contentType == "" {
		contentType = documentContentType(fileName)
	}
	var out SenderDocument
	if err := r.c.postMultipartFileTyped(ctx, p, "file", fileName, contentType, file, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDocuments returns the documents attached to a Sender ID.
func (r *SendersResource) ListDocuments(ctx context.Context, id string) ([]SenderDocument, error) {
	p, err := pathf("/sms/senders/%s/documents", id)
	if err != nil {
		return nil, err
	}
	var out []SenderDocument
	if err := r.c.get(ctx, p, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// DownloadDocument returns the bytes of an attached document.
func (r *SendersResource) DownloadDocument(ctx context.Context, docID string) ([]byte, error) {
	p, err := pathf("/sms/senders/documents/%s", docID)
	if err != nil {
		return nil, err
	}
	req, err := r.c.newRequest(ctx, http.MethodGet, p, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	return r.c.doRaw(req)
}

// DeleteDocument removes an attached document.
func (r *SendersResource) DeleteDocument(ctx context.Context, docID string) error {
	p, err := pathf("/sms/senders/documents/%s", docID)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, p)
}

func documentContentType(fileName string) string {
	switch strings.ToLower(path.Ext(fileName)) {
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}
