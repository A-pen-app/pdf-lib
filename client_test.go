package pdf

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/A-pen-app/logging"
)

func TestMain(m *testing.M) {
	if err := logging.Initialize(nil); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestGenerateSendsRequest(t *testing.T) {
	var got GenerateRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/generate" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("request = %s %s %q", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Write([]byte("png-bytes"))
	}))
	defer srv.Close()

	res, err := NewClient(srv.URL).GenerateShareImage(context.Background(), TemplateSharePostApen, SharePostData{})
	if err != nil {
		t.Fatalf("GenerateShareImage: %v", err)
	}
	if string(res.Data) != "png-bytes" || got.Template != string(TemplateSharePostApen) || got.OutputType != OutputTypeImage {
		t.Fatalf("result %q, request %+v", res.Data, got)
	}
}

func TestGenerateStopsWhenContextIsCancelled(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := NewClient(srv.URL).GenerateShareImage(ctx, TemplateSharePostApen, SharePostData{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("GenerateShareImage err = %v, want it to wrap context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("GenerateShareImage returned after %v, want shortly after the 100ms deadline", elapsed)
	}
}
