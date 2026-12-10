package castbrick

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// LiveResource manages live interactions: polls, votes, word clouds, audience
// Q&A and quizzes.
//
// Participants answer on the web at https://castbrick.co/e/{code}; the
// presenter screen is https://castbrick.co/present/{presenterToken} (treat the
// presenter token like a secret). All routes live under /live and need an API
// key with full permission: SMS-only keys get 403.
type LiveResource struct{ c *Client }

// Live activity types (values for SaveLiveActivityRequest.Type).
const (
	LiveActivityPoll      = "Poll"
	LiveActivityVote      = "Vote"
	LiveActivityWordCloud = "WordCloud"
	LiveActivityQnA       = "QnA"
	LiveActivityQuiz      = "Quiz"
)

// ── Models ───────────────────────────────────────────────────────────────────

// LiveSessionListItem is a row of Live.ListSessions.
type LiveSessionListItem struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Keyword      *string    `json:"keyword,omitempty"`
	Code         string     `json:"code"`
	Status       string     `json:"status"`
	Channels     []string   `json:"channels"`
	Activities   int        `json:"activities"`
	Participants int        `json:"participants"`
	CreatedAt    time.Time  `json:"createdAt"`
	StartedAt    *time.Time `json:"startedAt,omitempty"`
	EndedAt      *time.Time `json:"endedAt,omitempty"`
}

// LiveOption is an option of a poll, vote or quiz. Key is A, B, C…
type LiveOption struct {
	ID        string `json:"id"`
	Key       string `json:"key"`
	Label     string `json:"label"`
	Order     int    `json:"order"`
	IsCorrect bool   `json:"isCorrect"`
}

// LiveActivity is an activity of a session. Status is Pending, Open or Closed.
type LiveActivity struct {
	ID            string       `json:"id"`
	Type          string       `json:"type"`
	Title         string       `json:"title"`
	Order         int          `json:"order"`
	Status        string       `json:"status"`
	AllowMultiple bool         `json:"allowMultiple"`
	MaxChoices    int          `json:"maxChoices"`
	AllowChange   bool         `json:"allowChange"`
	Channels      []string     `json:"channels"`
	OpenedAt      *time.Time   `json:"openedAt,omitempty"`
	ClosedAt      *time.Time   `json:"closedAt,omitempty"`
	Options       []LiveOption `json:"options"`
}

// LiveSession is returned by Live.GetSession. Status is Draft, Live or Ended.
type LiveSession struct {
	ID                    string         `json:"id"`
	Title                 string         `json:"title"`
	Keyword               *string        `json:"keyword,omitempty"`
	ShortCode             string         `json:"shortCode"`
	Code                  string         `json:"code"`
	PresenterToken        string         `json:"presenterToken"`
	Status                string         `json:"status"`
	Channels              []string       `json:"channels"`
	CurrentActivityID     *string        `json:"currentActivityId,omitempty"`
	ShowResultsToAudience bool           `json:"showResultsToAudience"`
	CreatedAt             time.Time      `json:"createdAt"`
	StartedAt             *time.Time     `json:"startedAt,omitempty"`
	EndedAt               *time.Time     `json:"endedAt,omitempty"`
	Participants          int            `json:"participants"`
	Responses             int            `json:"responses"`
	Activities            []LiveActivity `json:"activities"`
}

// SaveLiveSessionRequest is the body of Live.CreateSession and Live.UpdateSession.
//
// Channels currently only accepts "Web" (the default); Keyword is reserved for
// SMS voting, which is not available yet. On update, nil Channels and nil
// ShowResultsToAudience keep their current value.
type SaveLiveSessionRequest struct {
	Title                 string   `json:"title"`
	Keyword               *string  `json:"keyword,omitempty"`
	Channels              []string `json:"channels,omitempty"`
	ShowResultsToAudience *bool    `json:"showResultsToAudience,omitempty"`
}

// LiveOptionInput is an option when creating or updating an activity.
// IsCorrect marks the right answer of a quiz.
type LiveOptionInput struct {
	Label     string `json:"label"`
	IsCorrect bool   `json:"isCorrect,omitempty"`
}

