package main

import (
	"bytes"
	"context"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// PB-02: a slow model is cut off by the per-call limit, even when the request
// itself has no deadline, and the built-in rules score the answer.
func TestModelCallHasTimeLimit(t *testing.T) {
	if modelTimeout != 20*time.Second {
		t.Errorf("modelTimeout is %v, NFR-02 says 20 s", modelTimeout)
	}
	e := fakeClaude(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	})
	e.timeout = 100 * time.Millisecond
	iv := pocInterview()
	start := time.Now()
	ev := e.Evaluate(context.Background(), iv, 0, false)
	if d := time.Since(start); d > time.Second {
		t.Errorf("fallback took %v, want about %v", d, e.timeout)
	}
	if want := heuristicEvaluate(iv, iv.Turns[0], false); ev.Score != want.Score {
		t.Errorf("score %d, want the offline score %d", ev.Score, want.Score)
	}
}

func TestCallCost(t *testing.T) {
	c, ok := callCost("claude-opus-5-5", 13000, 4200)
	if !ok || math.Abs(c-0.136) > 1e-9 {
		t.Errorf("cost %v %v, want 0.136", c, ok)
	}
	if _, ok := callCost("some-new-model", 1, 1); ok {
		t.Error("an unknown model must not get a made-up price")
	}
}

// The usage line has tokens and cost, but never the student's words.
func TestUsageIsLoggedWithoutAnswer(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	e := fakeClaude(t, func(w http.ResponseWriter, r *http.Request) {
		modelReply(w, `{"parts":{"structure":10,"evidence":10,"impact":10,"accuracy":10},"reason":"r","advice":"a"}`, "end_turn")
	})
	e.model = "claude-opus-5-5"
	iv := pocInterview()
	e.Evaluate(context.Background(), iv, 0, false)
	got := buf.String()
	if !strings.Contains(got, "claude usage: model=claude-opus-5-5 input=1 output=1 cost=$0.0000") {
		t.Errorf("no usage line in the log: %q", got)
	}
	if strings.Contains(got, "added an index") {
		t.Error("the log contains the student's answer")
	}
}
