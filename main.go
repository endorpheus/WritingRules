package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ─── State enum ────────────────────────────────────────────────────────────────

type viewState int

const (
	viewMain viewState = iota
	viewCategory
	viewExamConfig
	viewQuiz
	viewStats
	viewRulesMenu
	viewRulesList
	viewRuleDetail
	viewRulePractice
	viewRuleEval
)

type quizPhase int

const (
	phaseQuestion quizPhase = iota // waiting for selection + confirm
	phaseFeedback                  // practice: showing explanation
	phaseDone                      // all questions answered
)

// ─── Exam difficulty tiers ────────────────────────────────────────────────────

type ExamTier struct {
	Label      string
	Count      int
	TimeSec    int
	Difficulty int
}

var examTiers = []ExamTier{
	{"Quick Quiz    — 10 questions, 8 min, easy/medium", 10, 480, 2},
	{"Standard Exam — 25 questions, 18 min, all levels", 25, 1080, 3},
	{"Gauntlet      — 50 questions, 30 min, all levels", 50, 1800, 3},
}

// ─── Messages ─────────────────────────────────────────────────────────────────

type tickMsg time.Time
type statsLoadedMsg StatsData
type dbErrMsg error

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// ─── Model ────────────────────────────────────────────────────────────────────

type Model struct {
	view   viewState
	width  int
	height int

	// menus
	cursor int

	// quiz state
	questions  []Question
	qIdx       int
	selected   int // -1 = nothing chosen
	phase      quizPhase
	results    []AnswerRecord
	isExam     bool
	tierIdx    int
	elapsed    int // seconds (exam timer)
	quizStart  time.Time
	category   string // "" = mixed

	// progress bar widget
	prog progress.Model

	// stats
	stats    StatsData
	statsLoaded bool

	// rules browser
	rulesCat    string   // selected category for rules list
	rulesInCat  []Rule
	rulesCursor int
	currentRule Rule
	ruleExIdx   int      // which exercise we're on
	ruleVP      viewport.Model
	practiceTA  textarea.Model
	ruleEval    EvalResult

	// db
	db    *DB
	dbErr error
}

func NewModel(db *DB) Model {
	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(40),
		progress.WithoutPercentage(),
	)
	return Model{
		view:     viewMain,
		selected: -1,
		db:       db,
		prog:     p,
	}
}

// ─── Bubble Tea interface ─────────────────────────────────────────────────────

func (m Model) Init() tea.Cmd {
	return m.loadStats()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.prog.Width = max(20, m.width-20)
		return m, nil

	case statsLoadedMsg:
		m.stats = StatsData(msg)
		m.statsLoaded = true
		return m, nil

	case dbErrMsg:
		m.dbErr = error(msg)
		return m, nil

	case tickMsg:
		if m.isExam && m.phase == phaseQuestion {
			m.elapsed++
			limit := examTiers[m.tierIdx].TimeSec
			if m.elapsed >= limit {
				return m.finishQuiz()
			}
			return m, tickCmd()
		}
		return m, nil

	case tea.KeyMsg:
		// global quit
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// textarea captures most keys when active
		if m.view == viewRulePractice {
			return m.updateRulePractice(msg)
		}
		switch m.view {
		case viewMain:
			return m.updateMain(msg)
		case viewCategory:
			return m.updateCategory(msg)
		case viewExamConfig:
			return m.updateExamConfig(msg)
		case viewQuiz:
			return m.updateQuiz(msg)
		case viewStats:
			return m.updateStats(msg)
		case viewRulesMenu:
			return m.updateRulesMenu(msg)
		case viewRulesList:
			return m.updateRulesList(msg)
		case viewRuleDetail:
			return m.updateRuleDetail(msg)
		case viewRuleEval:
			return m.updateRuleEval(msg)
		}
	}
	// pass non-key events to viewport when browsing rule detail
	if m.view == viewRuleDetail {
		var cmd tea.Cmd
		m.ruleVP, cmd = m.ruleVP.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}
	switch m.view {
	case viewMain:
		return m.viewMain()
	case viewCategory:
		return m.viewCategory()
	case viewExamConfig:
		return m.viewExamConfig()
	case viewQuiz:
		return m.viewQuiz()
	case viewStats:
		return m.viewStats()
	case viewRulesMenu:
		return m.viewRulesMenu()
	case viewRulesList:
		return m.viewRulesList()
	case viewRuleDetail:
		return m.viewRuleDetail()
	case viewRulePractice:
		return m.viewRulePractice()
	case viewRuleEval:
		return m.viewRuleEval()
	}
	return ""
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (m Model) loadStats() tea.Cmd {
	return func() tea.Msg {
		if m.db == nil {
			return statsLoadedMsg{}
		}
		s, err := m.db.LoadStats()
		if err != nil {
			return dbErrMsg(err)
		}
		return statsLoadedMsg(s)
	}
}

func (m *Model) startQuiz(category string, count, difficulty int, isExam bool) {
	m.questions = GetQuestions(category, difficulty, count, true)
	m.category = category
	m.qIdx = 0
	m.selected = -1
	m.phase = phaseQuestion
	m.results = nil
	m.isExam = isExam
	m.elapsed = 0
	m.quizStart = time.Now()
	m.view = viewQuiz
}

