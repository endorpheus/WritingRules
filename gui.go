package main

import (
	"fmt"
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ─── Palette ──────────────────────────────────────────────────────────────────

var (
	gBG      = color.RGBA{13, 17, 23, 255}
	gSurface = color.RGBA{22, 27, 34, 255}
	gBorder  = color.RGBA{48, 54, 61, 255}
	gText    = color.RGBA{201, 209, 217, 255}
	gMuted   = color.RGBA{139, 148, 158, 255}
	gGold    = color.RGBA{255, 215, 0, 255}
	gBlue    = color.RGBA{88, 166, 255, 255}
	gGreen   = color.RGBA{63, 185, 80, 255}
	gRed     = color.RGBA{248, 81, 73, 255}
	gOrange  = color.RGBA{210, 153, 34, 255}
	gHover   = color.RGBA{31, 47, 70, 255}
	gSel     = color.RGBA{31, 111, 235, 60}
)

// ─── Custom dark theme ────────────────────────────────────────────────────────

type wrTheme struct{}

func (wrTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return gBG
	case theme.ColorNameForeground:
		return gText
	case theme.ColorNamePrimary:
		return gBlue
	case theme.ColorNameFocus:
		return gBlue
	case theme.ColorNameHover:
		return gHover
	case theme.ColorNameInputBackground:
		return gSurface
	case theme.ColorNameButton:
		return gSurface
	case theme.ColorNameDisabledButton:
		return gBG
	case theme.ColorNameDisabled:
		return gMuted
	case theme.ColorNameSeparator:
		return gBorder
	case theme.ColorNameScrollBar:
		return gBorder
	case theme.ColorNameSelection:
		return gSel
	case theme.ColorNameHeaderBackground:
		return gSurface
	case theme.ColorNameMenuBackground:
		return gSurface
	case theme.ColorNameOverlayBackground:
		return color.RGBA{22, 27, 34, 230}
	}
	return theme.DefaultTheme().Color(n, 1) // 1 = dark variant
}

func (wrTheme) Font(s fyne.TextStyle) fyne.Resource  { return theme.DefaultTheme().Font(s) }
func (wrTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }
func (wrTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText:
		return 14
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 10
	}
	return theme.DefaultTheme().Size(n)
}

// ─── GUI state ────────────────────────────────────────────────────────────────

type GUI struct {
	fyneApp fyne.App
	win     fyne.Window
	db      *DB

	// quiz
	questions []Question
	qIdx      int
	selected  int
	results   []AnswerRecord
	isExam    bool
	tierIdx   int
	elapsed   int
	quizStart time.Time
	category  string

	// timer goroutine
	timerMu   sync.Mutex
	timerStop chan struct{}
	timerLabel *widget.Label

	// cached stats
	stats StatsData

	// rules browser
	rulesCategory string
	rulesInCat    []Rule
	rulesIdx      int
	currentRule   Rule
	ruleExIdx     int
	ruleEval      EvalResult
}

func RunGUI(db *DB) {
	a := app.NewWithID("com.writerules.gui")
	a.Settings().SetTheme(&wrTheme{})

	w := a.NewWindow("Writing Rules")
	w.Resize(fyne.NewSize(880, 660))
	w.CenterOnScreen()
	w.SetFixedSize(false)

	g := &GUI{fyneApp: a, win: w, db: db}
	g.reloadStats()

	w.SetContent(g.screenMain())
	w.ShowAndRun()
}

// ─── Navigation ───────────────────────────────────────────────────────────────

func (g *GUI) go_(screen fyne.CanvasObject) {
	g.win.SetContent(screen)
}

func (g *GUI) reloadStats() {
	if g.db != nil {
		g.stats, _ = g.db.LoadStats()
	}
}

// ─── Canvas / widget helpers ──────────────────────────────────────────────────

