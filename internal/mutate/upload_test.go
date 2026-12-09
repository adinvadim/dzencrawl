package mutate

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/adinvadim/dzencrawl/internal/apperr"
)

func slowUploadServer(t *testing.T, delay time.Duration) *server {
	t.Helper()
	return newServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		time.Sleep(delay)
		fmt.Fprint(w, `{"id":"img1"}`)
	})
}

func (s *server) postCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.posts
}

func uploadService(r *Runner) *Service {
	return &Service{Runner: r, PublisherID: "pub", Rid: func() string { return "rid" }}
}

func TestUploadWaitsLongerThanOrdinaryRequests(t *testing.T) {
	s := slowUploadServer(t, 300*time.Millisecond)
	r, _ := runner(s)
	r.Client.HTTP.Timeout = 50 * time.Millisecond
	id, err := uploadService(r).UploadFile(context.Background(), "pubid", "a.png", []byte("png"))
	if err != nil || id != "img1" {
		t.Fatalf("slow upload failed: id=%q err=%v", id, err)
	}
	if got := s.postCount(); got != 1 {
		t.Fatalf("upload sent %d times", got)
	}
	if _, err := r.Run(context.Background(), op()); !apperr.Is(err, "outcome_unknown") {
		t.Fatalf("an ordinary request outlived the client timeout: %v", err)
	}
}

func TestUnansweredUploadIsRetryableWithAnHonestHint(t *testing.T) {
	s := newServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) { hijackAndDrop(t, w) })
	r, _ := runner(s)
	_, err := uploadService(r).UploadFile(context.Background(), "pubid", "a.png", []byte("png"))
	e := apperr.As(err)
	if posts := s.postCount(); e.Code != "outcome_unknown" || !e.Retryable || posts != 2 {
		t.Fatalf("posts=%d %+v", posts, e)
	}
	for _, want := range []string{"no image id came back", "article is unchanged", "never shown", "safe to upload the same file again"} {
		if !strings.Contains(e.ReconcileHint, want) {
			t.Fatalf("hint %q lacks %q", e.ReconcileHint, want)
		}
	}
	if strings.Contains(e.ReconcileHint, "read the object") {
		t.Fatalf("hint still asks for an impossible read: %q", e.ReconcileHint)
	}
	pushed := refusedImage("a.png", err)
	if !apperr.Is(pushed, "remote_validation") || !apperr.As(pushed).Retryable {
		t.Fatalf("push path: %+v", pushed)
	}
}
