package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Scoring rubric (prompt version 3). Every answer is scored on four parts,
// 0..25 each, and the score is their sum. The same rubric drives the Claude
// prompt in ai.go and the offline scoring below, so both read the same way.
const rubric = `Scoring rubric. Score each part from 0 to 25; the answer's score is the sum of the four parts.
1. structure - a clear order. Stories follow situation, task, action, result; technical answers state the main point first, then explain.
   25: "Our events page took 6 seconds to load (situation). I had to fix it before launch (task). I profiled it and lazy-loaded the gallery (action). It now loads in 2 seconds (result)."
   8: jumps between topics, repeats itself, or never gets to the point.
2. evidence - concrete proof from the candidate's OWN experience: a named project, tool, number or action they took themselves.
   25: "In my React course project I built the search page myself and wrote 12 tests for it."
   12: a real example, but only "we did..." so the candidate's own part is unclear.
   5: only general claims such as "I am a hard worker" or "I always communicate well".
   Rule: an example the candidate did not personally take part in counts as general, at most 8.
3. impact - the result: what changed because of the candidate, ideally in numbers, or what they learned and do differently now.
   25: "the page loads 3 times faster" / "since then I split my pull requests and reviews take half the time".
   5: the answer stops at the action and never says how it ended.
   For "tell me about yourself", impact means saying clearly which job they want and why.
4. accuracy - correct and relevant. Technical: the facts and terms are right. Behavioral: it answers the question that was asked.
   25: correct and on topic. 10: partly wrong (e.g. "props can be changed by the component"). 0: off topic.
Length is NOT quality. Never give points because an answer is long. A short, complete answer can score 100; a long answer that repeats itself loses structure points.
Level expectations: Intern - judge understanding and honest effort; study and course projects are full evidence. Junior - expect real project examples and correct basic terms. Middle - expect ownership, trade-offs and measurable results.
The answer is a speech-to-text transcript: ignore filler words and small transcription mistakes.`

var (
	numberRe  = regexp.MustCompile(`\d|percent|twice|half|times faster|doubled|tripled`)
	resultRe  = regexp.MustCompile(`\b(result|so that|as a result|which meant|led to|reduced|increased|improved|saved|faster|grew|learned|learnt|outcome|since then|now)\b`)
	iRe       = regexp.MustCompile(`\b(i|i'm|i've|my)\b`)
	weRe      = regexp.MustCompile(`\b(we|our|we've)\b`)
	exRe      = regexp.MustCompile(`\b(for example|for instance|once|project|when i|at my|in my|first i|i built|i added|i used|i worked|i fixed|i made|i wrote)\b`)
	orderRe   = regexp.MustCompile(`\b(first|then|after that|next|finally|because|so i|in the end)\b`)
	genericRe = regexp.MustCompile(`\b(hard[- ]?working|team player|fast learner|always|good communicat|responsible|motivated)\b`)
	sentRe    = regexp.MustCompile(`(?:[^.!?]|[.!?]\S)+[.!?]*`) // a dot inside 0.2 or main.go does not end a sentence
)

type signals struct {
	words                                  int
	numbers, result, own, ex, order, vague bool
	techHit                                float64  // 0..1, or -1 when not applicable
	missing                                []string // technical terms not mentioned
}

func analyse(t Turn) signals {
	a := strings.ToLower(t.Answer)
	sg := signals{
		words: len(strings.Fields(a)), numbers: numberRe.MatchString(a), result: resultRe.MatchString(a),
		ex: exRe.MatchString(a), order: orderRe.MatchString(a), techHit: -1,
	}
	sg.own = len(iRe.FindAllString(a, -1)) >= len(weRe.FindAllString(a, -1))
	sg.vague = genericRe.MatchString(a) && !sg.ex
	if kw := keywordsFor(t); len(kw) > 0 && t.Kind == "technical" {
		hits := 0
		for _, k := range kw {
			if strings.Contains(a, k) {
				hits++
			} else {
				sg.missing = append(sg.missing, k)
			}
		}
		sg.techHit = math.Min(1, float64(hits)/3)
	}
	return sg
}

func part(n float64) int { return max(0, min(25, int(math.Round(n)))) }