func ct(text string, col color.Color, size float32, bold bool) *canvas.Text {
	t := canvas.NewText(text, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	t.Alignment = fyne.TextAlignCenter
	return t
}

func scoreColor(p float64) color.Color {
	switch {
	case p >= 90:
		return gGreen
	case p >= 70:
		return gBlue
	case p >= 50:
		return gOrange
	default:
		return gRed
	}
}

// flatBtn creates a button styled as a menu/list item (no heavy border).
func flatBtn(label string, fn func()) *widget.Button {
	b := widget.NewButton(label, fn)
	b.Importance = widget.LowImportance
	b.Alignment = widget.ButtonAlignLeading
	return b
}

// primaryBtn creates a prominent action button.
func primaryBtn(label string, fn func()) *widget.Button {
	b := widget.NewButton(label, fn)
	b.Importance = widget.HighImportance
	return b
}

func backBtn(fn func()) *widget.Button {
	return widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), fn)
}

func sep() *widget.Separator { return widget.NewSeparator() }

// titled wraps content with a centered gold title and separator.
func titled(title string, content fyne.CanvasObject) fyne.CanvasObject {
	hdr := container.NewVBox(
		container.NewCenter(ct(title, gGold, 24, true)),
		sep(),
	)
	return container.NewBorder(hdr, nil, nil, nil, content)
}

// card wraps content in a padded box with a subtle background rectangle.
func card(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(gSurface)
	bg.CornerRadius = 8
	bg.StrokeColor = gBorder
	bg.StrokeWidth = 1
	return container.NewStack(bg, container.NewPadded(content))
}

// ─── Main Menu ────────────────────────────────────────────────────────────────

func (g *GUI) screenMain() fyne.CanvasObject {
	g.reloadStats()

	logo := ct("W R I T I N G   R U L E S", gGold, 30, true)
	sub := ct("Master the Art of Written English", gBlue, 14, false)

	var statsStr string
	if g.stats.TotalSessions == 0 {
		statsStr = "No sessions yet — start practicing!"
	} else {
		streakStr := fmt.Sprintf("%d days", g.stats.Streak)
		if g.stats.Streak == 0 {
			streakStr = "none"
		}
		statsStr = fmt.Sprintf("🔥  Streak: %s   ·   %d answered   ·   %.0f%% accuracy",
			streakStr, g.stats.TotalAnswered, g.stats.OverallPct)
	}
	statsLabel := ct(statsStr, gMuted, 12, false)

	type entry struct {
		icon  fyne.Resource
		label string
		fn    func()
	}
	entries := []entry{
		{theme.MediaPlayIcon(), "  Practice Mode", func() { g.go_(g.screenCategory()) }},
		{theme.DocumentPrintIcon(), "  Take an Exam", func() { g.go_(g.screenExamConfig()) }},
		{theme.InfoIcon(), "  View Progress", func() { g.go_(g.screenStats()) }},
		{theme.ListIcon(), "  Browse Rules", func() { g.go_(g.screenRulesMenu()) }},
		{theme.LogoutIcon(), "  Quit", func() { g.fyneApp.Quit() }},
	}

	var btns []fyne.CanvasObject
	for _, e := range entries {
		e := e
		b := widget.NewButtonWithIcon(e.label, e.icon, e.fn)
		b.Importance = widget.LowImportance
		b.Alignment = widget.ButtonAlignLeading
		btns = append(btns, b)
	}

	menu := card(container.NewVBox(btns...))

	hdr := container.NewVBox(
		container.NewCenter(logo),
		container.NewCenter(sub),
	)
	ftr := container.NewVBox(sep(), container.NewCenter(statsLabel))

	return container.NewBorder(
		container.NewPadded(hdr),
		container.NewPadded(ftr),
		nil, nil,
		container.NewCenter(container.NewVBox(
			layout.NewSpacer(),
			container.NewPadded(menu),
			layout.NewSpacer(),
		)),
	)
}

// ─── Category Select ──────────────────────────────────────────────────────────

func (g *GUI) screenCategory() fyne.CanvasObject {
	type entry struct{ id, label, desc string }
	cats := []entry{
		{"punctuation", "Punctuation", "Commas, apostrophes, colons, dashes"},
		{"grammar", "Grammar", "Agreement, tense, pronouns, voice"},
		{"spelling", "Spelling", "Homophones, double letters, common errors"},
		{"structure", "Sentence Structure", "Fragments, run-ons, modifiers, parallels"},
		{"practices", "Writing Best Practices", "Clarity, concision, tone, and style"},
		{"mixed", "Mixed — All Topics", "Random selection from every category"},
	}

	var rows []fyne.CanvasObject
	for _, c := range cats {
		c := c
		btn := flatBtn("  "+c.label, func() {
			cat := c.id
			if cat == "mixed" {
				cat = ""
			}
			g.startGUIQuiz(cat, 0, 3, false)
		})
		desc := widget.NewLabel(c.desc)
		desc.TextStyle = fyne.TextStyle{Italic: true}

		row := container.NewBorder(nil, nil, nil, container.NewPadded(desc), btn)
		rows = append(rows, row, sep())
	}

	back := backBtn(func() { g.go_(g.screenMain()) })

	content := container.NewVBox(rows...)
	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct("Choose a Topic", gGold, 22, true)),
			sep(),
		),
		container.NewPadded(container.NewCenter(back)),
		nil, nil,
		container.NewPadded(content),
	)
}

