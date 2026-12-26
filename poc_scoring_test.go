package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Proof of concept for PA2. The riskiest part of InterviewAI is scoring: it
// depends on an external language model, and a score is useless if it is wrong
// or never arrives. These tests check three things without a real API key:
//   1. a broken or slow model never breaks an interview (fallback),
//   2. the offline rubric ranks answers better than a naive length baseline,
//   3. the server answers quickly when several students use it at once.

// fakeClaude returns an Evaluator that talks to a local stand-in for the
// Claude API. The handler decides what the "model" replies.
func fakeClaude(t *testing.T, h http.HandlerFunc) *Evaluator {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	c := anthropic.NewClient(option.WithBaseURL(ts.URL), option.WithAPIKey("test-key"), option.WithMaxRetries(0))
	return &Evaluator{client: &c, model: "test-model"}
}

// modelReply writes a Messages API response with the given text.
func modelReply(w http.ResponseWriter, text, stop string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "test-model",
		"content":     []map[string]string{{"type": "text", "text": text}},
		"stop_reason": stop, "usage": map[string]int{"input_tokens": 1, "output_tokens": 1},
	})
}

func pocInterview() *Interview {
	return &Interview{Role: "Backend developer", Level: "Junior", Type: "Mixed", Difficulty: "Medium", Turns: []Turn{{
		Title: "Solving a difficult problem", Kind: "behavioral", Text: "Tell me about a time you solved a difficult problem.",
		Answer: "In my course project the search was slow, so I added an index. As a result search takes 0.2 seconds instead of 3.",
	}}}
}

func TestPoCModelScoreIsUsed(t *testing.T) {
	e := fakeClaude(t, func(w http.ResponseWriter, r *http.Request) {
		// Text around the JSON and a part above 25 must both be tolerated.
		modelReply(w, "Here is the score:\n"+`{"parts":{"structure":20,"evidence":99,"impact":15,"accuracy":-4},"reason":"from the model","advice":"a","followUp":null}`, "end_turn")
	})
	ev := e.Evaluate(context.Background(), pocInterview(), 0, false)
	if ev.Reason != "from the model" {
		t.Fatalf("model reply was not used: %+v", ev)
	}
	if want := (Parts{20, 25, 15, 0}); *ev.Parts != want || ev.Score != 60 {
		t.Errorf("parts %+v score %d, want %+v and 60", *ev.Parts, ev.Score, want)
	}
}

func TestPoCFallbackWhenModelFails(t *testing.T) {
	iv := pocInterview()
	want := heuristicEvaluate(iv, iv.Turns[0], false)
	cases := map[string]http.HandlerFunc{
		"server error": func(w http.ResponseWriter, r *http.Request) { http.Error(w, `{"type":"error"}`, 500) },
		"rate limited": func(w http.ResponseWriter, r *http.Request) { http.Error(w, `{"type":"error"}`, 429) },
		"not JSON":     func(w http.ResponseWriter, r *http.Request) { modelReply(w, "Great answer, well done!", "end_turn") },
		"truncated JSON": func(w http.ResponseWriter, r *http.Request) {
			modelReply(w, `{"parts":{"structure":20,"evid`, "max_tokens")
		},
		"refusal": func(w http.ResponseWriter, r *http.Request) { modelReply(w, "", "refusal") },
		"no reply in time": func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
			}
		},
	}
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()
			start := time.Now()
			ev := fakeClaude(t, h).Evaluate(ctx, iv, 0, false)
			if ev.Score != want.Score || ev.Advice != want.Advice {
				t.Errorf("got %+v, want the offline result %+v", ev, want)
			}
			if d := time.Since(start); d > 2*time.Second {
				t.Errorf("fallback took %v", d)
			}
		})
	}
}

type calibration struct {
	Questions []struct{ Role, Kind, Title, Text, Weak, Medium, Strong string }
}

// ranked counts how many weak<medium, medium<strong and weak<strong pairs a
// scorer puts in the right order. Ties count as wrong.
func ranked(c calibration, score func(role string, t Turn) int) (right, total int) {
	for _, q := range c.Questions {
		s := make([]int, 3)
		for i, a := range []string{q.Weak, q.Medium, q.Strong} {
			s[i] = score(q.Role, Turn{Title: q.Title, Text: q.Text, Kind: q.Kind, Answer: a})
		}
		for _, p := range [][2]int{{0, 1}, {1, 2}, {0, 2}} {
			total++
			if s[p[0]] < s[p[1]] {
				right++
			}
		}
	}
	return
}

