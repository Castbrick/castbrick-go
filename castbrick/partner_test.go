package castbrick_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IldySilva/castbrick-go/castbrick"
)

// recorded captures the last request seen by the partner test server.
type recorded struct {
	Method      string
	Path        string
	Query       string
	ContentType string
	Body        string
}

// newPartnerServer starts an in-process API stub for the /partner routes.
func newPartnerServer(t *testing.T) (*castbrick.CastBrick, *recorded) {
	t.Helper()
	last := &recorded{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*last = recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Content-Type"), string(body)}
		if r.Header.Get("Authorization") != "Bearer test_api_key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/v1")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && p == "/partner/clients":
			_, _ = io.WriteString(w, `{"from":"2026-12-01T00:00:00Z","to":"2027-01-01T00:00:00Z",
				"totals":{"clients":1,"sent":10,"delivered":9,"failed":1,"cost":10,"atLimit":0},
				"items":[{"id":"c1","name":"Loja A","createdAt":"2026-11-01T00:00:00Z","monthlySmsLimit":1000,
				"usedThisMonth":10,"sent":10,"delivered":9,"failed":1,"cost":10,"keys":1,"senders":1,
				"verificationsSent":0,"usesAllocation":true,"allocationBalance":90,"resalePricePerSms":12.5}]}`)
		case r.Method == http.MethodGet && p == "/partner/clients/export":
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
			_, _ = io.WriteString(w, "XLSX")
		case r.Method == http.MethodPost && p == "/partner/clients/import":
			_, _ = io.WriteString(w, `{"created":2,"skipped":1,"errors":[{"line":4,"message":"Name taken"}]}`)
		case r.Method == http.MethodGet && p == "/partner/clients/c1":
			_, _ = io.WriteString(w, `{"id":"c1","name":"Loja A","createdAt":"2026-11-01T00:00:00Z","usedThisMonth":10,
				"keys":[{"id":"k1","name":"Loja A","key":"cb_live_...abcd","permission":"SmsOnly","isActive":true,"createdAt":"2026-11-01T00:00:00Z"}],
				"senders":[{"id":"s1","senderId":"LOJAA","status":"Approved","isDefault":false}],
				"months":[{"period":"2026-12","sent":10,"delivered":9,"failed":1,"cost":10,"verificationsSent":2}],
				"usesAllocation":true,"allocationBalance":90,"notifyContact":true,"portalToken":"tok"}`)
		case r.Method == http.MethodPost && p == "/partner/clients":
			_, _ = io.WriteString(w, `{"id":"c2"}`)
		case r.Method == http.MethodPost && p == "/partner/clients/c1/allocations":
			_, _ = io.WriteString(w, `{"balance":590}`)
		case r.Method == http.MethodPost && p == "/partner/clients/c1/keys":
			_, _ = io.WriteString(w, `{"id":"k2","name":"Integração","key":"cb_live_full_secret"}`)
		case r.Method == http.MethodPost && p == "/partner/clients/c1/portal":
			_, _ = io.WriteString(w, `{"token":"portal-token"}`)
		case r.Method == http.MethodGet && p == "/partner/clients/c1/statement":
			if r.URL.Query().Get("format") == "html" {
				w.Header().Set("Content-Type", "text/html")
				_, _ = io.WriteString(w, "<!DOCTYPE html>")
				return
			}
			_, _ = io.WriteString(w, `{"partnerName":"Parceiro","clientId":"c1","clientName":"Loja A","period":"2026-11",
				"sent":10,"delivered":9,"failed":1,"verificationsSent":2,"billable":11,"resalePricePerSms":12.5,"resaleAmountKz":137.5,
				"days":[{"date":"2026-11-02","sms":10,"verificationsSent":2}],"senders":[{"senderId":"LOJAA","sms":10}]}`)
		case r.Method == http.MethodGet && p == "/sms":
			_, _ = io.WriteString(w, `{"items":[{"id":"m1","recipientPhone":"+244923000000","message":"hi","status":"Sent","retryCount":0,"partnerClientId":"c1"}],"totalCount":1,"pageNumber":1,"totalPages":1}`)
		case r.Method == http.MethodGet && p == "/partner/clients/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"title":"PartnerClient.NotFound"}`)
		default:
			// PUT/DELETE/suspend/resume/assign routes answer 204
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)
	return castbrick.NewWithOptions("test_api_key", srv.URL+"/v1", nil), last
}

