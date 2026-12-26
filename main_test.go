package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// newTestServer starts the app with an empty database and offline scoring.
func newTestServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	store, err := OpenStore(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer((&server{store: store, ai: &Evaluator{}}).routes())
	t.Cleanup(ts.Close)
	return ts, newStudent()
}

// newStudent returns a client with its own cookies, like a separate browser.
func newStudent() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func call(t *testing.T, c *http.Client, method, url string, body any, out any) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, url, &buf)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func TestCheckPassword(t *testing.T) {
	for pw, ok := range map[string]bool{"short1!": false, "longpassword": false, "longpassword1": false, "example#pass9": true} {
		if got := checkPassword(pw) == nil; got != ok {
			t.Errorf("checkPassword(%q) ok = %v, want %v", pw, got, ok)
		}
	}
}

// US1: register, stay logged in, log out, log back in.
func TestRegisterAndLogin(t *testing.T) {
	ts, c := newTestServer(t)
	user := map[string]string{"name": "Aruzhan", "email": "a@example.com", "password": "Strong#pass1"}
	if code := call(t, c, "POST", ts.URL+"/api/auth/register", user, nil); code != 200 {
		t.Fatalf("register: %d", code)
	}
	if code := call(t, c, "POST", ts.URL+"/api/auth/register", user, nil); code != http.StatusConflict {
		t.Errorf("duplicate register: %d, want 409", code)
	}
	var me map[string]any
	if code := call(t, c, "GET", ts.URL+"/api/me", nil, &me); code != 200 || me["name"] != "Aruzhan" {
		t.Fatalf("me after register: %d %v", code, me)
	}
	call(t, c, "POST", ts.URL+"/api/auth/logout", nil, nil)
	if code := call(t, c, "GET", ts.URL+"/api/me", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("me after logout: %d, want 401", code)
	}
	if code := call(t, c, "POST", ts.URL+"/api/auth/login", map[string]string{"email": "A@example.com", "password": "wrong#pass1"}, nil); code != http.StatusUnauthorized {
		t.Errorf("wrong password: %d, want 401", code)
	}
	if code := call(t, c, "POST", ts.URL+"/api/auth/login", map[string]string{"email": "A@example.com", "password": "Strong#pass1"}, nil); code != 200 {
		t.Errorf("login: %d", code)
	}
}

// The login cookie must be Secure behind an HTTPS proxy (Sprint 1 login bug).
func TestCookieSecureBehindProxy(t *testing.T) {
	ts, _ := newTestServer(t)
	body := strings.NewReader(`{"name":"A","email":"p@example.com","password":"Strong#pass1"}`)
	req, _ := http.NewRequest("POST", ts.URL+"/api/auth/register", body)
	req.Header.Set("X-Forwarded-Proto", "https")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if cs := resp.Cookies(); len(cs) == 0 || !cs[0].Secure || !cs[0].HttpOnly {
		t.Errorf("session cookie should be Secure and HttpOnly behind HTTPS, got %+v", cs)
	}
}

// US2-US6: set up an interview, answer all questions, get a report and history.
func TestFullInterview(t *testing.T) {
	ts, c := newTestServer(t)
	call(t, c, "POST", ts.URL+"/api/auth/register", map[string]string{"name": "A", "email": "f@example.com", "password": "Strong#pass1"}, nil)

	if code := call(t, c, "POST", ts.URL+"/api/interviews", map[string]string{"role": "Frontend developer", "level": "Junior", "type": "Mixed", "difficulty": "Banana"}, nil); code != 400 {
		t.Errorf("bad difficulty: %d, want 400", code)
	}
	var iv map[string]any
	call(t, c, "POST", ts.URL+"/api/interviews", map[string]string{"role": "Frontend developer", "level": "Junior", "type": "Mixed", "difficulty": "Hard"}, &iv)
	id := iv["id"].(string)

	answer := "First I opened DevTools and found that the gallery loaded 200 photos at once, so I added lazy loading. As a result the page loads 3 times faster."
	asked := 0
	for iv["status"] == "active" && asked < 10 {
		call(t, c, "POST", ts.URL+"/api/interviews/"+id+"/answer", map[string]any{"text": answer, "seconds": 30}, &iv)
		asked++
	}
	if asked != questionsPerInterview {
		t.Errorf("asked %d questions, want %d (follow-ups are off until the next version)", asked, questionsPerInterview)
	}
	rep := iv["report"].(map[string]any)
	skills := rep["skills"].(map[string]any)
	for _, k := range partOrder {
		if _, ok := skills[k]; !ok {
			t.Errorf("report skills missing %q: %v", k, skills)
		}
	}
	for _, turn := range iv["turns"].([]any) {
		tr := turn.(map[string]any)
		if tr["advice"] == "" || tr["parts"] == nil {
			t.Errorf("answer without advice or rubric parts: %v", tr)
		}
	}

	var list []map[string]any
	call(t, c, "GET", ts.URL+"/api/interviews", nil, &list)
	if len(list) != 1 || list[0]["score"] == nil {
		t.Errorf("history: %v", list)
	}
}

// Sprint 2: a long answer must not score higher just because it is long.
func TestLengthIsNotQuality(t *testing.T) {
	iv := &Interview{Level: "Junior", Difficulty: "Medium"}
	short := Turn{Title: "Solving a difficult problem", Kind: "behavioral",
		Answer: "In my course project the search was slow, so I added an index. As a result search takes 0.2 seconds instead of 3."}
	long := short
	long.Answer = strings.Repeat(short.Answer+" ", 5)
	s, l := heuristicEvaluate(iv, short, false).Score, heuristicEvaluate(iv, long, false).Score
	if l > s {
		t.Errorf("long answer scored %d, short %d: length must not add points", l, s)
	}
}

// Sprint 3: every tip quotes the student's own words.
func TestAdviceQuotesAnswer(t *testing.T) {
	iv := &Interview{Level: "Junior", Difficulty: "Medium"}
	tr := Turn{Title: "A project you are proud of", Kind: "behavioral", Answer: "We built a website for a student club and we fixed the design together."}
	ev := heuristicEvaluate(iv, tr, false)
	if !strings.Contains(ev.Advice, "“We built a website") {
		t.Errorf("advice should quote the answer, got %q", ev.Advice)
	}
	if ev.Parts == nil || ev.Parts.Sum() == 0 {
		t.Errorf("missing rubric parts: %+v", ev.Parts)
	}
}

// Sprint 2 review: juniors should not be scored as strictly as middles.
func TestLevelExpectations(t *testing.T) {
	tr := Turn{Title: "Working with feedback", Kind: "behavioral", Answer: "My mentor said my code was messy, so I started using a linter. Now my reviews have fewer comments."}
	intern := heuristicEvaluate(&Interview{Level: "Intern", Difficulty: "Medium"}, tr, false).Score
	middle := heuristicEvaluate(&Interview{Level: "Middle", Difficulty: "Medium"}, tr, false).Score
	if intern <= middle {
		t.Errorf("intern %d should score above middle %d for the same answer", intern, middle)
	}
}

// A decimal number must not cut the quote: "0.2 seconds" used to become "2 seconds".
func TestQuoteKeepsDecimals(t *testing.T) {
	got := quote("I added an index. Now search takes 0.2 seconds instead of 3.", true)
	if want := "“Now search takes 0.2 seconds instead of 3”"; got != want {
		t.Errorf("quote = %s, want %s", got, want)
	}
}