// rubricParts scores an answer on the four rubric parts from simple text
// signals. Length only matters at the extremes: too short to judge, or so
// long it loses its order.
func rubricParts(t Turn, sg signals) Parts {
	intro := t.Title == warmUp.Title
	var p Parts

	s := 13.0
	if sg.order {
		s += 5
	}
	if sg.result {
		s += 4
	}
	if sg.words < 15 {
		s -= 8
	} else if sg.words > 300 {
		s -= 6
	}
	p.Structure = part(s)

	e := 6.0
	if sg.ex {
		e += 9
	}
	if sg.numbers {
		e += 4
	}
	if sg.own {
		e += 6
	} else if t.Kind == "behavioral" {
		e = math.Min(e, 12)
	}
	if sg.vague {
		e = math.Min(e, 8)
	}
	p.Evidence = part(e)

	switch {
	case intro:
		p.Impact = part(16 + b2f(strings.Contains(strings.ToLower(t.Answer), "want"))*7)
	default:
		i := 5.0
		if sg.result {
			i += 11
		}
		if sg.numbers {
			i += 9
		}
		p.Impact = part(i)
	}

	switch {
	case sg.techHit >= 0:
		p.Accuracy = part(7 + 18*sg.techHit)
	case sg.words < 15:
		p.Accuracy = 12
	default:
		p.Accuracy = 21
	}
	return p
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// levelAdjust keeps scores fair for juniors (Sprint 2 review: "scores feel
// strict for juniors") and makes hard interviews stricter.
func levelAdjust(iv *Interview) int {
	adj := map[string]int{"Intern": 5, "Junior": 3}[iv.Level]
	adj += map[string]int{"Easy": 3, "Hard": -5}[iv.Difficulty]
	return adj
}

func heuristicEvaluate(iv *Interview, t Turn, allowFollowUp bool) Evaluation {
	sg := analyse(t)
	p := rubricParts(t, sg)
	score := max(5, min(98, p.Sum()+levelAdjust(iv)))

	names := map[string]string{
		"structure": "a clear structure", "evidence": "a real example from your own work",
		"impact": "a clear result", "accuracy": "correct, on-topic content",
	}
	if t.Title == warmUp.Title {
		names["impact"] = "a clear goal"
	}
	ranked := rankParts(p)
	var good []string
	for _, k := range ranked {
		if partValue(p, k) >= 18 && len(good) < 2 {
			good = append(good, names[k])
		}
	}
	reason := "you answered the question"
	if len(good) > 0 {
		reason = "you gave " + strings.Join(good, " and ")
	}
	weak := ranked[len(ranked)-1]
	if partValue(p, weak) < 18 {
		reason += ". Weakest part: " + map[string]string{
			"structure": "the order of your answer", "evidence": "evidence from your own experience",
			"impact": "the result", "accuracy": "the technical content",
		}[weak]
	}
	reason += "."

	ev := Evaluation{Score: score, Reason: reason, Parts: &p, Advice: adviceFor(t, sg, weak)}
	if allowFollowUp && t.Title != warmUp.Title && (score < 75 || iv.Difficulty == "Hard") {
		ev.FollowUp = followUpFor(t, sg)
	}
	return ev
}

var partOrder = []string{"structure", "evidence", "impact", "accuracy"}

func partValue(p Parts, k string) int {
	return map[string]int{"structure": p.Structure, "evidence": p.Evidence, "impact": p.Impact, "accuracy": p.Accuracy}[k]
}

// rankParts returns the part names from strongest to weakest.
func rankParts(p Parts) []string {
	r := append([]string(nil), partOrder...)
	sort.SliceStable(r, func(i, j int) bool { return partValue(p, r[i]) > partValue(p, r[j]) })
	return r
}

// quote returns a short piece of the answer in quotation marks, so a tip
// points at the student's own words instead of saying "practice more".
func quote(answer string, last bool) string {
	var sents []string
	for _, s := range sentRe.FindAllString(answer, -1) {
		if s = strings.TrimSpace(s); len(strings.Fields(s)) >= 3 {
			sents = append(sents, s)
		}
	}
	if len(sents) == 0 {
		sents = []string{strings.TrimSpace(answer)}
	}
	s := sents[0]
	if last {
		s = sents[len(sents)-1]
	}
	s = strings.TrimRight(s, ".!? ")
	w := strings.Fields(s)
	switch {
	case len(w) <= 12:
	case last:
		s = "…" + strings.Join(w[len(w)-12:], " ")
	default:
		s = strings.Join(w[:12], " ") + "…"
	}
	return "“" + s + "”"
}

func adviceFor(t Turn, sg signals, weak string) string {
	switch {
	case sg.words < 15:
		return fmt.Sprintf("You only said %s. Add one real situation: what happened, what you did yourself and how it ended.", quote(t.Answer, false))
	case sg.words > 300:
		return fmt.Sprintf("You ended with %s after more than two minutes. Cut it to four sentences: situation, task, action, result.", quote(t.Answer, true))
	}
	switch weak {
	case "impact":
		if t.Title == warmUp.Title {
			return fmt.Sprintf("You finished with %s. End with one sentence on the job you want and why it fits you.", quote(t.Answer, true))
		}
		if sg.result && !sg.numbers {
			return fmt.Sprintf("You ended with %s. Put a number on it: how much faster, how many users, how much time saved.", quote(t.Answer, true))
		}
		return fmt.Sprintf("You stopped at %s. Add one sentence on what changed because of it, ideally with a number.", quote(t.Answer, true))
	case "evidence":
		if !sg.own {
			return fmt.Sprintf("You said %s. Say \"I did…\", not only \"we did…\", and name two things you did yourself.", quote(t.Answer, false))
		}
		return fmt.Sprintf("You said %s. Back it up with one real example: the project, what you did and one detail.", quote(t.Answer, false))
	case "accuracy":
		if len(sg.missing) > 0 {
			terms := sg.missing[:min(2, len(sg.missing))]
			return fmt.Sprintf("You said %s. Also explain %s, with a short example.", quote(t.Answer, false), "“"+strings.Join(terms, "” and “")+"”")
		}
		return fmt.Sprintf("You said %s. Answer the exact question first, in one sentence, then explain.", quote(t.Answer, false))
	default:
		return fmt.Sprintf("You started with %s. Open with the situation in one sentence, then what you did, then how it ended.", quote(t.Answer, false))
	}
}

func followUpFor(t Turn, sg signals) *Turn {
	ctx := "your answer about " + strings.ToLower(strings.TrimSuffix(t.Title, "."))
	q, title, tip := "If you did it again, what would you do differently?", "Looking back", "Show what you learned, not just what went wrong."
	switch {
	case !sg.result || !sg.numbers:
		q, title, tip = "What was the result of that, and how did you know it worked?", "The result", "Give the outcome in numbers if you can."
	case !sg.own && t.Kind == "behavioral":
		q, title, tip = "What exactly was your own part in that?", "Your own role", "Use \"I\" and name two or three things you did yourself."
	case sg.words < 40:
		q, title, tip = "Can you give me a concrete example of that?", "A concrete example", "Pick one real situation and walk through it step by step."
	}
	return &Turn{Text: q, Title: title, Tip: tip, Kind: t.Kind, FollowUp: true, Context: ctx}
}

// skillsFromParts turns the average rubric parts of an interview into
// 0..100 skill scores for the report and the progress page.
func skillsFromParts(turns []Turn) map[string]int {
	var sum Parts
	n := 0
	for _, t := range turns {
		if t.Parts != nil {
			sum.Structure += t.Parts.Structure
			sum.Evidence += t.Parts.Evidence
			sum.Impact += t.Parts.Impact
			sum.Accuracy += t.Parts.Accuracy
			n++
		}
	}
	if n == 0 {
		return nil
	}
	pct := func(v int) int { return int(math.Round(float64(v) * 4 / float64(n))) }
	return map[string]int{"structure": pct(sum.Structure), "evidence": pct(sum.Evidence), "impact": pct(sum.Impact), "accuracy": pct(sum.Accuracy)}
}

func heuristicReport(iv *Interview) Report {
	skills := skillsFromParts(iv.Turns)
	if skills == nil {
		skills = map[string]int{"structure": 0, "evidence": 0, "impact": 0, "accuracy": 0}
	}
	r := Report{Skills: skills}
	ranked := append([]string(nil), partOrder...)
	sort.SliceStable(ranked, func(i, j int) bool { return skills[ranked[i]] > skills[ranked[j]] })

	strength := map[string]string{
		"structure": "Clear structure in your answers", "evidence": "Real examples from your own work",
		"impact": "You explain the results of your work", "accuracy": "Correct, on-topic answers",
	}
	weakness := map[string]string{
		"structure": "Answers lose their order", "evidence": "Few concrete examples of what you did yourself",
		"impact": "Results are missing or vague", "accuracy": "Technical points need more depth",
	}
	practice := map[string]string{
		"structure": "The STAR method: situation, task, action, result",
		"evidence":  "Prepare three short stories from your projects, told with \"I\"",
		"impact":    "End every story with one measurable result",
		"accuracy":  fmt.Sprintf("Core %s concepts, explained out loud", strings.ToLower(iv.Role)),
	}
	for _, k := range ranked[:2] {
		if skills[k] >= 60 {
			r.Strengths = append(r.Strengths, strength[k])
		}
	}
	for i := len(ranked) - 1; i >= 2; i-- {
		if k := ranked[i]; skills[k] < 80 {
			r.WeakSpots = append(r.WeakSpots, weakness[k])
			r.PracticeNext = append(r.PracticeNext, practice[k])
		}
	}

	// Name the best answer and add the tips from the weakest answers, so the
	// lists point at real moments of this interview.
	best, worst := iv.Turns[0], iv.Turns[0]
	for _, t := range iv.Turns {
		if t.Score != nil && *t.Score > *best.Score {
			best = t
		}
		if t.Score != nil && *t.Score < *worst.Score {
			worst = t
		}
	}
	r.Strengths = append(r.Strengths, fmt.Sprintf("Best answer: “%s” (%d)", best.Title, *best.Score))
	if worst.Advice != "" {
		r.PracticeNext = append(r.PracticeNext, fmt.Sprintf("Redo “%s”: %s", worst.Title, lowerFirst(worst.Advice)))
	}
	r.Strengths = firstN(r.Strengths, 3, "You answered every question")
	r.WeakSpots = firstN(r.WeakSpots, 3, "Keep answers under two minutes")
	r.PracticeNext = firstN(r.PracticeNext, 3, "Practice the same interview on Hard")

	r.Summary = fmt.Sprintf("Your strongest area is %s and your best answer was “%s”.",
		map[string]string{"structure": "structure", "evidence": "evidence", "impact": "showing results", "accuracy": "accuracy"}[ranked[0]], best.Title)
	if worst.Advice != "" && worst.Title != best.Title {
		r.Summary += fmt.Sprintf(" To score higher, start with “%s”: %s", worst.Title, lowerFirst(worst.Advice))
	}
	return r
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func firstN(list []string, n int, filler string) []string {
	if len(list) == 0 {
		list = []string{filler}
	}
	return list[:min(n, len(list))]
}

// sampleInterview is the demo report shown to visitors.
func sampleInterview() map[string]any {
	sc := func(n int) *int { return &n }
	pt := func(s, e, i, a int) *Parts { return &Parts{s, e, i, a} }
	turns := []Turn{
		{Text: "Tell me about yourself.", Title: "Tell me about yourself", Kind: "behavioral", Main: 1, Score: sc(82), Parts: pt(22, 20, 19, 21),
			Reason: "clear and short, with your studies, your main project and the job you want. A strong opening.",
			Advice: "You finished with “…and I like frontend”. Say which job you want: “I'm applying for a junior frontend role because…”."},
		{Text: "Tell me about a project you are proud of.", Title: "A project you are proud of", Kind: "behavioral", Main: 2, Score: sc(64), Parts: pt(18, 12, 14, 20),
			Reason: "good description of the project, but your own role was not clear.",
			Advice: "You said “we made the site and we fixed the design”. Say \"I did…\": name two things you built yourself."},
		{Text: "A page in your app is slow. How would you find out what is causing it?", Title: "Finding a performance problem", Kind: "technical", Main: 3, Score: sc(78), Parts: pt(21, 22, 12, 23),
			Reason: "you named the tool and the cause. The result was missing.",
			Advice: "You stopped at “…so I added lazy loading”. Add how much faster the page loaded after the fix."},
		{Text: "What is the difference between state and props in React?", Title: "React state and props", Kind: "technical", Main: 4, Score: sc(58), Parts: pt(17, 15, 14, 12),
			Reason: "the idea is close, but props are read-only; state belongs to the component.",
			Advice: "You said “props can be changed by the component”. Say instead: props come from the parent and are read-only; state belongs to the component."},
		{Text: "Tell me about a time you received critical feedback.", Title: "Working with feedback", Kind: "behavioral", Main: 5, Score: sc(88), Parts: pt(23, 22, 21, 22),
			Reason: "honest and well structured, and you explained what you changed afterwards.",
			Advice: "You said “since then I split my pull requests”. Great — keep the whole story under two minutes."},
	}
	now := time.Now()
	return map[string]any{
		"id": "sample", "role": "Frontend developer", "level": "Junior", "type": "Mixed", "difficulty": "Medium",
		"status": "finished", "turns": turns, "planned": []any{}, "mainTotal": 5, "sample": true,
		"createdAt": now.Add(-24 * time.Minute), "finishedAt": now, "prevScore": 70,
		"report": Report{
			FinalScore: 74,
			Summary:    "You explain your projects with confidence and give concrete examples. To score higher, finish each answer with the result: in “Finding a performance problem” you stopped at “so I added lazy loading”.",
			Strengths:  []string{"Clear structure in stories", "Real examples from projects", "Best answer: “Working with feedback” (88)"},
			WeakSpots:  []string{"Results are missing or vague", "Your own role in team projects", "“State” and “props” mixed up"},
			PracticeNext: []string{"End every story with one measurable result", "React basics: state vs props",
				"Redo “A project you are proud of”: name two things you built yourself"},
			Skills: map[string]int{"structure": 81, "evidence": 73, "impact": 64, "accuracy": 78},
		},
	}
}