func ctx5(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestPartner_ListClients(t *testing.T) {
	cb, last := newPartnerServer(t)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	res, err := cb.Partner.ListClients(ctx5(t), castbrick.ListPartnerClientsOptions{From: &from, Search: "loja"})
	if err != nil {
		t.Fatalf("Partner.ListClients failed: %v", err)
	}
	if res.Totals.Clients != 1 || len(res.Items) != 1 {
		t.Fatalf("unexpected report: %+v", res)
	}
	c := res.Items[0]
	if c.MonthlySmsLimit == nil || *c.MonthlySmsLimit != 1000 || c.AllocationBalance == nil || *c.AllocationBalance != 90 {
		t.Errorf("unexpected client: %+v", c)
	}
	if !strings.Contains(last.Query, "search=loja") || !strings.Contains(last.Query, "from=2026-12-01T00%3A00%3A00Z") {
		t.Errorf("unexpected query: %s", last.Query)
	}
}

func TestPartner_ExportClients(t *testing.T) {
	cb, _ := newPartnerServer(t)
	b, err := cb.Partner.ExportClients(ctx5(t), castbrick.ListPartnerClientsOptions{})
	if err != nil || string(b) != "XLSX" {
		t.Fatalf("Partner.ExportClients = %q, %v", b, err)
	}
}

func TestPartner_GetClient(t *testing.T) {
	cb, last := newPartnerServer(t)
	d, err := cb.Partner.GetClient(ctx5(t), "c1", 3)
	if err != nil {
		t.Fatalf("Partner.GetClient failed: %v", err)
	}
	if last.Query != "months=3" {
		t.Errorf("unexpected query: %s", last.Query)
	}
	if len(d.Keys) != 1 || len(d.Senders) != 1 || len(d.Months) != 1 || d.PortalToken == nil || !d.NotifyContact {
		t.Errorf("unexpected detail: %+v", d)
	}
}

func TestPartner_CreateUpdateDeleteClient(t *testing.T) {
	cb, last := newPartnerServer(t)
	ctx := ctx5(t)
	limit := 1000
	uses := true
	id, err := cb.Partner.CreateClient(ctx, castbrick.SavePartnerClientRequest{Name: "Loja B", MonthlySmsLimit: &limit, UsesAllocation: &uses})
	if err != nil || id != "c2" {
		t.Fatalf("Partner.CreateClient = %q, %v", id, err)
	}
	var body map[string]any
	_ = json.Unmarshal([]byte(last.Body), &body)
	if body["name"] != "Loja B" || body["monthlySmsLimit"] != float64(1000) || body["usesAllocation"] != true {
		t.Errorf("unexpected body: %s", last.Body)
	}
	if _, ok := body["clearResalePrice"]; ok {
		t.Errorf("clearResalePrice should be omitted when false: %s", last.Body)
	}

	if err := cb.Partner.UpdateClient(ctx, "c1", castbrick.SavePartnerClientRequest{Name: "Loja A", ClearResalePrice: true}); err != nil {
		t.Fatalf("Partner.UpdateClient failed: %v", err)
	}
	if last.Method != http.MethodPut || last.Path != "/v1/partner/clients/c1" || !strings.Contains(last.Body, `"clearResalePrice":true`) {
		t.Errorf("unexpected update request: %+v", last)
	}

	if err := cb.Partner.DeleteClient(ctx, "c1"); err != nil || last.Method != http.MethodDelete {
		t.Fatalf("Partner.DeleteClient failed: %v (%+v)", err, last)
	}
}

func TestPartner_SuspendResume(t *testing.T) {
	cb, last := newPartnerServer(t)
	ctx := ctx5(t)
	if err := cb.Partner.SuspendClient(ctx, "c1", "Pagamento em atraso"); err != nil {
		t.Fatalf("Partner.SuspendClient failed: %v", err)
	}
	if last.Path != "/v1/partner/clients/c1/suspend" || !strings.Contains(last.Body, "Pagamento em atraso") {
		t.Errorf("unexpected suspend request: %+v", last)
	}
	if err := cb.Partner.ResumeClient(ctx, "c1"); err != nil || last.Path != "/v1/partner/clients/c1/resume" {
		t.Fatalf("Partner.ResumeClient failed: %v (%+v)", err, last)
	}
}

func TestPartner_Allocate(t *testing.T) {
	cb, last := newPartnerServer(t)
	bal, err := cb.Partner.Allocate(ctx5(t), "c1", 500, "Pack dezembro")
	if err != nil || bal != 590 {
		t.Fatalf("Partner.Allocate = %d, %v", bal, err)
	}
	if !strings.Contains(last.Body, `"amount":500`) || !strings.Contains(last.Body, `"note":"Pack dezembro"`) {
		t.Errorf("unexpected body: %s", last.Body)
	}
}

func TestPartner_Keys(t *testing.T) {
	cb, last := newPartnerServer(t)
	ctx := ctx5(t)
	k, err := cb.Partner.CreateClientKey(ctx, "c1", "Integração")
	if err != nil || k.Key != "cb_live_full_secret" {
		t.Fatalf("Partner.CreateClientKey = %+v, %v", k, err)
	}
	if err := cb.Partner.RevokeClientKey(ctx, "c1", "k2"); err != nil || last.Path != "/v1/partner/clients/c1/keys/k2" || last.Method != http.MethodDelete {
		t.Fatalf("Partner.RevokeClientKey failed: %v (%+v)", err, last)
	}
}

func TestPartner_Portal(t *testing.T) {
	cb, last := newPartnerServer(t)
	ctx := ctx5(t)
	tok, err := cb.Partner.EnablePortal(ctx, "c1")
	if err != nil || tok != "portal-token" {
		t.Fatalf("Partner.EnablePortal = %q, %v", tok, err)
	}
	if err := cb.Partner.DisablePortal(ctx, "c1"); err != nil || last.Method != http.MethodDelete || last.Path != "/v1/partner/clients/c1/portal" {
		t.Fatalf("Partner.DisablePortal failed: %v (%+v)", err, last)
	}
}

func TestPartner_Statement(t *testing.T) {
	cb, last := newPartnerServer(t)
	ctx := ctx5(t)
	s, err := cb.Partner.GetStatement(ctx, "c1", "2026-11")
	if err != nil {
		t.Fatalf("Partner.GetStatement failed: %v", err)
	}
	if last.Query != "period=2026-11" || s.Billable != 11 || s.ResaleAmountKz == nil || *s.ResaleAmountKz != 137.5 || len(s.Days) != 1 {
		t.Errorf("unexpected statement: %+v (query %s)", s, last.Query)
	}
	html, err := cb.Partner.GetStatementFile(ctx, "c1", "2026-11", "html")
	if err != nil || string(html) != "<!DOCTYPE html>" {
		t.Fatalf("Partner.GetStatementFile = %q, %v", html, err)
	}
	if _, err := cb.Partner.GetStatementFile(ctx, "c1", "", "pdf"); err == nil {
		t.Error("expected error for unsupported format")
	}
}

func TestPartner_ImportClients(t *testing.T) {
	cb, last := newPartnerServer(t)
	csv := "name;email;limit\nLoja C;c@x.ao;500\n"
	res, err := cb.Partner.ImportClients(ctx5(t), "clientes.csv", strings.NewReader(csv))
	if err != nil {
		t.Fatalf("Partner.ImportClients failed: %v", err)
	}
	if res.Created != 2 || res.Skipped != 1 || len(res.Errors) != 1 || res.Errors[0].Line != 4 {
		t.Errorf("unexpected result: %+v", res)
	}
	if !strings.HasPrefix(last.ContentType, "multipart/form-data") || !strings.Contains(last.Body, `name="file"; filename="clientes.csv"`) || !strings.Contains(last.Body, "Loja C;c@x.ao;500") {
		t.Errorf("unexpected multipart request: %+v", last)
	}
}

func TestPartner_Assign(t *testing.T) {
	cb, last := newPartnerServer(t)
	ctx := ctx5(t)
	if err := cb.Partner.AssignKey(ctx, "k1", "c1"); err != nil || last.Path != "/v1/partner/keys/k1/client" || last.Body != `{"clientId":"c1"}` {
		t.Fatalf("Partner.AssignKey failed: %v (%+v)", err, last)
	}
	if err := cb.Partner.AssignSender(ctx, "s1", ""); err != nil || last.Path != "/v1/partner/senders/s1/client" || last.Body != `{"clientId":null}` {
		t.Fatalf("Partner.AssignSender failed: %v (%+v)", err, last)
	}
}

func TestPartner_NotFound(t *testing.T) {
	cb, _ := newPartnerServer(t)
	_, err := cb.Partner.GetClient(ctx5(t), "missing", 0)
	apiErr, ok := err.(*castbrick.APIError)
	if !ok || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 *APIError, got %T: %v", err, err)
	}
}

