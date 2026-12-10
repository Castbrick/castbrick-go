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

	"github.com/IldySilva/castbrick-go/castbrick"
)

const (
	liveSessionID  = "a1111111-1111-1111-1111-111111111111"
	liveActivityID = "a2222222-2222-2222-2222-222222222222"
	liveResponseID = "a3333333-3333-3333-3333-333333333333"
)

// newLiveServer starts an in-process API stub for the /live routes.
func newLiveServer(t *testing.T) (*castbrick.CastBrick, *recorded) {
	t.Helper()
	last := &recorded{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*last = recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Content-Type"), string(body)}
		if r.Header.Get("Authorization") == "Bearer sms_only_key" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/v1")
		s, a := "/live/sessions/"+liveSessionID, "/live/activities/"+liveActivityID
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && p == "/live/sessions":
			_, _ = io.WriteString(w, `{"items":[{"id":"`+liveSessionID+`","title":"Town hall","keyword":null,"code":"K7M2QX",
				"status":"Draft","channels":["Web"],"activities":2,"participants":0,"createdAt":"2026-12-01T10:00:00Z"}],
				"totalCount":1,"pageNumber":1,"totalPages":1,"hasNextPage":false,"hasPreviousPage":false}`)
		case r.Method == http.MethodPost && p == "/live/sessions":
			_, _ = io.WriteString(w, `{"id":"`+liveSessionID+`"}`)
		case r.Method == http.MethodGet && p == s:
			_, _ = io.WriteString(w, `{"id":"`+liveSessionID+`","title":"Town hall","shortCode":"484","code":"K7M2QX",
				"presenterToken":"a1b2c3","status":"Live","channels":["Web"],"currentActivityId":"`+liveActivityID+`",
				"showResultsToAudience":true,"createdAt":"2026-12-01T10:00:00Z","participants":42,"responses":80,
				"activities":[{"id":"`+liveActivityID+`","type":"Quiz","title":"Capital?","order":0,"status":"Open",
				"allowMultiple":false,"maxChoices":1,"allowChange":false,"channels":[],
				"options":[{"id":"o1","key":"A","label":"Luanda","order":0,"isCorrect":true}]}]}`)
		case r.Method == http.MethodGet && p == s+"/results":
			_, _ = io.WriteString(w, `{"sessionId":"`+liveSessionID+`","status":"Live","participants":42,"activities":[
				{"id":"`+liveActivityID+`","type":"Quiz","title":"Capital?","status":"Closed","participants":40,"responses":40,
				 "options":[{"id":"o1","key":"A","label":"Luanda","count":30,"percent":75.0,"isCorrect":true}],"words":[],"texts":[]},
				{"id":"w1","type":"WordCloud","title":"One word","status":"Open","participants":3,"responses":3,"options":[],
				 "words":[{"text":"Inovação","count":2}],
				 "texts":[{"id":"`+liveResponseID+`","text":"Inovação","status":"Accepted","channel":"Web","createdAt":"2026-12-01T10:07:00Z"}]}],
				"leaderboard":[{"rank":1,"name":"Ana","correct":1,"answered":1}]}`)
		case r.Method == http.MethodPost && p == s+"/activities":
			_, _ = io.WriteString(w, `{"id":"`+liveActivityID+`"}`)
		case r.Method == http.MethodPut && p == s+"/activities/"+liveActivityID:
			_, _ = io.WriteString(w, `{"id":"`+liveActivityID+`"}`)
		case r.Method == http.MethodPost && p == a+"/words":
			_, _ = io.WriteString(w, `{"updated":3}`)
		case (r.Method == http.MethodPut || r.Method == http.MethodDelete) && p == s,
			r.Method == http.MethodPost && (p == s+"/start" || p == s+"/end" || p == a+"/open" || p == a+"/close"),
			r.Method == http.MethodDelete && p == a,
			r.Method == http.MethodPost && (p == "/live/responses/"+liveResponseID+"/approve" || p == "/live/responses/"+liveResponseID+"/reject"):
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return castbrick.NewWithOptions("test_api_key", srv.URL+"/v1", nil), last
}

func TestLive_ListSessions(t *testing.T) {
	cb, last := newLiveServer(t)
	page, err := cb.Live.ListSessions(context.Background(), castbrick.ListLiveSessionsOptions{Page: 2, PageSize: 10, Search: "town hall"})
	if err != nil {
		t.Fatal(err)
	}
	if page.Items[0].Code != "K7M2QX" || page.TotalCount != 1 {
		t.Errorf("unexpected page: %+v", page)
	}
	if last.Query != "page=2&pageSize=10&search=town+hall" {
		t.Errorf("unexpected query %q", last.Query)
	}
}

func TestLive_SessionLifecycle(t *testing.T) {
	cb, last := newLiveServer(t)
	ctx := context.Background()
	show := false
	id, err := cb.Live.CreateSession(ctx, castbrick.SaveLiveSessionRequest{Title: "Town hall", ShowResultsToAudience: &show})
	if err != nil || id != liveSessionID {
		t.Fatalf("CreateSession: %q %v", id, err)
	}
	if last.Body != `{"title":"Town hall","showResultsToAudience":false}` {
		t.Errorf("unexpected body %s", last.Body)
	}

	s, err := cb.Live.GetSession(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if s.PresenterToken != "a1b2c3" || s.CurrentActivityID == nil || *s.CurrentActivityID != liveActivityID ||
		s.Activities[0].Type != castbrick.LiveActivityQuiz || !s.Activities[0].Options[0].IsCorrect {
		t.Errorf("unexpected session: %+v", s)
	}

	if err := cb.Live.UpdateSession(ctx, id, castbrick.SaveLiveSessionRequest{Title: "Town hall 2"}); err != nil || last.Method != http.MethodPut {
		t.Fatalf("UpdateSession: %v %s", err, last.Method)
	}
	if err := cb.Live.StartSession(ctx, id); err != nil || !strings.HasSuffix(last.Path, "/start") {
		t.Fatalf("StartSession: %v %s", err, last.Path)
	}
	if err := cb.Live.EndSession(ctx, id); err != nil || !strings.HasSuffix(last.Path, "/end") {
		t.Fatalf("EndSession: %v %s", err, last.Path)
	}
	if err := cb.Live.DeleteSession(ctx, id); err != nil || last.Method != http.MethodDelete {
		t.Fatalf("DeleteSession: %v %s", err, last.Method)
	}
}

func TestLive_Activities(t *testing.T) {
	cb, last := newLiveServer(t)
	ctx := context.Background()
	id, err := cb.Live.CreateActivity(ctx, liveSessionID, castbrick.SaveLiveActivityRequest{
		Type:    castbrick.LiveActivityQuiz,
		Title:   "Capital of Angola?",
		Options: []castbrick.LiveOptionInput{{Label: "Luanda", IsCorrect: true}, {Label: "Benguela"}},
	})
	if err != nil || id != liveActivityID {
		t.Fatalf("CreateActivity: %q %v", id, err)
	}
	if last.Body != `{"type":"Quiz","title":"Capital of Angola?","options":[{"label":"Luanda","isCorrect":true},{"label":"Benguela"}]}` {
		t.Errorf("unexpected body %s", last.Body)
	}

	id, err = cb.Live.UpdateActivity(ctx, liveSessionID, liveActivityID, castbrick.SaveLiveActivityRequest{Type: castbrick.LiveActivityWordCloud, Title: "One word"})
	if err != nil || id != liveActivityID || last.Method != http.MethodPut {
		t.Fatalf("UpdateActivity: %q %v %s", id, err, last.Method)
	}
	if err := cb.Live.OpenActivity(ctx, liveActivityID); err != nil || !strings.HasSuffix(last.Path, "/open") {
		t.Fatalf("OpenActivity: %v %s", err, last.Path)
	}
	if err := cb.Live.CloseActivity(ctx, liveActivityID); err != nil || !strings.HasSuffix(last.Path, "/close") {
		t.Fatalf("CloseActivity: %v %s", err, last.Path)
	}
	if err := cb.Live.DeleteActivity(ctx, liveActivityID); err != nil || last.Path != "/v1/live/activities/"+liveActivityID {
		t.Fatalf("DeleteActivity: %v %s", err, last.Path)
	}
}

func TestLive_Results(t *testing.T) {
	cb, _ := newLiveServer(t)
	r, err := cb.Live.GetResults(context.Background(), liveSessionID)
	if err != nil {
		t.Fatal(err)
	}
	if r.Activities[0].Options[0].Percent != 75.0 || r.Activities[1].Words[0].Text != "Inovação" ||
		r.Activities[1].Texts[0].ID != liveResponseID || len(r.Leaderboard) != 1 || r.Leaderboard[0].Name != "Ana" {
		t.Errorf("unexpected results: %+v", r)
	}
}

func TestLive_Moderation(t *testing.T) {
	cb, last := newLiveServer(t)
	ctx := context.Background()
	if err := cb.Live.ApproveResponse(ctx, liveResponseID); err != nil || !strings.HasSuffix(last.Path, "/approve") {
		t.Fatalf("ApproveResponse: %v %s", err, last.Path)
	}
	if err := cb.Live.RejectResponse(ctx, liveResponseID); err != nil || !strings.HasSuffix(last.Path, "/reject") {
		t.Fatalf("RejectResponse: %v %s", err, last.Path)
	}
	n, err := cb.Live.SetWordHidden(ctx, liveActivityID, "spam", true)
	if err != nil || n != 3 || last.Body != `{"hide":true,"text":"spam"}` {
		t.Fatalf("SetWordHidden: %d %v %s", n, err, last.Body)
	}
	if _, err := cb.Live.SetWordHidden(ctx, liveActivityID, "spam", false); err != nil || last.Body != `{"hide":false,"text":"spam"}` {
		t.Fatalf("SetWordHidden(false): %v %s", err, last.Body)
	}
}

func TestLive_SmsOnlyKeyForbidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer srv.Close()
	cb := castbrick.NewWithOptions("sms_only_key", srv.URL+"/v1", nil)
	_, err := cb.Live.ListSessions(context.Background(), castbrick.ListLiveSessionsOptions{})
	var apiErr *castbrick.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("want 403 APIError, got %v", err)
	}
}