// SaveLiveActivityRequest is the body of Live.CreateActivity and Live.UpdateActivity.
//
// Poll, Vote and Quiz need 2 to 20 options; a Quiz needs exactly one correct
// option. AllowMultiple, MaxChoices and AllowChange only apply to polls.
type SaveLiveActivityRequest struct {
	Type          string            `json:"type"`
	Title         string            `json:"title"`
	Options       []LiveOptionInput `json:"options,omitempty"`
	AllowMultiple bool              `json:"allowMultiple,omitempty"`
	MaxChoices    int               `json:"maxChoices,omitempty"`
	AllowChange   *bool             `json:"allowChange,omitempty"`
}

// LiveOptionResult is the count of one option.
type LiveOptionResult struct {
	ID        string  `json:"id"`
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Count     int     `json:"count"`
	Percent   float64 `json:"percent"`
	IsCorrect bool    `json:"isCorrect"`
}

// LiveWordResult is a visible word of a word cloud.
type LiveWordResult struct {
	Text  string `json:"text"`
	Count int    `json:"count"`
}

// LiveTextResult is a text answer (Q&A question or word). ID is the response
// ID used by Live.ApproveResponse / Live.RejectResponse. Status is Accepted,
// PendingModeration, Approved or Rejected.
type LiveTextResult struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Status    string    `json:"status"`
	Channel   string    `json:"channel"`
	CreatedAt time.Time `json:"createdAt"`
}

// LiveActivityResults are the aggregated results of one activity.
type LiveActivityResults struct {
	ID           string             `json:"id"`
	Type         string             `json:"type"`
	Title        string             `json:"title"`
	Status       string             `json:"status"`
	Participants int                `json:"participants"`
	Responses    int                `json:"responses"`
	Options      []LiveOptionResult `json:"options"`
	Words        []LiveWordResult   `json:"words"`
	Texts        []LiveTextResult   `json:"texts"`
}

// LiveLeaderboardEntry is a row of the quiz leaderboard (most correct answers;
// ties go to the fastest).
type LiveLeaderboardEntry struct {
	Rank     int    `json:"rank"`
	Name     string `json:"name"`
	Correct  int    `json:"correct"`
	Answered int    `json:"answered"`
}

// LiveSessionResults is returned by Live.GetResults. Leaderboard is nil when
// the session has no quiz.
type LiveSessionResults struct {
	SessionID         string                 `json:"sessionId"`
	Status            string                 `json:"status"`
	CurrentActivityID *string                `json:"currentActivityId,omitempty"`
	Participants      int                    `json:"participants"`
	Activities        []LiveActivityResults  `json:"activities"`
	Leaderboard       []LiveLeaderboardEntry `json:"leaderboard,omitempty"`
}

// ListLiveSessionsOptions contains optional paging and search for Live.ListSessions.
type ListLiveSessionsOptions struct {
	Page     int
	PageSize int
	Search   string
}

// ── Sessions ─────────────────────────────────────────────────────────────────