// ─── Exam Config ──────────────────────────────────────────────────────────────

func (g *GUI) screenExamConfig() fyne.CanvasObject {
	sub := ct("No hints during exam  ·  Results revealed at the end", gMuted, 12, false)

	var rows []fyne.CanvasObject
	for i, tier := range examTiers {
		i, tier := i, tier
		btn := flatBtn("  "+tier.Label, func() {
			g.tierIdx = i
			g.startGUIQuiz("", tier.Count, tier.Difficulty, true)
		})
		rows = append(rows, btn, sep())
	}

	back := backBtn(func() { g.go_(g.screenMain()) })

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct("Select Exam Format", gGold, 22, true)),
			container.NewCenter(sub),
			sep(),
		),
		container.NewPadded(container.NewCenter(back)),
		nil, nil,
		container.NewPadded(container.NewVBox(rows...)),
	)
}

// ─── Quiz ─────────────────────────────────────────────────────────────────────

func (g *GUI) startGUIQuiz(category string, count, difficulty int, isExam bool) {
	g.stopTimer()
	g.questions = GetQuestions(category, difficulty, count, true)
	g.category = category
	g.qIdx = 0
	g.selected = -1
	g.results = nil
	g.isExam = isExam
	g.elapsed = 0
	g.quizStart = time.Now()

	g.go_(g.buildQuizScreen())

	if isExam {
		stop := make(chan struct{})
		g.timerMu.Lock()
		g.timerStop = stop
		g.timerMu.Unlock()
		go g.runTimer(stop)
	}
}

func (g *GUI) runTimer(stop chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			g.elapsed++
			limit := examTiers[g.tierIdx].TimeSec
			rem := limit - g.elapsed
			if rem < 0 {
				rem = 0
			}
			if g.timerLabel != nil {
				g.timerLabel.SetText(fmt.Sprintf("⏱  %d:%02d", rem/60, rem%60))
			}
			if g.elapsed >= limit {
				g.guiFinish()
				return
			}
		}
	}
}

func (g *GUI) stopTimer() {
	g.timerMu.Lock()
	defer g.timerMu.Unlock()
	if g.timerStop != nil {
		close(g.timerStop)
		g.timerStop = nil
	}
}