func TestPoCRubricBeatsLengthBaseline(t *testing.T) {
	b, err := os.ReadFile("testdata/calibration.json")
	if err != nil {
		t.Fatal(err)
	}
	var c calibration
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	rubricScore := func(role string, tr Turn) int {
		return heuristicEvaluate(&Interview{Role: role, Level: "Junior", Difficulty: "Medium"}, tr, false).Score
	}
	length := func(_ string, tr Turn) int { return len(strings.Fields(tr.Answer)) }
	for _, q := range c.Questions {
		var s, w []int
		for _, a := range []string{q.Weak, q.Medium, q.Strong} {
			tr := Turn{Title: q.Title, Text: q.Text, Kind: q.Kind, Answer: a}
			s, w = append(s, rubricScore(q.Role, tr)), append(w, length("", tr))
		}
		t.Logf("%-28s rubric %v  words %v", q.Title, s, w)
	}
	r, n := ranked(c, rubricScore)
	bl, _ := ranked(c, length)
	t.Logf("pairs in the right order: rubric %d/%d, length baseline %d/%d", r, n, bl, n)
	if r <= bl {
		t.Errorf("rubric %d/%d is not better than the length baseline %d/%d", r, n, bl, n)
	}
}

// 20 students answer five questions each at the same time, offline scoring.
func TestPoCTwentyStudentsAtOnce(t *testing.T) {
	ts, _ := newTestServer(t)
	const students = 20
	var (
		mu    sync.Mutex
		times []time.Duration
		fails atomic.Int32
		wg    sync.WaitGroup
	)
	post := func(c *http.Client, path, body string, out any) error {
		resp, err := c.Post(ts.URL+path, "application/json", strings.NewReader(body))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s: %d", path, resp.StatusCode)
		}
		return json.NewDecoder(resp.Body).Decode(out)
	}
	for i := range students {
		wg.Go(func() {
			jar, _ := cookiejar.New(nil)
			c := &http.Client{Jar: jar}
			var out map[string]any
			err := post(c, "/api/auth/register", fmt.Sprintf(`{"name":"S","email":"s%d@example.com","password":"Strong#pass1"}`, i), &out)
			if err == nil {
				err = post(c, "/api/interviews", `{"role":"QA engineer","level":"Junior","type":"Mixed","difficulty":"Medium"}`, &out)
			}
			id, _ := out["id"].(string)
			for n := 0; err == nil && n < questionsPerInterview; n++ {
				start := time.Now()
				err = post(c, "/api/interviews/"+id+"/answer", `{"text":"In my project I wrote 12 tests, so we found the bug before release.","seconds":20}`, &out)
				mu.Lock()
				times = append(times, time.Since(start))
				mu.Unlock()
			}
			if err != nil || out["status"] != "finished" {
				fails.Add(1)
				t.Logf("student %d: %v, status %v", i, err, out["status"])
			}
		})
	}
	wg.Wait()
	if fails.Load() > 0 {
		t.Fatalf("%d of %d interviews did not finish", fails.Load(), students)
	}
	slices.Sort(times)
	p95 := times[len(times)*95/100]
	t.Logf("%d answers, median %v, p95 %v, max %v", len(times), times[len(times)/2], p95, times[len(times)-1])
	if p95 > 500*time.Millisecond {
		t.Errorf("p95 %v is above the 500 ms target (NFR-01)", p95)
	}
}

// The prompt grows with every answer, so cost per interview is bounded by
// measuring what is really sent for a full five-question interview.
func TestPoCPromptSize(t *testing.T) {
	var sent []int
	e := fakeClaude(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			System   []struct{ Text string }
			Messages []struct{ Content []struct{ Text string } }
		}
		json.NewDecoder(r.Body).Decode(&body)
		n := len(body.System[0].Text)
		for _, m := range body.Messages {
			for _, c := range m.Content {
				n += len(c.Text)
			}
		}
		sent = append(sent, n)
		modelReply(w, "no JSON, so the offline path answers", "end_turn")
	})
	store, err := OpenStore(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer((&server{store: store, ai: e}).routes())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	var iv map[string]any
	call(t, c, "POST", ts.URL+"/api/auth/register", map[string]string{"name": "A", "email": "c@example.com", "password": "Strong#pass1"}, nil)
	call(t, c, "POST", ts.URL+"/api/interviews", map[string]string{"role": "Backend developer", "level": "Junior", "type": "Mixed", "difficulty": "Medium"}, &iv)
	answer := strings.Repeat("In my course project I added an index and the search became three times faster. ", 9) // about 125 words, one minute of speech
	for iv["status"] == "active" {
		call(t, c, "POST", ts.URL+"/api/interviews/"+iv["id"].(string)+"/answer", map[string]any{"text": answer, "seconds": 60}, &iv)
	}
	total := 0
	for _, n := range sent {
		total += n
	}
	t.Logf("%d model calls, characters sent per call %v, total %d", len(sent), sent, total)
	if len(sent) != questionsPerInterview+2 {
		t.Errorf("%d model calls, want %d", len(sent), questionsPerInterview+2)
	}
}