// ListSessions returns the sessions, most recent first.
func (r *LiveResource) ListSessions(ctx context.Context, opts ListLiveSessionsOptions) (*PagedResult[LiveSessionListItem], error) {
	page := opts.Page
	if page < 1 {
		page = 1
	}
	pageSize := opts.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	q := url.Values{}
	q.Set("page", strconv.Itoa(page))
	q.Set("pageSize", strconv.Itoa(pageSize))
	if opts.Search != "" {
		q.Set("search", opts.Search)
	}
	var out PagedResult[LiveSessionListItem]
	if err := r.c.getQuery(ctx, "/live/sessions", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateSession creates a session (status Draft) and returns its ID.
func (r *LiveResource) CreateSession(ctx context.Context, data SaveLiveSessionRequest) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := r.c.post(ctx, "/live/sessions", data, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

// GetSession returns a session with its activities, public code and presenter token.
func (r *LiveResource) GetSession(ctx context.Context, id string) (*LiveSession, error) {
	path, err := pathf("/live/sessions/%s", id)
	if err != nil {
		return nil, err
	}
	var out LiveSession
	if err := r.c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateSession updates a session. Ended sessions cannot be changed.
func (r *LiveResource) UpdateSession(ctx context.Context, id string, data SaveLiveSessionRequest) error {
	path, err := pathf("/live/sessions/%s", id)
	if err != nil {
		return err
	}
	return r.c.put(ctx, path, data, nil)
}

// DeleteSession deletes a session with all its activities and responses.
func (r *LiveResource) DeleteSession(ctx context.Context, id string) error {
	path, err := pathf("/live/sessions/%s", id)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, path)
}

// StartSession puts the session live (sends LiveSessionStarted the first time).
func (r *LiveResource) StartSession(ctx context.Context, id string) error {
	return r.postAction(ctx, "/live/sessions/%s/start", id)
}

// EndSession ends the session: closes the open activity and sends
// LiveSessionEnded. It cannot be undone.
func (r *LiveResource) EndSession(ctx context.Context, id string) error {
	return r.postAction(ctx, "/live/sessions/%s/end", id)
}

// GetResults returns the aggregated results of every activity of the session
// (and the quiz leaderboard, when there are quizzes).
func (r *LiveResource) GetResults(ctx context.Context, id string) (*LiveSessionResults, error) {
	path, err := pathf("/live/sessions/%s/results", id)
	if err != nil {
		return nil, err
	}
	var out LiveSessionResults
	if err := r.c.get(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ── Activities ───────────────────────────────────────────────────────────────

// CreateActivity adds an activity to a session and returns its ID.
func (r *LiveResource) CreateActivity(ctx context.Context, sessionID string, data SaveLiveActivityRequest) (string, error) {
	path, err := pathf("/live/sessions/%s/activities", sessionID)
	if err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := r.c.post(ctx, path, data, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

// UpdateActivity updates an activity and returns its ID. Type and options
// cannot change once the activity has responses.
func (r *LiveResource) UpdateActivity(ctx context.Context, sessionID, activityID string, data SaveLiveActivityRequest) (string, error) {
	path, err := pathf("/live/sessions/%s/activities/%s", sessionID, activityID)
	if err != nil {
		return "", err
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := r.c.put(ctx, path, data, &out); err != nil {
		return "", err
	}
	return out.ID, nil
}

// DeleteActivity deletes an activity and its responses.
func (r *LiveResource) DeleteActivity(ctx context.Context, activityID string) error {
	path, err := pathf("/live/activities/%s", activityID)
	if err != nil {
		return err
	}
	return r.c.delete(ctx, path)
}

// OpenActivity opens an activity for answers. It closes the activity that was
// open and puts the session live.
func (r *LiveResource) OpenActivity(ctx context.Context, activityID string) error {
	return r.postAction(ctx, "/live/activities/%s/open", activityID)
}

// CloseActivity closes an activity (sends LiveActivityClosed with its final results).
func (r *LiveResource) CloseActivity(ctx context.Context, activityID string) error {
	return r.postAction(ctx, "/live/activities/%s/close", activityID)
}

// ── Moderation ───────────────────────────────────────────────────────────────

// ApproveResponse approves an audience question (or word) so it shows on the
// presenter screen.
func (r *LiveResource) ApproveResponse(ctx context.Context, responseID string) error {
	return r.postAction(ctx, "/live/responses/%s/approve", responseID)
}

// RejectResponse rejects an audience question (or word).
func (r *LiveResource) RejectResponse(ctx context.Context, responseID string) error {
	return r.postAction(ctx, "/live/responses/%s/reject", responseID)
}

// SetWordHidden hides (hide = true) or shows again (hide = false) a word in a
// word cloud and returns how many responses were updated.
func (r *LiveResource) SetWordHidden(ctx context.Context, activityID, text string, hide bool) (int, error) {
	path, err := pathf("/live/activities/%s/words", activityID)
	if err != nil {
		return 0, err
	}
	var out struct {
		Updated int `json:"updated"`
	}
	if err := r.c.post(ctx, path, map[string]any{"text": text, "hide": hide}, &out); err != nil {
		return 0, err
	}
	return out.Updated, nil
}

func (r *LiveResource) postAction(ctx context.Context, format, id string) error {
	path, err := pathf(format, id)
	if err != nil {
		return err
	}
	return r.c.post(ctx, path, map[string]any{}, nil)
}