func (g *GUI) buildQuizScreen() fyne.CanvasObject {
	if g.qIdx >= len(g.questions) {
		return g.screenResults()
	}

	q := g.questions[g.qIdx]
	total := len(g.questions)

	// ── header ──────────────────────────────────────────────────────────────
	catTag := ct(CategoryLabel(q.Category), gBlue, 12, true)
	qNum := widget.NewLabel(fmt.Sprintf("Question %d / %d", g.qIdx+1, total))
	qNum.Alignment = fyne.TextAlignTrailing

	var timerW fyne.CanvasObject = layout.NewSpacer()
	if g.isExam {
		g.timerLabel = widget.NewLabel(func() string {
			rem := examTiers[g.tierIdx].TimeSec - g.elapsed
			return fmt.Sprintf("⏱  %d:%02d", rem/60, rem%60)
		}())
		g.timerLabel.TextStyle = fyne.TextStyle{Bold: true}
		timerW = g.timerLabel
	}

	topBar := container.NewBorder(nil, nil, catTag, timerW, qNum)

	// ── progress ─────────────────────────────────────────────────────────────
	prog := widget.NewProgressBar()
	prog.Min = 0
	prog.Max = float64(total)
	prog.Value = float64(g.qIdx)

	// ── question ─────────────────────────────────────────────────────────────
	qLbl := widget.NewLabel(q.Text)
	qLbl.Wrapping = fyne.TextWrapWord
	qLbl.TextStyle = fyne.TextStyle{Bold: true}
	qCard := card(container.NewPadded(qLbl))

	// ── options ───────────────────────────────────────────────────────────────
	letters := []string{"A", "B", "C", "D"}
	opts := make([]string, 4)
	for i, ch := range q.Choices {
		opts[i] = fmt.Sprintf("[%s]   %s", letters[i], ch)
	}
	g.selected = -1

	radio := widget.NewRadioGroup(opts, func(s string) {
		for i, o := range opts {
			if s == o {
				g.selected = i
				return
			}
		}
		g.selected = -1
	})
	radio.Required = true

	// ── buttons ───────────────────────────────────────────────────────────────
	menuBtn := widget.NewButtonWithIcon("Menu", theme.HomeIcon(), func() {
		g.stopTimer()
		g.go_(g.screenMain())
	})
	menuBtn.Importance = widget.LowImportance

	confirmBtn := primaryBtn("Confirm Answer", func() {
		if g.selected < 0 {
			dialog.ShowInformation("No selection", "Please choose an answer before confirming.", g.win)
			return
		}
		g.guiConfirm(q, radio)
	})

	btns := container.NewBorder(nil, nil, menuBtn, confirmBtn, layout.NewSpacer())

	// ── layout ────────────────────────────────────────────────────────────────
	body := container.NewVBox(
		topBar,
		prog,
		sep(),
		container.NewPadded(qCard),
		container.NewPadded(radio),
	)

	return container.NewBorder(
		nil,
		container.NewPadded(btns),
		nil, nil,
		container.NewPadded(body),
	)
}

func (g *GUI) guiConfirm(q Question, radio *widget.RadioGroup) {
	correct := g.selected == q.Answer
	g.results = append(g.results, AnswerRecord{
		QuestionID: q.ID,
		Category:   q.Category,
		Correct:    correct,
		Selected:   g.selected,
		Answer:     q.Answer,
	})

	if g.isExam {
		// exam: no feedback, just advance
		g.guiAdvance()
		return
	}

	// ── practice feedback dialog ─────────────────────────────────────────────
	var banner *canvas.Text
	if correct {
		banner = ct("✓   Correct!", gGreen, 22, true)
	} else {
		banner = ct("✗   Incorrect", gRed, 22, true)
	}

	var wrongRow fyne.CanvasObject = layout.NewSpacer()
	if !correct {
		wl := widget.NewLabel("Correct answer:  " + q.Choices[q.Answer])
		wl.TextStyle = fyne.TextStyle{Bold: true}
		wrongRow = wl
	}

	expLbl := widget.NewLabel(q.Explanation)
	expLbl.Wrapping = fyne.TextWrapWord

	body := container.NewVBox(
		container.NewCenter(banner),
		sep(),
		wrongRow,
		sep(),
		expLbl,
	)

	dismissLabel := "Next Question  →"
	if g.qIdx+1 >= len(g.questions) {
		dismissLabel = "See Results  →"
	}

	d := dialog.NewCustom("Feedback", dismissLabel, container.NewPadded(body), g.win)
	d.SetOnClosed(func() { g.guiAdvance() })
	d.Resize(fyne.NewSize(540, 300))
	d.Show()
}

func (g *GUI) guiAdvance() {
	g.qIdx++
	g.selected = -1
	if g.qIdx >= len(g.questions) {
		g.stopTimer()
		g.guiFinish()
		return
	}
	g.go_(g.buildQuizScreen())
}

func (g *GUI) guiFinish() {
	correct := 0
	for _, r := range g.results {
		if r.Correct {
			correct++
		}
	}
	dur := int(time.Since(g.quizStart).Seconds())
	mode := "practice"
	if g.isExam {
		mode = "exam"
	}
	cat := g.category
	if cat == "" {
		cat = "mixed"
	}
	if g.db != nil {
		g.db.SaveSession(mode, cat, len(g.results), correct, dur, g.results)
	}
	g.reloadStats()
	g.go_(g.screenResults())
}

// ─── Results ──────────────────────────────────────────────────────────────────