func TestLive_RejectsUnsafeIDs(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
	defer srv.Close()
	cb := castbrick.NewWithOptions("test_api_key", srv.URL+"/v1", nil)
	ctx := context.Background()

	for _, id := range []string{"", "../webhooks/abc", "abc?status=all", "a/b"} {
		if _, err := cb.Live.GetSession(ctx, id); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("GetSession(%q): want ErrInvalidID, got %v", id, err)
		}
		if err := cb.Live.StartSession(ctx, id); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("StartSession(%q): want ErrInvalidID, got %v", id, err)
		}
		if _, err := cb.Live.UpdateActivity(ctx, liveSessionID, id, castbrick.SaveLiveActivityRequest{}); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("UpdateActivity(%q): want ErrInvalidID, got %v", id, err)
		}
		if _, err := cb.Live.SetWordHidden(ctx, id, "x", true); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("SetWordHidden(%q): want ErrInvalidID, got %v", id, err)
		}
		if err := cb.Live.ApproveResponse(ctx, id); !errors.Is(err, castbrick.ErrInvalidID) {
			t.Fatalf("ApproveResponse(%q): want ErrInvalidID, got %v", id, err)
		}
	}
	if called {
		t.Fatal("no request should reach the server for an invalid ID")
	}
}

func TestWebhook_LivePayloads(t *testing.T) {
	raw := `{"event":"LiveSessionEnded","timestamp":"2026-12-10T11:00:00Z","data":{"sessionId":"` + liveSessionID + `",
		"title":"Town hall","code":"K7M2QX","startedAt":"2026-12-10T10:00:00Z","endedAt":"2026-12-10T11:00:00Z",
		"results":{"sessionId":"` + liveSessionID + `","status":"Ended","participants":2,"activities":[],"leaderboard":null}}}`
	var env castbrick.WebhookEnvelope
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		t.Fatal(err)
	}
	if env.Event != castbrick.WebhookEventLiveSessionEnded {
		t.Fatalf("unexpected event %q", env.Event)
	}
	var ended castbrick.LiveSessionEndedPayload
	if err := json.Unmarshal(env.Data, &ended); err != nil {
		t.Fatal(err)
	}
	if ended.Code != "K7M2QX" || ended.Results.Status != "Ended" || ended.Results.Leaderboard != nil || ended.EndedAt == nil {
		t.Errorf("unexpected payload: %+v", ended)
	}

	var closed castbrick.LiveActivityClosedPayload
	_ = json.Unmarshal([]byte(`{"sessionId":"s","title":"T","code":"K7M2QX","activity":{"id":"a","type":"Poll","title":"Q","status":"Closed","participants":1,"responses":1,"options":[],"words":[],"texts":[]}}`), &closed)
	if closed.Activity == nil || closed.Activity.Status != "Closed" {
		t.Errorf("unexpected closed payload: %+v", closed)
	}

	var started castbrick.LiveSessionStartedPayload
	_ = json.Unmarshal([]byte(`{"sessionId":"s","title":"T","code":"K7M2QX","startedAt":"2026-12-10T10:00:00Z"}`), &started)
	if started.StartedAt == nil || castbrick.WebhookEventLiveSessionStarted != "LiveSessionStarted" ||
		castbrick.WebhookEventLiveActivityClosed != "LiveActivityClosed" {
		t.Errorf("unexpected started payload: %+v", started)
	}
}
