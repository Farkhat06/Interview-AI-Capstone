package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

const goodAnswer = "In my course project the search was slow, so I added an index. As a result search takes 0.2 seconds instead of 3."

// startInterview registers a student and starts an interview for them.
func startInterview(t *testing.T, ts *httptest.Server, c *http.Client, email string) (id string) {
	t.Helper()
	if code := call(t, c, "POST", ts.URL+"/api/auth/register", map[string]string{"name": "A", "email": email, "password": "Strong#pass1"}, nil); code != 200 {
		t.Fatalf("register: %d", code)
	}
	var iv map[string]any
	if code := call(t, c, "POST", ts.URL+"/api/interviews", map[string]string{"role": "QA engineer", "level": "Junior", "type": "Mixed", "difficulty": "Medium"}, &iv); code != 201 {
		t.Fatalf("create interview: %d", code)
	}
	return iv["id"].(string)
}

// AT-10: after deletion the interviews are gone and the login fails.
func TestDeleteHistoryAndAccount(t *testing.T) {
	ts, c := newTestServer(t)
	id := startInterview(t, ts, c, "d@example.com")
	call(t, c, "POST", ts.URL+"/api/interviews/"+id+"/answer", map[string]any{"text": goodAnswer}, nil)

	if code := call(t, c, "DELETE", ts.URL+"/api/interviews", nil, nil); code != 200 {
		t.Fatalf("delete history: %d", code)
	}
	var list []any
	call(t, c, "GET", ts.URL+"/api/interviews", nil, &list)
	if len(list) != 0 {
		t.Errorf("history still has %d interviews", len(list))
	}
	if code := call(t, c, "GET", ts.URL+"/api/interviews/"+id, nil, nil); code != http.StatusNotFound {
		t.Errorf("deleted interview: %d, want 404", code)
	}

	if code := call(t, c, "DELETE", ts.URL+"/api/me", nil, nil); code != 200 {
		t.Fatalf("delete account: %d", code)
	}
	if code := call(t, c, "GET", ts.URL+"/api/me", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("session after deletion: %d, want 401", code)
	}
	if code := call(t, c, "POST", ts.URL+"/api/auth/login", map[string]string{"email": "d@example.com", "password": "Strong#pass1"}, nil); code != http.StatusUnauthorized {
		t.Errorf("login after deletion: %d, want 401", code)
	}
}

// One student's deletion must not touch another student's interviews.
func TestDeleteKeepsOtherStudents(t *testing.T) {
	ts, a := newTestServer(t)
	startInterview(t, ts, a, "a@example.com")
	b := newStudent()
	id := startInterview(t, ts, b, "b@example.com")
	call(t, a, "DELETE", ts.URL+"/api/me", nil, nil)
	if code := call(t, b, "GET", ts.URL+"/api/interviews/"+id, nil, nil); code != 200 {
		t.Errorf("another student's interview: %d, want 200", code)
	}
}

// AT-11: answered questions are scored; an interview with no answers is deleted.
func TestEndInterviewEarly(t *testing.T) {
	ts, c := newTestServer(t)
	id := startInterview(t, ts, c, "e@example.com")
	url := ts.URL + "/api/interviews/" + id
	for i := range 2 {
		call(t, c, "POST", url+"/answer", map[string]any{"text": goodAnswer, "turn": i}, nil)
	}
	var iv struct {
		Status string
		Turns  []Turn
		Report *Report
	}
	call(t, c, "POST", url+"/finish", nil, &iv)
	if iv.Status != "finished" || len(iv.Turns) != 2 || iv.Report == nil || iv.Report.FinalScore == 0 {
		t.Errorf("early end: status %q, %d turns, report %+v", iv.Status, len(iv.Turns), iv.Report)
	}

	var created map[string]any
	call(t, c, "POST", ts.URL+"/api/interviews", map[string]string{"role": "QA engineer", "level": "Junior", "type": "Mixed", "difficulty": "Easy"}, &created)
	url = ts.URL + "/api/interviews/" + created["id"].(string)
	var res map[string]any
	call(t, c, "POST", url+"/finish", nil, &res)
	if res["deleted"] != true {
		t.Errorf("ending without answers: %v, want deleted", res)
	}
	if code := call(t, c, "GET", url, nil, nil); code != http.StatusNotFound {
		t.Errorf("empty interview: %d, want 404", code)
	}
}

// PB-03: the same answer sent twice counts once.
func TestSameAnswerTwiceCountsOnce(t *testing.T) {
	ts, c := newTestServer(t)
	id := startInterview(t, ts, c, "t@example.com")
	url := ts.URL + "/api/interviews/" + id
	body := map[string]any{"text": goodAnswer, "turn": 0}
	if code := call(t, c, "POST", url+"/answer", body, nil); code != 200 {
		t.Fatalf("first answer: %d", code)
	}
	if code := call(t, c, "POST", url+"/answer", body, nil); code != http.StatusConflict {
		t.Errorf("second copy: %d, want 409", code)
	}
	var iv struct{ Turns []Turn }
	call(t, c, "GET", url, nil, &iv)
	if len(iv.Turns) != 2 || iv.Turns[1].Score != nil {
		t.Errorf("the copy was used as the answer to question 2: %+v", iv.Turns)
	}
}

// An answer that is still being scored must not bring back an interview the
// student deleted, or overwrite a newer answer.
func TestSaveAnswerChecksState(t *testing.T) {
	s, err := OpenStore(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	iv := &Interview{ID: "i1", UserID: "u1", Status: "active", Turns: make([]Turn, 1)}
	if err := s.SaveInterview(iv); err != nil {
		t.Fatal(err)
	}
	next := *iv
	next.Turns = make([]Turn, 2)
	if err := s.SaveAnswer(&next, 1); err != nil {
		t.Fatalf("first copy: %v", err)
	}
	if err := s.SaveAnswer(&next, 1); err != errStale {
		t.Errorf("second copy: %v, want errStale", err)
	}
	s.DeleteInterviews("u1")
	if err := s.SaveAnswer(&next, 2); err != errStale {
		t.Errorf("after deletion: %v, want errStale", err)
	}
	if got := s.Interviews("u1"); len(got) != 0 {
		t.Error("a deleted interview came back")
	}
}