func (g *GUI) screenResults() fyne.CanvasObject {
	correct := 0
	for _, r := range g.results {
		if r.Correct {
			correct++
		}
	}
	total := len(g.results)
	p := pct(correct, total)
	dur := int(time.Since(g.quizStart).Seconds())

	col := scoreColor(p)

	scoreBig := ct(fmt.Sprintf("%.0f%%", p), col, 56, true)
	detail := ct(fmt.Sprintf("%d / %d correct   ·   %s", correct, total, fmtDuration(dur)), gMuted, 13, false)

	var gradeMsg string
	switch {
	case p >= 90:
		gradeMsg = "Excellent!"
	case p >= 75:
		gradeMsg = "Good work!"
	case p >= 60:
		gradeMsg = "Keep practicing."
	default:
		gradeMsg = "Review the material and try again."
	}
	gradeLabel := ct(gradeMsg, col, 16, true)

	// ── per-category breakdown ────────────────────────────────────────────────
	catMap := map[string][2]int{}
	for _, r := range g.results {
		v := catMap[r.Category]
		v[0]++
		if r.Correct {
			v[1]++
		}
		catMap[r.Category] = v
	}
	var catRows []fyne.CanvasObject
	hdrLbl := widget.NewLabel("Category Breakdown")
	hdrLbl.TextStyle = fyne.TextStyle{Bold: true}
	catRows = append(catRows, hdrLbl, sep())
	for _, cat := range Categories {
		v, ok := catMap[cat.ID]
		if !ok {
			continue
		}
		cp := pct(v[1], v[0])
		scoreT := ct(fmt.Sprintf("%.0f%%", cp), scoreColor(cp), 13, true)
		row := container.NewBorder(nil, nil,
			widget.NewLabel(fmt.Sprintf("  %-28s %d/%d", cat.Label, v[1], v[0])),
			scoreT,
			layout.NewSpacer(),
		)
		catRows = append(catRows, row)
	}

	// ── missed questions ──────────────────────────────────────────────────────
	var missedRows []fyne.CanvasObject
	for i, r := range g.results {
		if r.Correct || i >= len(g.questions) {
			continue
		}
		q := g.questions[i]
		ql := widget.NewLabel(fmt.Sprintf("Q%-2d: %s", i+1, truncate(q.Text, 65)))
		ql.Wrapping = fyne.TextWrapWord
		al := widget.NewLabel("      ✓  " + q.Choices[q.Answer])
		al.TextStyle = fyne.TextStyle{Bold: true}
		missedRows = append(missedRows, ql, al, sep())
	}

	var sections []fyne.CanvasObject
	sections = append(sections,
		container.NewCenter(scoreBig),
		container.NewCenter(detail),
		container.NewCenter(gradeLabel),
		sep(),
		container.NewVBox(catRows...),
	)
	if len(missedRows) > 0 {
		ml := widget.NewLabel("Missed Questions")
		ml.TextStyle = fyne.TextStyle{Bold: true}
		sections = append(sections, sep(), ml, sep())
		sections = append(sections, missedRows...)
	}

	scroll := container.NewVScroll(container.NewPadded(container.NewVBox(sections...)))

	menuBtn := widget.NewButtonWithIcon("Main Menu", theme.HomeIcon(), func() {
		g.go_(g.screenMain())
	})
	retryBtn := primaryBtn("Retry", func() {
		cat := g.category
		count := 0
		diff := 3
		if g.isExam {
			count = examTiers[g.tierIdx].Count
			diff = examTiers[g.tierIdx].Difficulty
		}
		g.startGUIQuiz(cat, count, diff, g.isExam)
	})

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct("Session Results", gGold, 22, true)),
			sep(),
		),
		container.NewPadded(container.NewBorder(nil, nil, menuBtn, retryBtn, layout.NewSpacer())),
		nil, nil,
		scroll,
	)
}

// ─── Stats ────────────────────────────────────────────────────────────────────