func (m Model) finishQuiz() (Model, tea.Cmd) {
	m.phase = phaseDone
	// save to db
	correct := 0
	for _, r := range m.results {
		if r.Correct {
			correct++
		}
	}
	dur := int(time.Since(m.quizStart).Seconds())
	mode := "practice"
	if m.isExam {
		mode = "exam"
	}
	cat := m.category
	if cat == "" {
		cat = "mixed"
	}

	answers := m.results
	db := m.db
	cmd := func() tea.Msg {
		if db != nil {
			db.SaveSession(mode, cat, len(answers), correct, dur, answers)
		}
		s, _ := db.LoadStats()
		return statsLoadedMsg(s)
	}
	return m, cmd
}

func (m Model) currentQ() Question {
	if m.qIdx < len(m.questions) {
		return m.questions[m.qIdx]
	}
	return Question{}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ─── Main Menu ────────────────────────────────────────────────────────────────

var mainMenuItems = []struct{ key, label string }{
	{"1", "Practice Mode"},
	{"2", "Take an Exam"},
	{"3", "View Progress"},
	{"4", "Browse Rules"},
	{"Q", "Quit"},
}

func (m Model) updateMain(msg tea.KeyMsg) (Model, tea.Cmd) {
	n := len(mainMenuItems)
	switch msg.String() {
	case "up", "k":
		m.cursor = (m.cursor - 1 + n) % n
	case "down", "j":
		m.cursor = (m.cursor + 1) % n
	case "1":
		m.cursor = 0
		return m.activateMain()
	case "2":
		m.cursor = 1
		return m.activateMain()
	case "3":
		m.cursor = 2
		return m.activateMain()
	case "4":
		m.cursor = 3
		return m.activateMain()
	case "q", "Q":
		return m, tea.Quit
	case "enter", " ":
		return m.activateMain()
	}
	return m, nil
}

func (m Model) activateMain() (Model, tea.Cmd) {
	switch m.cursor {
	case 0:
		m.view = viewCategory
		m.cursor = 0
	case 1:
		m.view = viewExamConfig
		m.cursor = 0
	case 2:
		m.view = viewStats
	case 3:
		m.view = viewRulesMenu
		m.cursor = 0
	case 4:
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewMain() string {
	logo := titleStyle.Render(`
  ██╗    ██╗██████╗ ██╗████████╗██╗███╗   ██╗ ██████╗
  ██║    ██║██╔══██╗██║╚══██╔══╝██║████╗  ██║██╔════╝
  ██║ █╗ ██║██████╔╝██║   ██║   ██║██╔██╗ ██║██║  ███╗
  ██║███╗██║██╔══██╗██║   ██║   ██║██║╚██╗██║██║   ██║
  ╚███╔███╔╝██║  ██║██║   ██║   ██║██║ ╚████║╚██████╔╝
   ╚══╝╚══╝ ╚═╝  ╚═╝╚═╝   ╚═╝   ╚═╝╚═╝  ╚═══╝ ╚═════╝`)

	tagline := subtitleStyle.Render("R U L E S")
	sub := mutedStyle.Render("Master the Art of Written English")

	// menu items
	var rows []string
	for i, item := range mainMenuItems {
		if i == m.cursor {
			rows = append(rows, menuItemArrow.Render(" ▶ ")+menuItemActiveStyle.Render(fmt.Sprintf("[%s]  %s", item.key, item.label)))
		} else {
			rows = append(rows, menuItemStyle.Render(fmt.Sprintf("   [%s]  %s", item.key, item.label)))
		}
	}
	menuBox := menuBoxStyle.Render(strings.Join(rows, "\n"))

	// stats bar
	var statsLine string
	if m.statsLoaded {
		streak := fmt.Sprintf("🔥 %d day streak", m.stats.Streak)
		if m.stats.Streak == 1 {
			streak = "🔥 1 day streak"
		}
		if m.stats.Streak == 0 {
			streak = "No streak yet"
		}
		statsLine = mutedStyle.Render(fmt.Sprintf("%s  ·  %d answered  ·  %.0f%% accuracy",
			streak, m.stats.TotalAnswered, m.stats.OverallPct))
	} else {
		statsLine = mutedStyle.Render("Loading stats…")
	}

	hint := hintStyle.Render("↑↓ navigate · enter select · ctrl+c quit")

	content := lipgloss.JoinVertical(lipgloss.Center,
		logo,
		tagline,
		sub,
		"",
		menuBox,
		"",
		statsLine,
		"",
		hint,
	)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Category Select ──────────────────────────────────────────────────────────

var categoryItems = []struct{ id, label, desc string }{
	{"punctuation", "Punctuation", "Commas, apostrophes, colons, dashes…"},
	{"grammar", "Grammar", "Agreement, tense, pronouns, voice…"},
	{"spelling", "Spelling", "Homophones, double letters, common errors…"},
	{"structure", "Sentence Structure", "Fragments, run-ons, modifiers, parallels…"},
	{"practices", "Writing Best Practices", "Clarity, concision, tone, and style…"},
	{"mixed", "Mixed — All Topics", "A random selection from every category"},
}

func (m Model) updateCategory(msg tea.KeyMsg) (Model, tea.Cmd) {
	n := len(categoryItems)
	switch msg.String() {
	case "up", "k":
		m.cursor = (m.cursor - 1 + n) % n
	case "down", "j":
		m.cursor = (m.cursor + 1) % n
	case "1", "2", "3", "4", "5", "6":
		idx := int(msg.String()[0]-'1')
		if idx < n {
			m.cursor = idx
			return m.activateCategory()
		}
	case "enter", " ":
		return m.activateCategory()
	case "esc", "q":
		m.view = viewMain
		m.cursor = 0
	}
	return m, nil
}

func (m Model) activateCategory() (Model, tea.Cmd) {
	item := categoryItems[m.cursor]
	cat := item.id
	if cat == "mixed" {
		cat = ""
	}
	m.startQuiz(cat, 0, 3, false)
	return m, nil
}

func (m Model) viewCategory() string {
	title := subtitleStyle.Render("Choose a Topic")

	var rows []string
	for i, item := range categoryItems {
		num := fmt.Sprintf("[%d]", i+1)
		if i == m.cursor {
			line := menuItemArrow.Render(" ▶ ") +
				menuItemActiveStyle.Render(fmt.Sprintf("%s  %-28s", num, item.label)) +
				mutedStyle.Render("  "+item.desc)
			rows = append(rows, line)
		} else {
			line := menuItemStyle.Render(fmt.Sprintf("   %s  %-28s", num, item.label)) +
				lipgloss.NewStyle().Foreground(colBorder).Render("  "+item.desc)
			rows = append(rows, line)
		}
	}
	box := menuBoxStyle.Render(strings.Join(rows, "\n"))
	hint := hintStyle.Render("↑↓ or 1-6 to select · enter confirm · esc back")

	content := lipgloss.JoinVertical(lipgloss.Center,
		title,
		"",
		box,
		"",
		hint,
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Exam Config ──────────────────────────────────────────────────────────────

func (m Model) updateExamConfig(msg tea.KeyMsg) (Model, tea.Cmd) {
	n := len(examTiers)
	switch msg.String() {
	case "up", "k":
		m.cursor = (m.cursor - 1 + n) % n
	case "down", "j":
		m.cursor = (m.cursor + 1) % n
	case "1", "2", "3":
		idx := int(msg.String()[0] - '1')
		if idx < n {
			m.cursor = idx
			return m.activateExam()
		}
	case "enter", " ":
		return m.activateExam()
	case "esc", "q":
		m.view = viewMain
		m.cursor = 0
	}
	return m, nil
}

func (m Model) activateExam() (Model, tea.Cmd) {
	tier := examTiers[m.cursor]
	m.tierIdx = m.cursor
	m.startQuiz("", tier.Count, tier.Difficulty, true)
	return m, tickCmd()
}

func (m Model) viewExamConfig() string {
	title := subtitleStyle.Render("Select Exam Format")
	sub := mutedStyle.Render("No hints shown during exam · Results revealed at the end")

	var rows []string
	for i, tier := range examTiers {
		num := fmt.Sprintf("[%d]", i+1)
		if i == m.cursor {
			rows = append(rows, menuItemArrow.Render(" ▶ ")+menuItemActiveStyle.Render(fmt.Sprintf("%s  %s", num, tier.Label)))
		} else {
			rows = append(rows, menuItemStyle.Render(fmt.Sprintf("   %s  %s", num, tier.Label)))
		}
	}
	box := menuBoxStyle.Render(strings.Join(rows, "\n"))
	hint := hintStyle.Render("↑↓ or 1-3 to select · enter start · esc back")

	content := lipgloss.JoinVertical(lipgloss.Center,
		title,
		sub,
		"",
		box,
		"",
		hint,
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Quiz Screen ──────────────────────────────────────────────────────────────

func (m Model) updateQuiz(msg tea.KeyMsg) (Model, tea.Cmd) {
	if m.phase == phaseDone {
		switch msg.String() {
		case "m", "esc":
			m.view = viewMain
			m.cursor = 0
		case "r":
			// retry same category
			cat := m.category
			count := 0
			diff := 3
			if m.isExam {
				count = examTiers[m.tierIdx].Count
				diff = examTiers[m.tierIdx].Difficulty
			}
			m.startQuiz(cat, count, diff, m.isExam)
			if m.isExam {
				return m, tickCmd()
			}
		}
		return m, nil
	}

	if m.phase == phaseFeedback {
		switch msg.String() {
		case "enter", " ", "n":
			return m.advanceQuestion()
		case "esc":
			m.view = viewMain
			m.cursor = 0
		}
		return m, nil
	}

	// phaseQuestion
	switch msg.String() {
	case "1", "a", "A":
		m.selected = 0
	case "2", "b", "B":
		m.selected = 1
	case "3", "c", "C":
		m.selected = 2
	case "4", "d", "D":
		m.selected = 3
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		} else {
			m.selected = 3
		}
	case "down", "j":
		if m.selected < 3 {
			m.selected++
		} else {
			m.selected = 0
		}
	case "enter", " ":
		if m.selected < 0 {
			return m, nil // nothing selected yet
		}
		q := m.currentQ()
		correct := m.selected == q.Answer
		m.results = append(m.results, AnswerRecord{
			QuestionID: q.ID,
			Category:   q.Category,
			Correct:    correct,
			Selected:   m.selected,
			Answer:     q.Answer,
		})
		if m.isExam {
			return m.advanceQuestion()
		}
		m.phase = phaseFeedback
		return m, nil
	case "esc":
		m.view = viewMain
		m.cursor = 0
	}
	return m, nil
}

func (m Model) advanceQuestion() (Model, tea.Cmd) {
	m.qIdx++
	m.selected = -1
	m.phase = phaseQuestion
	if m.qIdx >= len(m.questions) {
		return m.finishQuiz()
	}
	return m, nil
}

func (m Model) viewQuiz() string {
	if m.phase == phaseDone {
		return m.viewResults()
	}

	q := m.currentQ()
	total := len(m.questions)
	done := m.qIdx

	// header line
	catLabel := catPillStyle.Render(CategoryLabel(q.Category))
	qNum := mutedStyle.Render(fmt.Sprintf("Question %d of %d", done+1, total))

	var timerStr string
	if m.isExam {
		rem := examTiers[m.tierIdx].TimeSec - m.elapsed
		if rem < 0 {
			rem = 0
		}
		ts := fmt.Sprintf("⏱ %d:%02d", rem/60, rem%60)
		switch {
		case rem > 120:
			timerStr = timerOkStyle.Render(ts)
		case rem > 30:
			timerStr = timerWarnStyle.Render(ts)
		default:
			timerStr = timerUrgStyle.Render(ts)
		}
	}

	headerParts := []string{catLabel, "  ", qNum}
	if timerStr != "" {
		headerParts = append(headerParts, "   ", timerStr)
	}
	header := lipgloss.JoinHorizontal(lipgloss.Left, headerParts...)

	// progress bar
	barWidth := min(m.width-10, 50)
	bar := progressBar(done, total, barWidth)
	barLine := progressLabelStyle.Render(fmt.Sprintf("%s  %d%%", bar, done*100/max(total,1)))

	// question box
	qWidth := min(m.width-6, 70)
	qBox := questionBoxStyle.Width(qWidth).Render(
		questionTextStyle.Render(q.Text),
	)

	// options
	letters := []string{"A", "B", "C", "D"}
	var opts []string
	for i, choice := range q.Choices {
		label := fmt.Sprintf("  [%s]  %s", letters[i], choice)

		var s lipgloss.Style
		if m.phase == phaseFeedback {
			switch {
			case i == q.Answer:
				s = optionCorrectStyle
			case i == m.selected && i != q.Answer:
				s = optionWrongStyle
			default:
				s = optionStyle
			}
		} else {
			if i == m.selected {
				s = optionSelectedStyle
			} else {
				s = optionStyle
			}
		}
		opts = append(opts, s.Width(qWidth).Render(label))
	}
	optionsBlock := strings.Join(opts, "\n")

	// feedback block (practice mode)
	var feedbackBlock string
	if m.phase == phaseFeedback {
		lastResult := m.results[len(m.results)-1]
		var banner string
		if lastResult.Correct {
			banner = correctBannerStyle.Render("✓  Correct!")
		} else {
			banner = wrongBannerStyle.Render("✗  Incorrect")
		}
		exp := explanationBoxStyle.Width(qWidth).Render(q.Explanation)
		feedbackBlock = lipgloss.JoinVertical(lipgloss.Left, "", banner, "", exp)
	}

	// hint bar
	var hint string
	switch m.phase {
	case phaseQuestion:
		if m.isExam {
			hint = hintStyle.Render("A-D / 1-4 to select  ·  enter confirm  ·  esc menu")
		} else {
			hint = hintStyle.Render("A-D / 1-4 / ↑↓ to select  ·  enter confirm  ·  esc menu")
		}
	case phaseFeedback:
		hint = hintStyle.Render("enter / n for next question  ·  esc menu")
	}

	var parts []string
	parts = append(parts, header, barLine, "", qBox, "", optionsBlock)
	if feedbackBlock != "" {
		parts = append(parts, feedbackBlock)
	}
	parts = append(parts, "", hint)

	content := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Results Screen ───────────────────────────────────────────────────────────

func (m Model) viewResults() string {
	correct := 0
	for _, r := range m.results {
		if r.Correct {
			correct++
		}
	}
	total := len(m.results)
	p := pct(correct, total)
	dur := int(time.Since(m.quizStart).Seconds())

	// score display
	scoreText := gradeColor(p).Render(fmt.Sprintf("%.0f%%", p))
	scoreLine := scoreBigStyle.Render(fmt.Sprintf("%d / %d correct  —  %s", correct, total, scoreText))

	var grade string
	switch {
	case p >= 90:
		grade = lipgloss.NewStyle().Foreground(colGreen).Bold(true).Render("Excellent!")
	case p >= 75:
		grade = lipgloss.NewStyle().Foreground(colBlue).Bold(true).Render("Good work!")
	case p >= 60:
		grade = lipgloss.NewStyle().Foreground(colOrange).Bold(true).Render("Keep practicing.")
	default:
		grade = lipgloss.NewStyle().Foreground(colRed).Bold(true).Render("Review the material and try again.")
	}

	timeLine := mutedStyle.Render(fmt.Sprintf("Time: %s", fmtDuration(dur)))

	// per-category breakdown
	catMap := map[string][2]int{}
	for _, r := range m.results {
		c := r.Category
		v := catMap[c]
		v[0]++
		if r.Correct {
			v[1]++
		}
		catMap[c] = v
	}
	var catLines []string
	catLines = append(catLines, statHeaderStyle.Render("Category Breakdown"))
	for _, cat := range Categories {
		v, ok := catMap[cat.ID]
		if !ok {
			continue
		}
		cp := pct(v[1], v[0])
		bar := progressBar(v[1], v[0], 12)
		catLines = append(catLines, fmt.Sprintf("  %-26s %s  %2d/%2d  %s",
			cat.Label, bar, v[1], v[0],
			gradeColor(cp).Render(fmt.Sprintf("%.0f%%", cp))))
	}

	// wrong answers review
	var wrongLines []string
	for i, r := range m.results {
		if r.Correct {
			continue
		}
		q := m.questions[i]
		wrongLines = append(wrongLines, lipgloss.NewStyle().Foreground(colRed).Render(fmt.Sprintf("  ✗ Q%-2d: %s", i+1, truncate(q.Text, 55))))
		wrongLines = append(wrongLines, lipgloss.NewStyle().Foreground(colGreen).Render(fmt.Sprintf("       ✓ %s", q.Choices[q.Answer])))
	}

	var sections []string
	sections = append(sections, subtitleStyle.Render("Session Results"))
	sections = append(sections, scoreLine)
	sections = append(sections, grade)
	sections = append(sections, timeLine)
	sections = append(sections, "")
	sections = append(sections, strings.Join(catLines, "\n"))
	if len(wrongLines) > 0 {
		sections = append(sections, "")
		sections = append(sections, statHeaderStyle.Render("Missed Questions"))
		sections = append(sections, strings.Join(wrongLines, "\n"))
	}
	sections = append(sections, "")
	sections = append(sections, hintStyle.Render("[R] retry  ·  [M] / esc → main menu"))

	box := menuBoxStyle.Width(min(m.width-4, 76)).Render(strings.Join(sections, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

// ─── Stats Screen ─────────────────────────────────────────────────────────────

func (m Model) updateStats(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "m":
		m.view = viewMain
		m.cursor = 0
	}
	return m, nil
}

func (m Model) viewStats() string {
	s := m.stats

	// summary
	overallColor := gradeColor(s.OverallPct)
	summary := fmt.Sprintf(
		"Sessions: %s  ·  Answered: %s  ·  Accuracy: %s  ·  Streak: %s",
		lipgloss.NewStyle().Foreground(colBlue).Bold(true).Render(fmt.Sprintf("%d", s.TotalSessions)),
		lipgloss.NewStyle().Foreground(colBlue).Bold(true).Render(fmt.Sprintf("%d", s.TotalAnswered)),
		overallColor.Render(fmt.Sprintf("%.0f%%", s.OverallPct)),
		lipgloss.NewStyle().Foreground(colGold).Bold(true).Render(fmt.Sprintf("%d days", s.Streak)),
	)

	// category table
	var catRows []string
	catRows = append(catRows, statHeaderStyle.Render(
		fmt.Sprintf("  %-26s  %6s  %6s  %6s  %s", "Category", "Asked", "Correct", "Score", "Bar")))
	for _, cs := range s.CategoryStats {
		bar := progressBar(cs.Correct, cs.Total, 15)
		catRows = append(catRows, fmt.Sprintf("  %-26s  %6d  %7d  %s  %s",
			CategoryLabel(cs.Category),
			cs.Total,
			cs.Correct,
			gradeColor(cs.Pct).Render(fmt.Sprintf("%5.0f%%", cs.Pct)),
			bar,
		))
	}
	if len(s.CategoryStats) == 0 {
		catRows = append(catRows, mutedStyle.Render("  No data yet — complete a practice or exam session."))
	}

	// recent sessions
	var sessionRows []string
	sessionRows = append(sessionRows, statHeaderStyle.Render(
		fmt.Sprintf("  %-18s  %-10s  %-14s  %8s  %6s", "Date", "Mode", "Category", "Score", "Time")))
	for _, r := range s.RecentSessions {
		cat := r.Category
		if cat == "" || cat == "mixed" {
			cat = "Mixed"
		} else {
			cat = CategoryLabel(cat)
		}
		p := pct(r.Correct, r.Total)
		sessionRows = append(sessionRows, fmt.Sprintf("  %-18s  %-10s  %-14s  %s  %6s",
			r.CreatedAt.Format("Jan 02  15:04"),
			r.Mode,
			truncate(cat, 14),
			gradeColor(p).Render(fmt.Sprintf("%2d/%-2d %3.0f%%", r.Correct, r.Total, p)),
			fmtDuration(r.DurationSec),
		))
	}
	if len(s.RecentSessions) == 0 {
		sessionRows = append(sessionRows, mutedStyle.Render("  No sessions recorded yet."))
	}

	var sections []string
	sections = append(sections, subtitleStyle.Render("Your Progress"))
	sections = append(sections, summary)
	sections = append(sections, "")
	sections = append(sections, strings.Join(catRows, "\n"))
	sections = append(sections, "")
	sections = append(sections, strings.Join(sessionRows, "\n"))
	sections = append(sections, "")
	sections = append(sections, hintStyle.Render("esc / q / m → main menu"))

	box := menuBoxStyle.Width(min(m.width-4, 80)).Render(strings.Join(sections, "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// ─── Rules: category menu ────────────────────────────────────────────────────

var rulesCategoryItems = []struct{ id, label, desc string }{
	{"punctuation", "Punctuation", "Oxford comma, apostrophes, semicolons, dashes…"},
	{"grammar", "Grammar", "Agreement, modifiers, pronouns, tense…"},
	{"spelling", "Spelling", "Homophones and commonly confused words"},
	{"structure", "Sentence Structure", "Fragments, run-ons, modifiers, parallel lists…"},
	{"practices", "Writing Best Practices", "Clarity, concision, tone, specificity…"},
}

func (m Model) updateRulesMenu(msg tea.KeyMsg) (Model, tea.Cmd) {
	n := len(rulesCategoryItems)
	switch msg.String() {
	case "up", "k":
		m.cursor = (m.cursor - 1 + n) % n
	case "down", "j":
		m.cursor = (m.cursor + 1) % n
	case "1", "2", "3", "4", "5":
		idx := int(msg.String()[0] - '1')
		if idx < n {
			m.cursor = idx
			return m.openRulesCategory()
		}
	case "enter", " ":
		return m.openRulesCategory()
	case "esc", "q":
		m.view = viewMain
		m.cursor = 0
	}
	return m, nil
}

func (m Model) openRulesCategory() (Model, tea.Cmd) {
	item := rulesCategoryItems[m.cursor]
	m.rulesCat = item.id
	m.rulesInCat = GetRulesForCategory(item.id)
	m.rulesCursor = 0
	m.view = viewRulesList
	return m, nil
}

func (m Model) viewRulesMenu() string {
	title := subtitleStyle.Render("Browse Rules — Choose a Category")

	var rows []string
	for i, item := range rulesCategoryItems {
		num := fmt.Sprintf("[%d]", i+1)
		if i == m.cursor {
			line := menuItemArrow.Render(" ▶ ") +
				menuItemActiveStyle.Render(fmt.Sprintf("%s  %-28s", num, item.label)) +
				mutedStyle.Render("  "+item.desc)
			rows = append(rows, line)
		} else {
			line := menuItemStyle.Render(fmt.Sprintf("   %s  %-28s", num, item.label)) +
				lipgloss.NewStyle().Foreground(colBorder).Render("  "+item.desc)
			rows = append(rows, line)
		}
	}
	box := menuBoxStyle.Render(strings.Join(rows, "\n"))
	hint := hintStyle.Render("↑↓ or 1-5 to select · enter confirm · esc back")

	content := lipgloss.JoinVertical(lipgloss.Center, title, "", box, "", hint)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Rules: list within category ─────────────────────────────────────────────

func (m Model) updateRulesList(msg tea.KeyMsg) (Model, tea.Cmd) {
	n := len(m.rulesInCat)
	switch msg.String() {
	case "up", "k":
		if n > 0 {
			m.rulesCursor = (m.rulesCursor - 1 + n) % n
		}
	case "down", "j":
		if n > 0 {
			m.rulesCursor = (m.rulesCursor + 1) % n
		}
	case "enter", " ":
		if n > 0 {
			return m.openRuleDetail()
		}
	case "esc", "q":
		m.view = viewRulesMenu
		m.cursor = 0
	}
	return m, nil
}

func (m Model) openRuleDetail() (Model, tea.Cmd) {
	m.currentRule = m.rulesInCat[m.rulesCursor]
	m.ruleExIdx = 0
	detail := renderRuleDetail(m.currentRule, min(m.width-8, 72))
	m.ruleVP = viewport.New(min(m.width-8, 72), m.height-10)
	m.ruleVP.SetContent(detail)
	m.view = viewRuleDetail
	return m, nil
}

func (m Model) viewRulesList() string {
	catLabel := CategoryLabel(m.rulesCat)
	title := subtitleStyle.Render(fmt.Sprintf("Rules — %s", catLabel))

	var rows []string
	for i, r := range m.rulesInCat {
		if i == m.rulesCursor {
			rows = append(rows, menuItemArrow.Render(" ▶ ")+menuItemActiveStyle.Render(r.Name))
			rows = append(rows, menuItemStyle.Render("     ")+mutedStyle.Render(r.Summary))
		} else {
			rows = append(rows, menuItemStyle.Render(fmt.Sprintf("   %s", r.Name)))
			rows = append(rows, lipgloss.NewStyle().Foreground(colBorder).Render(fmt.Sprintf("   %s", r.Summary)))
		}
		rows = append(rows, "")
	}
	box := menuBoxStyle.Width(min(m.width-6, 68)).Render(strings.Join(rows, "\n"))
	hint := hintStyle.Render("↑↓ navigate · enter view rule · esc back")

	content := lipgloss.JoinVertical(lipgloss.Center, title, "", box, "", hint)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Rules: detail / explanation ─────────────────────────────────────────────

func renderRuleDetail(r Rule, width int) string {
	var sb strings.Builder

	nameStyle := lipgloss.NewStyle().Foreground(colGold).Bold(true)
	catStyle := lipgloss.NewStyle().Foreground(colPurple).Bold(true)
	sectionStyle := lipgloss.NewStyle().Foreground(colBlue).Bold(true).Underline(true)
	goodStyle := lipgloss.NewStyle().Foreground(colGreen)
	badStyle := lipgloss.NewStyle().Foreground(colRed)
	noteStyle := lipgloss.NewStyle().Foreground(colMuted).Italic(true)
	bodyStyle := lipgloss.NewStyle().Foreground(colText)

	sb.WriteString(nameStyle.Render(r.Name) + "\n")
	sb.WriteString(catStyle.Render(CategoryLabel(r.Category)) + "\n\n")
	sb.WriteString(bodyStyle.Width(width).Render(r.Summary) + "\n\n")

	sb.WriteString(sectionStyle.Render("Explanation") + "\n")
	sb.WriteString(bodyStyle.Width(width).Render(r.Explanation) + "\n\n")

	if len(r.Examples) > 0 {
		sb.WriteString(sectionStyle.Render("Examples") + "\n")
		for _, ex := range r.Examples {
			if ex.IsGood {
				sb.WriteString(goodStyle.Render("  ✓  "+ex.Text) + "\n")
			} else {
				sb.WriteString(badStyle.Render("  ✗  "+ex.Text) + "\n")
			}
			if ex.Note != "" {
				sb.WriteString(noteStyle.Render("     "+ex.Note) + "\n")
			}
		}
		sb.WriteString("\n")
	}

	if len(r.Tips) > 0 {
		sb.WriteString(sectionStyle.Render("Tips") + "\n")
		for _, t := range r.Tips {
			sb.WriteString(bodyStyle.Render("  • "+t) + "\n")
		}
		sb.WriteString("\n")
	}

	if len(r.Exercises) > 0 {
		sb.WriteString(sectionStyle.Render(fmt.Sprintf("Exercises (%d available)", len(r.Exercises))) + "\n")
		sb.WriteString(mutedStyle.Render("  Press [P] to practice the first exercise.") + "\n")
	}

	return sb.String()
}

func (m Model) updateRuleDetail(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "p", "P":
		if len(m.currentRule.Exercises) > 0 {
			return m.openRulePractice(0)
		}
	case "esc", "q":
		m.view = viewRulesList
	}
	var cmd tea.Cmd
	m.ruleVP, cmd = m.ruleVP.Update(msg)
	return m, cmd
}

func (m Model) viewRuleDetail() string {
	hasPractice := len(m.currentRule.Exercises) > 0
	var hint string
	if hasPractice {
		hint = hintStyle.Render("↑↓/PgUp/PgDn scroll · [P] practice · esc back")
	} else {
		hint = hintStyle.Render("↑↓/PgUp/PgDn scroll · esc back")
	}

	vpBox := menuBoxStyle.Width(min(m.width-6, 76)).Render(m.ruleVP.View())

	content := lipgloss.JoinVertical(lipgloss.Center,
		subtitleStyle.Render("Rule Detail"),
		"",
		vpBox,
		"",
		hint,
	)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Rules: practice (textarea) ──────────────────────────────────────────────

func (m Model) openRulePractice(exIdx int) (Model, tea.Cmd) {
	m.ruleExIdx = exIdx
	ta := textarea.New()
	ta.Placeholder = "Type your answer here…"
	ta.SetWidth(min(m.width-12, 68))
	ta.SetHeight(6)
	ta.Focus()
	if m.currentRule.Exercises[exIdx].Prompt != "" {
		ta.SetValue(m.currentRule.Exercises[exIdx].Prompt)
		ta.CursorEnd()
	}
	m.practiceTA = ta
	m.ruleEval = EvalResult{}
	m.view = viewRulePractice
	return m, textarea.Blink
}

func (m Model) updateRulePractice(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+s", "ctrl+e":
		// submit
		ex := m.currentRule.Exercises[m.ruleExIdx]
		m.ruleEval = evaluateInput(m.practiceTA.Value(), ex)
		m.view = viewRuleEval
		return m, nil
	case "esc":
		m.view = viewRuleDetail
		return m, nil
	}
	var cmd tea.Cmd
	m.practiceTA, cmd = m.practiceTA.Update(msg)
	return m, cmd
}

func (m Model) viewRulePractice() string {
	ex := m.currentRule.Exercises[m.ruleExIdx]
	total := len(m.currentRule.Exercises)

	title := subtitleStyle.Render(fmt.Sprintf("Practice — %s  (%d/%d)", m.currentRule.Name, m.ruleExIdx+1, total))

	instrStyle := lipgloss.NewStyle().Foreground(colBlue).Bold(true)
	promptStyle := lipgloss.NewStyle().Foreground(colMuted).Italic(true)

	var parts []string
	parts = append(parts, instrStyle.Render(ex.Instruction))
	if ex.Prompt != "" {
		parts = append(parts, "", promptStyle.Render("Original: "+ex.Prompt))
	}
	if ex.Hint != "" {
		parts = append(parts, lipgloss.NewStyle().Foreground(colOrange).Render("Hint: "+ex.Hint))
	}

	instrBox := menuBoxStyle.Width(min(m.width-6, 72)).Render(strings.Join(parts, "\n"))

	taBlock := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colBlue).
		Padding(0, 1).
		Width(min(m.width-6, 72)).
		Render(m.practiceTA.View())

	hint := hintStyle.Render("ctrl+s / ctrl+e → submit · esc → back to rule")

	content := lipgloss.JoinVertical(lipgloss.Center, title, "", instrBox, "", taBlock, "", hint)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Rules: evaluation result ─────────────────────────────────────────────────

func (m Model) updateRuleEval(msg tea.KeyMsg) (Model, tea.Cmd) {
	ex := m.currentRule.Exercises
	switch msg.String() {
	case "r", "R":
		return m.openRulePractice(m.ruleExIdx)
	case "n", "N":
		next := m.ruleExIdx + 1
		if next < len(ex) {
			return m.openRulePractice(next)
		}
		// looped back to detail
		m.view = viewRuleDetail
	case "esc", "q":
		m.view = viewRuleDetail
	}
	return m, nil
}

func (m Model) viewRuleEval() string {
	eval := m.ruleEval
	ex := m.currentRule.Exercises[m.ruleExIdx]
	total := len(m.currentRule.Exercises)

	scoreLabel := ScoreLabel(eval.Score)
	scoreStyle := lipgloss.NewStyle().Foreground(colGold).Bold(true)
	switch {
	case eval.Score >= 0.85:
		scoreStyle = lipgloss.NewStyle().Foreground(colGreen).Bold(true)
	case eval.Score >= 0.6:
		scoreStyle = lipgloss.NewStyle().Foreground(colBlue).Bold(true)
	case eval.Score >= 0.4:
		scoreStyle = lipgloss.NewStyle().Foreground(colOrange).Bold(true)
	default:
		scoreStyle = lipgloss.NewStyle().Foreground(colRed).Bold(true)
	}

	scoreLine := scoreStyle.Render(fmt.Sprintf("Score: %.0f%%  —  %s", eval.Score*100, scoreLabel))

	// per-check results
	var checkLines []string
	for _, cr := range eval.Results {
		if cr.Passed {
			checkLines = append(checkLines, lipgloss.NewStyle().Foreground(colGreen).Render("  ✓  "+cr.Msg))
		} else {
			checkLines = append(checkLines, lipgloss.NewStyle().Foreground(colRed).Render("  ✗  "+cr.Msg))
		}
	}

	// model answer
	fixBox := ""
	if ex.ModelAnswer != "" {
		fixStyle := lipgloss.NewStyle().Foreground(colMuted).Italic(true)
		fixBox = menuBoxStyle.Width(min(m.width-6, 72)).Render(
			lipgloss.NewStyle().Foreground(colBlue).Bold(true).Render("Suggested Answer") + "\n" +
				fixStyle.Render(ex.ModelAnswer),
		)
	}

	// navigation hint
	hasNext := m.ruleExIdx+1 < total
	var hint string
	if hasNext {
		hint = hintStyle.Render("[R] retry  ·  [N] next exercise  ·  esc back to rule")
	} else {
		hint = hintStyle.Render("[R] retry  ·  esc back to rule")
	}

	checksBox := menuBoxStyle.Width(min(m.width-6, 72)).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			subtitleStyle.Render("Evaluation"),
			"",
			scoreLine,
			"",
			strings.Join(checkLines, "\n"),
		),
	)

	var sections []string
	sections = append(sections,
		subtitleStyle.Render(fmt.Sprintf("Result — %s  (%d/%d)", m.currentRule.Name, m.ruleExIdx+1, total)),
		"",
		checksBox,
	)
	if fixBox != "" {
		sections = append(sections, "", fixBox)
	}
	sections = append(sections, "", hint)

	content := lipgloss.JoinVertical(lipgloss.Center, sections...)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

// ─── Entry point ─────────────────────────────────────────────────────────────

func main() {
	useGUI := flag.Bool("gui", false, "launch the graphical interface instead of the terminal UI")
	flag.Parse()

	db, err := OpenDB()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not open database: %v\n", err)
	}
	if db != nil {
		defer db.Close()
	}

	if *useGUI {
		RunGUI(db)
		return
	}

	m := NewModel(db)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
