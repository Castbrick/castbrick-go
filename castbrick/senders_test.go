package castbrick_test

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/IldySilva/castbrick-go/castbrick"
)

// uploadedPart captures the file part of the last multipart upload.
type uploadedPart struct {
	Field       string
	FileName    string
	ContentType string
	Body        string
}

type senderStub struct {
	mu   sync.Mutex
	last recorded
	part uploadedPart
}

func (s *senderStub) snapshot() (recorded, uploadedPart) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last, s.part
}

const senderJSON = `{"id":"11111111-1111-1111-1111-111111111111","senderId":"LOJAA","description":"Loja A",
	"status":"Rejected","isDefault":false,"createdAt":"2026-12-01T10:00:00Z",
	"partnerClientId":"c1","partnerClientName":"Loja A","rejectionReason":"Marca de terceiros",
	"reviewedAt":"2026-12-02T09:00:00Z"}`

const senderDocJSON = `{"id":"d1","fileName":"alvara.pdf","contentType":"application/pdf","size":3,"uploadedAt":"2026-12-01T10:00:00Z"}`

// newSendersServer starts an in-process API stub for the /sms/senders routes.
func newSendersServer(t *testing.T) (*castbrick.CastBrick, *senderStub) {
	t.Helper()
	stub := &senderStub{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var part uploadedPart
		var body []byte
		if mt, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt == "multipart/form-data" {
			mr := multipart.NewReader(r.Body, params["boundary"])
			if p, err := mr.NextPart(); err == nil {
				b, _ := io.ReadAll(p)
				part = uploadedPart{p.FormName(), p.FileName(), p.Header.Get("Content-Type"), string(b)}
			}
		} else {
			body, _ = io.ReadAll(r.Body)
		}
		stub.mu.Lock()
		stub.last = recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Content-Type"), string(body)}
		stub.part = part
		stub.mu.Unlock()

		if r.Header.Get("Authorization") != "Bearer test_api_key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/v1")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && p == "/sms/senders":
			_, _ = io.WriteString(w, "["+senderJSON+"]")
		case r.Method == http.MethodGet && p == "/sms/senders/11111111-1111-1111-1111-111111111111":
			_, _ = io.WriteString(w, senderJSON)
		case r.Method == http.MethodGet && p == "/sms/senders/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"title":"Sender.NotFound"}`)
		case r.Method == http.MethodPost && p == "/sms/senders":
			if strings.Contains(string(body), `"TAKEN"`) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"title":"SenderIdAlreadyExists"}`)
				return
			}
			_, _ = io.WriteString(w, `"22222222-2222-2222-2222-222222222222"`)
		case r.Method == http.MethodPut && strings.HasPrefix(p, "/sms/senders/"):
			_, _ = io.WriteString(w, `true`)
		case r.Method == http.MethodPost && p == "/sms/senders/s1/documents":
			_, _ = io.WriteString(w, senderDocJSON)
		case r.Method == http.MethodGet && p == "/sms/senders/s1/documents":
			_, _ = io.WriteString(w, "["+senderDocJSON+"]")
		case r.Method == http.MethodGet && p == "/sms/senders/documents/d1":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = io.WriteString(w, "%PDF")
		case r.Method == http.MethodDelete && p == "/sms/senders/s1":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)
	return castbrick.NewWithOptions("test_api_key", srv.URL+"/v1", nil), stub
}

func TestSenders_ListAndGet(t *testing.T) {
	cb, _ := newSendersServer(t)
	ctx := ctx5(t)

	list, err := cb.Senders.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("Senders.List = %+v, %v", list, err)
	}
	s, err := cb.Senders.Get(ctx, "11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("Senders.Get failed: %v", err)
	}
	if s.SenderID != "LOJAA" || s.Status != castbrick.SenderStatusRejected || s.IsDefault ||
		s.RejectionReason == nil || *s.RejectionReason != "Marca de terceiros" ||
		s.PartnerClientID == nil || *s.PartnerClientID != "c1" ||
		s.PartnerClientName == nil || s.Description == nil || s.ReviewedAt == nil || s.CreatedAt.IsZero() {
		t.Errorf("unexpected sender: %+v", s)
	}
}

func TestSenders_GetNotFound(t *testing.T) {
	cb, _ := newSendersServer(t)
	s, err := cb.Senders.Get(ctx5(t), "missing")
	var apiErr *castbrick.APIError
	if s != nil || !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.Message != "Sender.NotFound" {
		t.Fatalf("Senders.Get(missing) = %+v, %v", s, err)
	}
}

func TestSenders_Create(t *testing.T) {
	cb, stub := newSendersServer(t)
	ctx := ctx5(t)
	desc, client := "Loja A", "c1"
	id, err := cb.Senders.Create(ctx, castbrick.CreateSenderParams{SenderID: "LOJAA", Description: &desc, PartnerClientID: &client})
	if err != nil || id != "22222222-2222-2222-2222-222222222222" {
		t.Fatalf("Senders.Create = %q, %v", id, err)
	}
	last, _ := stub.snapshot()
	var body map[string]any
	if err := json.Unmarshal([]byte(last.Body), &body); err != nil {
		t.Fatalf("bad body %q: %v", last.Body, err)
	}
	if body["senderId"] != "LOJAA" || body["description"] != "Loja A" || body["partnerClientId"] != "c1" {
		t.Errorf("unexpected body: %s", last.Body)
	}

	// Optional fields are omitted when nil.
	if _, err := cb.Senders.Create(ctx, castbrick.CreateSenderParams{SenderID: "LOJAB"}); err != nil {
		t.Fatalf("Senders.Create(minimal) failed: %v", err)
	}
	last, _ = stub.snapshot()
	if last.Body != `{"senderId":"LOJAB"}` {
		t.Errorf("unexpected minimal body: %s", last.Body)
	}

	id, err = cb.Senders.Create(ctx, castbrick.CreateSenderParams{SenderID: "TAKEN"})
	var apiErr *castbrick.APIError
	if id != "" || !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || apiErr.Message != "SenderIdAlreadyExists" {
		t.Fatalf("Senders.Create(TAKEN) = %q, %v", id, err)
	}
}

func TestSenders_UpdateDelete(t *testing.T) {
	cb, stub := newSendersServer(t)
	ctx := ctx5(t)
	if err := cb.Senders.Update(ctx, "s1", castbrick.UpdateSenderParams{SenderID: "LOJAA", IsDefault: true}); err != nil {
		t.Fatalf("Senders.Update failed: %v", err)
	}
	last, _ := stub.snapshot()
	if last.Method != http.MethodPut || last.Path != "/v1/sms/senders/s1" || last.Body != `{"senderId":"LOJAA","isDefault":true}` {
		t.Errorf("unexpected update request: %+v", last)
	}
	if err := cb.Senders.Delete(ctx, "s1"); err != nil {
		t.Fatalf("Senders.Delete failed: %v", err)
	}
	last, _ = stub.snapshot()
	if last.Method != http.MethodDelete || last.Path != "/v1/sms/senders/s1" {
		t.Errorf("unexpected delete request: %+v", last)
	}
}

func TestSenders_Documents(t *testing.T) {
	cb, stub := newSendersServer(t)
	ctx := ctx5(t)

	doc, err := cb.Senders.UploadDocument(ctx, "s1", "alvara.pdf", "application/pdf", strings.NewReader("PDF"))
	if err != nil || doc.ID != "d1" || doc.Size != 3 || doc.ContentType != "application/pdf" {
		t.Fatalf("Senders.UploadDocument = %+v, %v", doc, err)
	}
	_, part := stub.snapshot()
	if part.Field != "file" || part.FileName != "alvara.pdf" || part.ContentType != "application/pdf" || part.Body != "PDF" {
		t.Errorf("unexpected part: %+v", part)
	}

	// Content type inferred from the extension.
	if _, err := cb.Senders.UploadDocument(ctx, "s1", "nif.JPG", "", strings.NewReader("JPG")); err != nil {
		t.Fatalf("Senders.UploadDocument(inferred) failed: %v", err)
	}
	if _, part = stub.snapshot(); part.ContentType != "image/jpeg" {
		t.Errorf("inferred content type = %q", part.ContentType)
	}

	// Control characters cannot inject part headers.
	if _, err := cb.Senders.UploadDocument(ctx, "s1", "a.pdf", "application/pdf\r\nX-Evil: 1", strings.NewReader("x")); err == nil {
		t.Error("expected error for content type with CRLF")
	}
	if _, err := cb.Senders.UploadDocument(ctx, "s1", "a\r\nX-Evil: 1.pdf", "", strings.NewReader("x")); err != nil {
		t.Fatalf("UploadDocument with CRLF in name failed: %v", err)
	}
	if _, part = stub.snapshot(); strings.ContainsAny(part.FileName, "\r\n") || part.ContentType != "application/pdf" {
		t.Errorf("unexpected sanitized part: %+v", part)
	}

	docs, err := cb.Senders.ListDocuments(ctx, "s1")
	if err != nil || len(docs) != 1 || docs[0].FileName != "alvara.pdf" {
		t.Fatalf("Senders.ListDocuments = %+v, %v", docs, err)
	}
	b, err := cb.Senders.DownloadDocument(ctx, "d1")
	if err != nil || string(b) != "%PDF" {
		t.Fatalf("Senders.DownloadDocument = %q, %v", b, err)
	}
	if err := cb.Senders.DeleteDocument(ctx, "d1"); err != nil {
		t.Fatalf("Senders.DeleteDocument failed: %v", err)
	}
	last, _ := stub.snapshot()
	if last.Method != http.MethodDelete || last.Path != "/v1/sms/senders/documents/d1" {
		t.Errorf("unexpected delete document request: %+v", last)
	}
}

func TestSenders_RejectsUnsafeIDs(t *testing.T) {
	cb, _ := newSendersServer(t)
	ctx := ctx5(t)
	for _, id := range []string{"", "..", "../webhooks", "a?b", "a#b", "a/b"} {
		if _, err := cb.Senders.Get(ctx, id); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Errorf("Get(%q) err = %v", id, err)
		}
		if err := cb.Senders.DeleteDocument(ctx, id); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Errorf("DeleteDocument(%q) err = %v", id, err)
		}
		if _, err := cb.Senders.UploadDocument(ctx, id, "a.pdf", "", strings.NewReader("x")); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Errorf("UploadDocument(%q) err = %v", id, err)
		}
	}
}

func TestSenderReviewedWebhookPayload(t *testing.T) {
	raw := `{"event":"SenderRejected","timestamp":"2026-12-02T09:00:00Z","data":{"id":"s1","senderId":"LOJAA",
		"status":"Rejected","rejectionReason":"Marca de terceiros","partnerClientId":null,"reviewedAt":"2026-12-02T09:00:00Z"}}`
	var env castbrick.WebhookEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatal(err)
	}
	if env.Event != castbrick.WebhookEventSenderRejected {
		t.Fatalf("event = %q", env.Event)
	}
	var p castbrick.SenderReviewedPayload
	if err := json.Unmarshal(env.Data, &p); err != nil {
		t.Fatal(err)
	}
	if p.ID != "s1" || p.Status != castbrick.SenderStatusRejected || p.RejectionReason == nil ||
		p.PartnerClientID != nil || p.ReviewedAt == nil {
		t.Errorf("unexpected payload: %+v", p)
	}
	if castbrick.WebhookEventSenderApproved != "SenderApproved" {
		t.Error("WebhookEventSenderApproved mismatch")
	}
}