func (g *GUI) screenStats() fyne.CanvasObject {
	g.reloadStats()
	s := g.stats

	summaryStr := fmt.Sprintf(
		"Sessions: %d   ·   Answered: %d   ·   Accuracy: %.0f%%   ·   Streak: %d days",
		s.TotalSessions, s.TotalAnswered, s.OverallPct, s.Streak,
	)
	summary := ct(summaryStr, gMuted, 12, false)

	// ── category table ────────────────────────────────────────────────────────
	catHdr := widget.NewLabel("Category Breakdown")
	catHdr.TextStyle = fyne.TextStyle{Bold: true}
	var catRows []fyne.CanvasObject
	catRows = append(catRows, catHdr, sep())

	if len(s.CategoryStats) == 0 {
		catRows = append(catRows, widget.NewLabel("  No data yet — complete a session to see breakdown."))
	} else {
		for _, cs := range s.CategoryStats {
			scoreT := ct(fmt.Sprintf("%.0f%%", cs.Pct), scoreColor(cs.Pct), 13, true)
			pb := widget.NewProgressBar()
			pb.Min, pb.Max = 0, 100
			pb.Value = cs.Pct
			row := container.NewBorder(nil, nil,
				widget.NewLabel(fmt.Sprintf("  %-28s %d/%d", CategoryLabel(cs.Category), cs.Correct, cs.Total)),
				scoreT,
				container.NewPadded(pb),
			)
			catRows = append(catRows, row)
		}
	}

	// ── recent sessions ───────────────────────────────────────────────────────
	sessHdr := widget.NewLabel("Recent Sessions")
	sessHdr.TextStyle = fyne.TextStyle{Bold: true}
	var sessRows []fyne.CanvasObject
	sessRows = append(sessRows, sessHdr, sep())

	if len(s.RecentSessions) == 0 {
		sessRows = append(sessRows, widget.NewLabel("  No sessions recorded yet."))
	} else {
		for _, r := range s.RecentSessions {
			cat := r.Category
			if cat == "" || cat == "mixed" {
				cat = "Mixed"
			} else {
				cat = CategoryLabel(cat)
			}
			p := pct(r.Correct, r.Total)
			scoreT := ct(fmt.Sprintf("%d/%d  %.0f%%", r.Correct, r.Total, p), scoreColor(p), 13, true)
			row := container.NewBorder(nil, nil,
				widget.NewLabel(fmt.Sprintf("  %-16s  %-10s  %-16s  %s",
					r.CreatedAt.Format("Jan 02  15:04"),
					r.Mode,
					truncate(cat, 16),
					fmtDuration(r.DurationSec),
				)),
				scoreT,
				layout.NewSpacer(),
			)
			sessRows = append(sessRows, row)
		}
	}

	sections := container.NewVBox(
		container.NewVBox(catRows...),
		sep(),
		container.NewVBox(sessRows...),
	)

	back := backBtn(func() { g.go_(g.screenMain()) })

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct("Your Progress", gGold, 22, true)),
			container.NewCenter(summary),
			sep(),
		),
		container.NewPadded(container.NewCenter(back)),
		nil, nil,
		container.NewVScroll(container.NewPadded(sections)),
	)
}

// ─── Rules: category menu ─────────────────────────────────────────────────────

func (g *GUI) screenRulesMenu() fyne.CanvasObject {
	type entry struct{ id, label, desc string }
	cats := []entry{
		{"punctuation", "Punctuation", "Oxford comma, apostrophes, semicolons, dashes…"},
		{"grammar", "Grammar", "Agreement, modifiers, pronouns, tense…"},
		{"spelling", "Spelling", "Homophones and commonly confused words"},
		{"structure", "Sentence Structure", "Fragments, run-ons, modifiers, parallel lists…"},
		{"practices", "Writing Best Practices", "Clarity, concision, tone, specificity…"},
	}

	var rows []fyne.CanvasObject
	for _, c := range cats {
		c := c
		btn := flatBtn("  "+c.label, func() {
			g.rulesCategory = c.id
			g.rulesInCat = GetRulesForCategory(c.id)
			g.rulesIdx = 0
			g.go_(g.screenRulesList())
		})
		desc := widget.NewLabel(c.desc)
		desc.TextStyle = fyne.TextStyle{Italic: true}
		row := container.NewBorder(nil, nil, nil, container.NewPadded(desc), btn)
		rows = append(rows, row, sep())
	}

	back := backBtn(func() { g.go_(g.screenMain()) })

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct("Browse Rules", gGold, 22, true)),
			sep(),
		),
		container.NewPadded(container.NewCenter(back)),
		nil, nil,
		container.NewPadded(container.NewVBox(rows...)),
	)
}

// ─── Rules: list ──────────────────────────────────────────────────────────────