func TestSMS_ListByPartnerClient(t *testing.T) {
	cb, last := newPartnerServer(t)
	res, err := cb.SMS.List(ctx5(t), castbrick.ListSmsOptions{Page: 1, PageSize: 10, PartnerClientID: "c1"})
	if err != nil {
		t.Fatalf("SMS.List failed: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].PartnerClientID == nil || *res.Items[0].PartnerClientID != "c1" {
		t.Errorf("expected partnerClientId on SmsMessage: %+v", res.Items)
	}
	if !strings.Contains(last.Query, "partnerClientId=c1") {
		t.Errorf("expected partnerClientId filter, got %s", last.Query)
	}
}

func TestWebhook_PartnerPayloads(t *testing.T) {
	raw := `{"event":"PartnerClientLimitReached","timestamp":"2026-12-07T10:00:00Z",
		"data":{"partnerClientId":"c1","name":"Loja A","reason":"allocation_exhausted","used":null,"limit":null,"period":"2026-12"}}`
	var env castbrick.WebhookEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatal(err)
	}
	if env.Event != castbrick.WebhookEventPartnerClientLimitReached {
		t.Fatalf("unexpected event %q", env.Event)
	}
	var p castbrick.PartnerClientLimitReachedPayload
	if err := json.Unmarshal(env.Data, &p); err != nil {
		t.Fatal(err)
	}
	if p.Reason != castbrick.PartnerLimitReasonAllocationExhausted || p.Used != nil || p.Limit != nil || p.Period != "2026-12" {
		t.Errorf("unexpected payload: %+v", p)
	}

	var sms castbrick.SmsWebhookPayload
	_ = json.Unmarshal([]byte(`{"messageId":"m1","to":"+244923000000","partnerClientId":"c1"}`), &sms)
	if sms.PartnerClientID == nil || *sms.PartnerClientID != "c1" {
		t.Errorf("expected partnerClientId on SMS payload: %+v", sms)
	}
	sms = castbrick.SmsWebhookPayload{}
	_ = json.Unmarshal([]byte(`{"messageId":"m1","to":"+244923000000"}`), &sms)
	if sms.PartnerClientID != nil {
		t.Errorf("expected nil partnerClientId for non-partner payload")
	}
}

func TestPartner_RejectsUnsafeIDs(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer srv.Close()
	cb := castbrick.NewWithOptions("test_api_key", srv.URL+"/v1", nil)
	ctx := context.Background()

	for _, id := range []string{"", "../webhooks/abc", "abc?status=all", "a/b"} {
		if _, err := cb.Partner.GetClient(ctx, id, 0); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("GetClient(%q): want ErrInvalidID, got %v", id, err)
		}
		if err := cb.Partner.SuspendClient(ctx, id, ""); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("SuspendClient(%q): want ErrInvalidID, got %v", id, err)
		}
		if _, err := cb.Partner.GetStatementFile(ctx, id, "", "xlsx"); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("GetStatementFile(%q): want ErrInvalidID, got %v", id, err)
		}
		if err := cb.Partner.RevokeClientKey(ctx, "c1", id); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("RevokeClientKey(%q): want ErrInvalidID, got %v", id, err)
		}
	}
	if called {
		t.Fatal("no request should reach the server for an invalid ID")
	}
}