func (g *GUI) screenRulesList() fyne.CanvasObject {
	var rows []fyne.CanvasObject
	for i, r := range g.rulesInCat {
		r, i := r, i
		name := r.Name
		summary := r.Summary
		btn := flatBtn("  "+name, func() {
			g.rulesIdx = i
			g.currentRule = r
			g.ruleExIdx = 0
			g.go_(g.screenRuleDetail())
		})
		sumLbl := widget.NewLabel(summary)
		sumLbl.TextStyle = fyne.TextStyle{Italic: true}
		sumLbl.Wrapping = fyne.TextWrapWord
		rows = append(rows, btn, container.NewPadded(sumLbl), sep())
	}

	back := backBtn(func() { g.go_(g.screenRulesMenu()) })

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct(CategoryLabel(g.rulesCategory)+" Rules", gGold, 22, true)),
			sep(),
		),
		container.NewPadded(container.NewCenter(back)),
		nil, nil,
		container.NewVScroll(container.NewPadded(container.NewVBox(rows...))),
	)
}

// ─── Rules: detail ────────────────────────────────────────────────────────────

func (g *GUI) screenRuleDetail() fyne.CanvasObject {
	r := g.currentRule

	nameT := ct(r.Name, gGold, 20, true)
	catT := ct(CategoryLabel(r.Category), gBlue, 12, true)
	summaryLbl := widget.NewLabel(r.Summary)
	summaryLbl.Wrapping = fyne.TextWrapWord
	summaryLbl.TextStyle = fyne.TextStyle{Bold: true}

	expHdr := widget.NewLabel("Explanation")
	expHdr.TextStyle = fyne.TextStyle{Bold: true}
	expLbl := widget.NewLabel(r.Explanation)
	expLbl.Wrapping = fyne.TextWrapWord

	sections := []fyne.CanvasObject{
		container.NewCenter(nameT),
		container.NewCenter(catT),
		sep(),
		summaryLbl,
		sep(),
		expHdr,
		expLbl,
	}

	if len(r.Examples) > 0 {
		hdr := widget.NewLabel("Examples")
		hdr.TextStyle = fyne.TextStyle{Bold: true}
		sections = append(sections, sep(), hdr)
		for _, ex := range r.Examples {
			col := gGreen
			prefix := "✓  "
			if !ex.IsGood {
				col = gRed
				prefix = "✗  "
			}
			exT := ct(prefix+ex.Text, col, 13, false)
			exT.Alignment = fyne.TextAlignLeading
			sections = append(sections, exT)
			if ex.Note != "" {
				nl := widget.NewLabel("   "+ex.Note)
				nl.TextStyle = fyne.TextStyle{Italic: true}
				sections = append(sections, nl)
			}
		}
	}

	if len(r.Tips) > 0 {
		hdr := widget.NewLabel("Tips")
		hdr.TextStyle = fyne.TextStyle{Bold: true}
		sections = append(sections, sep(), hdr)
		for _, t := range r.Tips {
			tl := widget.NewLabel("• " + t)
			tl.Wrapping = fyne.TextWrapWord
			sections = append(sections, tl)
		}
	}

	scroll := container.NewVScroll(container.NewPadded(container.NewVBox(sections...)))

	back := backBtn(func() { g.go_(g.screenRulesList()) })

	var practiceBtn fyne.CanvasObject = layout.NewSpacer()
	if len(r.Exercises) > 0 {
		practiceBtn = primaryBtn(fmt.Sprintf("Practice (%d exercises)", len(r.Exercises)), func() {
			g.ruleExIdx = 0
			g.go_(g.screenRulePractice())
		})
	}

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct("Rule Detail", gGold, 22, true)),
			sep(),
		),
		container.NewPadded(container.NewBorder(nil, nil, back, practiceBtn, layout.NewSpacer())),
		nil, nil,
		scroll,
	)
}

// ─── Rules: practice ─────────────────────────────────────────────────────────

func (g *GUI) screenRulePractice() fyne.CanvasObject {
	ex := g.currentRule.Exercises[g.ruleExIdx]
	total := len(g.currentRule.Exercises)

	titleStr := fmt.Sprintf("Practice — %s  (%d/%d)", g.currentRule.Name, g.ruleExIdx+1, total)

	instrLbl := widget.NewLabel(ex.Instruction)
	instrLbl.Wrapping = fyne.TextWrapWord
	instrLbl.TextStyle = fyne.TextStyle{Bold: true}

	var promptRow fyne.CanvasObject = layout.NewSpacer()
	if ex.Prompt != "" {
		pl := widget.NewLabel("Original: " + ex.Prompt)
		pl.Wrapping = fyne.TextWrapWord
		pl.TextStyle = fyne.TextStyle{Italic: true}
		promptRow = pl
	}

	var hintRow fyne.CanvasObject = layout.NewSpacer()
	if ex.Hint != "" {
		hl := widget.NewLabel("Hint: " + ex.Hint)
		hl.TextStyle = fyne.TextStyle{Italic: true}
		hintRow = hl
	}

	input := widget.NewMultiLineEntry()
	input.SetPlaceHolder("Type your answer here…")
	if ex.Prompt != "" {
		input.SetText(ex.Prompt)
	}
	input.SetMinRowsVisible(6)
	input.Wrapping = fyne.TextWrapWord

	back := backBtn(func() { g.go_(g.screenRuleDetail()) })

	submitBtn := primaryBtn("Submit Answer", func() {
		g.ruleEval = evaluateInput(input.Text, ex)
		g.go_(g.screenRuleEval())
	})

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct(titleStr, gGold, 18, true)),
			sep(),
			instrLbl,
			promptRow,
			hintRow,
			sep(),
		),
		container.NewPadded(container.NewBorder(nil, nil, back, submitBtn, layout.NewSpacer())),
		nil, nil,
		container.NewPadded(input),
	)
}

// ─── Rules: evaluation ───────────────────────────────────────────────────────

func (g *GUI) screenRuleEval() fyne.CanvasObject {
	eval := g.ruleEval
	ex := g.currentRule.Exercises[g.ruleExIdx]
	total := len(g.currentRule.Exercises)

	scoreLabel := ScoreLabel(eval.Score)
	col := scoreColor(eval.Score * 100)
	scoreBig := ct(fmt.Sprintf("%.0f%%  —  %s", eval.Score*100, scoreLabel), col, 24, true)

	var checkRows []fyne.CanvasObject
	for _, cr := range eval.Results {
		c := gGreen
		prefix := "✓  "
		if !cr.Passed {
			c = gRed
			prefix = "✗  "
		}
		t := ct(prefix+cr.Msg, c, 13, false)
		t.Alignment = fyne.TextAlignLeading
		checkRows = append(checkRows, t)
	}

	sections := []fyne.CanvasObject{
		container.NewCenter(scoreBig),
		sep(),
		container.NewVBox(checkRows...),
	}

	if ex.ModelAnswer != "" {
		hdr := widget.NewLabel("Suggested Answer")
		hdr.TextStyle = fyne.TextStyle{Bold: true}
		ans := widget.NewLabel(ex.ModelAnswer)
		ans.Wrapping = fyne.TextWrapWord
		ans.TextStyle = fyne.TextStyle{Italic: true}
		sections = append(sections, sep(), hdr, ans)
	}

	scroll := container.NewVScroll(container.NewPadded(container.NewVBox(sections...)))

	retryBtn := widget.NewButtonWithIcon("Retry", theme.ViewRefreshIcon(), func() {
		g.go_(g.screenRulePractice())
	})
	retryBtn.Importance = widget.LowImportance

	var nextBtn fyne.CanvasObject = layout.NewSpacer()
	hasNext := g.ruleExIdx+1 < total
	if hasNext {
		nextBtn = primaryBtn("Next Exercise", func() {
			g.ruleExIdx++
			g.go_(g.screenRulePractice())
		})
	}

	backBtn2 := backBtn(func() { g.go_(g.screenRuleDetail()) })

	return container.NewBorder(
		container.NewVBox(
			container.NewCenter(ct(fmt.Sprintf("Result — %s  (%d/%d)", g.currentRule.Name, g.ruleExIdx+1, total), gGold, 18, true)),
			sep(),
		),
		container.NewPadded(container.NewBorder(nil, nil, backBtn2,
			container.NewHBox(retryBtn, nextBtn),
			layout.NewSpacer(),
		)),
		nil, nil,
		scroll,
	)
}
