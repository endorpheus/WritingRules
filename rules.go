package main

import (
	"fmt"
	"strings"
)

// ─── Types ────────────────────────────────────────────────────────────────────

type Example struct {
	Text   string
	IsGood bool
	Note   string
}

// Check is one criterion evaluated against the user's input.
type Check struct {
	Pattern string  // substring to match (case-insensitive)
	Want    bool    // true = must be present, false = must NOT be present
	Msg     string  // shown to user (describe what passed or failed)
	Weight  float64 // relative weight (default 1.0)
}

type Exercise struct {
	Instruction string
	Prompt      string  // original text to rewrite; empty for open-ended
	Hint        string
	ModelAnswer string
	Checks      []Check
	MinWords    int // if > 0, answer must be at least this many words
}

type Rule struct {
	ID          string
	Category    string
	Name        string
	Summary     string
	Explanation string
	Examples    []Example
	Tips        []string
	Exercises   []Exercise
}

// EvalResult holds the outcome of evaluating a practice answer.
type EvalResult struct {
	Score   float64       // 0.0–1.0
	Results []CheckResult // per-check outcomes
	Fix     string        // model answer / corrected version
}

type CheckResult struct {
	Passed bool
	Msg    string
}

// ─── Evaluation engine ────────────────────────────────────────────────────────

func evaluateInput(input string, ex Exercise) EvalResult {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return EvalResult{0, []CheckResult{{false, "No answer provided."}}, ex.ModelAnswer}
	}
	// Unchanged from prompt = no attempt
	if ex.Prompt != "" && strings.EqualFold(trimmed, strings.TrimSpace(ex.Prompt)) {
		return EvalResult{0, []CheckResult{{false, "Answer is identical to the prompt — please make changes."}}, ex.ModelAnswer}
	}

	lower := strings.ToLower(trimmed)
	var results []CheckResult
	totalW, earnedW := 0.0, 0.0

	// Word count check
	if ex.MinWords > 0 {
		words := strings.Fields(trimmed)
		w := 0.15
		totalW += w
		if len(words) >= ex.MinWords {
			earnedW += w
			results = append(results, CheckResult{true, fmt.Sprintf("Good length (%d words).", len(words))})
		} else {
			results = append(results, CheckResult{false, fmt.Sprintf("Too short — aim for at least %d words.", ex.MinWords)})
		}
	}

	// Pattern checks
	for _, c := range ex.Checks {
		w := c.Weight
		if w == 0 {
			w = 1.0
		}
		totalW += w
		found := strings.Contains(lower, strings.ToLower(c.Pattern))
		passed := found == c.Want
		if passed {
			earnedW += w
		}
		results = append(results, CheckResult{passed, c.Msg})
	}

	score := 0.0
	if totalW > 0 {
		score = earnedW / totalW
	}
	return EvalResult{Score: score, Results: results, Fix: ex.ModelAnswer}
}

// ScoreLabel returns a short label for a 0-1 score.
func ScoreLabel(s float64) string {
	switch {
	case s >= 0.95:
		return "Perfect!"
	case s >= 0.80:
		return "Great!"
	case s >= 0.60:
		return "Good — check the feedback below."
	case s >= 0.40:
		return "Needs work."
	default:
		return "Keep practicing."
	}
}

// GetRulesForCategory returns rules in the given category (or all if empty).
func GetRulesForCategory(cat string) []Rule {
	var out []Rule
	for _, r := range AllRules {
		if cat == "" || r.Category == cat {
			out = append(out, r)
		}
	}
	return out
}

// ─── Rule data ────────────────────────────────────────────────────────────────

var AllRules = []Rule{

	// ═══════════════════════════════ PUNCTUATION ══════════════════════════════

	{
		ID: "r_p01", Category: "punctuation",
		Name:    "The Oxford Comma",
		Summary: "Use a comma before 'and' or 'or' in a series of three or more items to prevent ambiguity.",
		Explanation: `The Oxford comma (also called the serial comma) is placed immediately before the coordinating conjunction in a series of three or more items. Without it, the final two items can appear to be a single unit, sometimes producing unintentionally comical or misleading results.

Style guides disagree: The Chicago Manual of Style recommends the Oxford comma; AP style traditionally omits it in simple lists. In formal, academic, or technical writing, using it consistently is the safer choice. It never creates ambiguity — it can only remove it.`,
		Examples: []Example{
			{"We invited the professor, a poet, and a musician.", true, "Three distinct guests; no confusion."},
			{"We invited the professor, a poet and a musician.", false, "Reads as if the poet and musician are one person, or are together defining the professor."},
			{"I love my parents, Lady Gaga, and Humpty Dumpty.", true, "Oxford comma keeps the list unambiguous."},
			{"I love my parents, Lady Gaga and Humpty Dumpty.", false, "Suggests Lady Gaga and Humpty Dumpty might be the parents."},
		},
		Tips: []string{
			"When in doubt, add the comma — it is never wrong to use it.",
			"Ask: could the last two items be misread as a pair? If yes, add the Oxford comma.",
		},
		Exercises: []Exercise{{
			Instruction: "Add the Oxford comma to correct this sentence:",
			Prompt:      "She packed sunscreen a hat and a water bottle.",
			Hint:        "Add commas after each item in the list, including before 'and'.",
			ModelAnswer: "She packed sunscreen, a hat, and a water bottle.",
			Checks: []Check{
				{", and a water bottle", true, "✓ Oxford comma present before final item", 0.7},
				{"hat and a water", false, "✗ Missing comma before 'and' (Oxford comma absent)", 0.3},
			},
		}},
	},

	{
		ID: "r_p02", Category: "punctuation",
		Name:    "Apostrophes: Possessive vs. Contraction",
		Summary: "Apostrophes mark ownership (dog's) or missing letters in contractions (don't). They are never used to form plurals.",
		Explanation: `Apostrophes have two jobs: (1) showing possession, and (2) marking the omission of letters in contractions.

For singular possessives, add apostrophe + s: the cat's bowl, the boss's office. For plural nouns ending in s, add only an apostrophe: the students' books. For irregular plurals (children, men), add apostrophe + s: the children's toys.

Contractions: it's = it is, they're = they are, you're = you are, don't = do not.

The most common error is the "grocer's apostrophe" — using an apostrophe to form a simple plural: "apple's for sale" is wrong. Plurals never need apostrophes.`,
		Examples: []Example{
			{"The team's victory was unexpected.", true, "Singular possessive: one team."},
			{"The teams' scores were posted.", true, "Plural possessive: multiple teams."},
			{"The dog's bone is buried outside.", true, "Singular possessive, correct."},
			{"The dog's were barking all night.", false, "Apostrophe used incorrectly to form a plural."},
		},
		Tips: []string{
			"Test contractions: expand them. If 'it is' fits, write 'it's'. If not, write 'its'.",
			"Never use an apostrophe to make a word plural (no: 'the 1980's'; yes: 'the 1980s').",
		},
		Exercises: []Exercise{{
			Instruction: "Correct the apostrophe error in this sentence:",
			Prompt:      "The companys policy is to review all employees performance each year.",
			Hint:        "The company owns the policy; the employees own their performance.",
			ModelAnswer: "The company's policy is to review all employees' performance each year.",
			Checks: []Check{
				{"company's", true, "✓ Singular possessive 'company's' correct", 0.5},
				{"employees'", true, "✓ Plural possessive 'employees'' correct", 0.5},
			},
		}},
	},

	{
		ID: "r_p03", Category: "punctuation",
		Name:    "Semicolons",
		Summary: "A semicolon joins two closely related independent clauses without a coordinating conjunction.",
		Explanation: `A semicolon (;) is stronger than a comma but weaker than a period. It signals that two independent clauses are so closely related in meaning that a full stop would feel too abrupt.

Rule 1 — Between independent clauses: "She worked hard; she succeeded." (Both sides are complete sentences.)

Rule 2 — With conjunctive adverbs: "He was exhausted; however, he finished the race." (Semicolon before; comma after the adverb.)

Rule 3 — In complex lists: When list items contain commas, use semicolons to separate them: "We visited Paris, France; Rome, Italy; and Madrid, Spain."

Do NOT use a semicolon before a subordinating conjunction (because, although, since) or before a phrase that cannot stand alone.`,
		Examples: []Example{
			{"The deadline is Friday; I need to start today.", true, "Two independent clauses, closely related."},
			{"She was tired; but she kept going.", false, "Don't use semicolon + coordinating conjunction (but, and, or). Use a comma."},
			{"I love autumn; the colours, the cool air, and the quiet.", false, "Right side is not an independent clause."},
			{"We hired writers from Austin, Texas; Denver, Colorado; and Boston, Massachusetts.", true, "Semicolons in a complex list."},
		},
		Tips: []string{
			"Both sides of a semicolon must be able to stand alone as a complete sentence.",
			"Think of it as a 'soft period' — it links, rather than separates.",
		},
		Exercises: []Exercise{{
			Instruction: "Join these two sentences with a semicolon (do not use 'and' or 'but'):",
			Prompt:      "The storm knocked out the power. We lit candles and continued working.",
			Hint:        "Remove the period and lowercase the second sentence's first word.",
			ModelAnswer: "The storm knocked out the power; we lit candles and continued working.",
			Checks: []Check{
				{";", true, "✓ Semicolon present", 0.5},
				{"power; we", true, "✓ Correct placement after independent clause", 0.3},
				{"power; We", false, "✗ Word after semicolon should be lowercase (not a new sentence)", 0.2},
			},
		}},
	},

	{
		ID: "r_p04", Category: "punctuation",
		Name:    "Colons",
		Summary: "A colon introduces a list, explanation, or quotation — but only after a complete independent clause.",
		Explanation: `A colon (:) says "what follows explains or illustrates what came before." It must be preceded by a grammatically complete independent clause — never by a verb or preposition.

Correct uses:
• Introducing a list: "Bring three items: a pen, paper, and your ID."
• Introducing an explanation: "There was one problem: the budget was gone."
• Introducing a long quotation in formal writing.
• Between a title and subtitle: "Writing Rules: A Practical Guide."

Wrong uses:
• After a verb: "She needed: milk, eggs, and butter." ✗
• After a preposition: "We talked about: grammar and punctuation." ✗

After a colon, you may capitalize the first word if what follows is a complete sentence; if it's a list or phrase, use lowercase.`,
		Examples: []Example{
			{"He had one goal: to finish the marathon.", true, "Complete clause before the colon; explanation after."},
			{"She brought: cheese, wine, and crackers.", false, "Colon after a verb — wrong. Remove the colon."},
			{"Remember this: talent without effort means nothing.", true, "Complete clause, then a complete sentence after colon."},
			{"I love: autumn, pizza, and silence.", false, "Colon after a verb. The sentence is incomplete before the colon."},
		},
		Tips: []string{
			"Test: could you replace the colon with 'namely' or 'which is'? If yes, it probably works.",
			"Cover the colon and everything after. Is what remains a complete sentence? If not, remove the colon.",
		},
		Exercises: []Exercise{{
			Instruction: "Add a colon in the correct position:",
			Prompt:      "The package contained three items a manual a power cord and a warranty card.",
			Hint:        "Find the complete clause that introduces the list.",
			ModelAnswer: "The package contained three items: a manual, a power cord, and a warranty card.",
			Checks: []Check{
				{"items:", true, "✓ Colon placed after complete clause 'three items'", 0.6},
				{"contained:", false, "✗ Colon placed after a verb — incorrect position", 0.4},
			},
		}},
	},

	{
		ID: "r_p05", Category: "punctuation",
		Name:    "Em Dashes",
		Summary: "An em dash (—) sets off information with stronger emphasis than a comma or parenthesis, and indicates interruption in dialogue.",
		Explanation: `The em dash (—) is the longest of the three dashes. It has no spaces on either side in American English (some British style guides add spaces).

Uses:
1. Emphasis or interruption: "She finally arrived—two hours late."
2. Setting off a phrase (like parentheses, but stronger): "The result—after months of work—was disappointing."
3. Abrupt break in dialogue: "'I never meant to—' she stopped herself."
4. Introducing a summary or punchline: "Hard work, persistence, sacrifice—these are the ingredients of success."

Don't confuse with:
• Hyphen (-): joins words (well-known, twenty-three)
• En dash (–): ranges (pages 10–20, 2010–2020)`,
		Examples: []Example{
			{"The decision—and it was a difficult one—changed everything.", true, "Em dash sets off a parenthetical phrase."},
			{"She was right - and I had to admit it.", false, "Hyphen used instead of em dash. Use — with no spaces."},
			{"One thing kept him going—hope.", true, "Em dash for dramatic emphasis before a single word."},
			{"He won the award – finally.", false, "En dash used instead of em dash."},
		},
		Tips: []string{
			"Type em dash: on Mac, Option+Shift+Minus. On Windows, Alt+0151. In most word processors, two hyphens become an em dash automatically.",
			"No spaces around an em dash in American English.",
		},
		Exercises: []Exercise{{
			Instruction: "Replace the parentheses with em dashes:",
			Prompt:      "The campaign (which had lasted six months) finally ended.",
			Hint:        "Remove the parentheses and place — directly against the surrounding words.",
			ModelAnswer: "The campaign—which had lasted six months—finally ended.",
			Checks: []Check{
				{"campaign—", true, "✓ Em dash immediately after 'campaign'", 0.4},
				{"months—", true, "✓ Em dash immediately before 'finally'", 0.4},
				{"(", false, "✓ Parentheses removed", 0.2},
			},
		}},
	},

	{
		ID: "r_p06", Category: "punctuation",
		Name:    "Comma Splices",
		Summary: "A comma splice incorrectly joins two independent clauses with only a comma. Fix it with a semicolon, a period, or a conjunction.",
		Explanation: `A comma splice occurs when two complete sentences are joined with just a comma — without a coordinating conjunction (and, but, or, nor, for, yet, so).

It is one of the most common punctuation errors in English.

Four ways to fix a comma splice:
1. Period: "I was tired. I went to bed."
2. Semicolon: "I was tired; I went to bed."
3. Comma + coordinating conjunction: "I was tired, so I went to bed."
4. Subordinating conjunction: "Because I was tired, I went to bed."

Note: some stylists use comma splices intentionally for rhythmic effect ("I came, I saw, I conquered"), but in formal writing, avoid them.`,
		Examples: []Example{
			{"She finished the report, she submitted it early.", false, "Comma splice — two independent clauses with only a comma."},
			{"She finished the report; she submitted it early.", true, "Fixed with a semicolon."},
			{"She finished the report, and she submitted it early.", true, "Fixed with comma + coordinating conjunction."},
			{"She finished the report. She submitted it early.", true, "Fixed with a period."},
		},
		Tips: []string{
			"Test: can each side of the comma stand alone as a sentence? If yes, a comma alone is not enough.",
			"FANBOYS = For And Nor But Or Yet So — the only conjunctions that can pair with a comma to join sentences.",
		},
		Exercises: []Exercise{{
			Instruction: "Fix the comma splice (you may use any valid method):",
			Prompt:      "The meeting ran long, nobody got to finish presenting.",
			Hint:        "Try a semicolon, a period, or add 'so' or 'and' after the comma.",
			ModelAnswer: "The meeting ran long; nobody got to finish presenting.",
			Checks: []Check{
				{"long, nobody", false, "✓ Comma splice removed", 0.5},
				{";", true, "✓ Semicolon used (or another valid fix present)", 0.5},
			},
		}},
	},

	{
		ID: "r_p07", Category: "punctuation",
		Name:    "Introductory Commas",
		Summary: "Use a comma after an introductory word, phrase, or clause that comes before the main clause.",
		Explanation: `When a sentence begins with an introductory element — a word (Nevertheless, However), a phrase (In the morning, After dinner), or a subordinate clause (Although she was tired, When the phone rang) — a comma should follow it before the main clause.

The comma signals where the introductory material ends and the main idea begins. Without it, readers may initially misparse the sentence.

Short prepositional phrases (In 2020 we launched) are sometimes acceptable without a comma, but adding one is always safe. Longer phrases and clauses always need the comma.`,
		Examples: []Example{
			{"After the long meeting, we went for coffee.", true, "Comma after introductory prepositional phrase."},
			{"After the long meeting we went for coffee.", false, "Missing comma — reader initially reads 'meeting we' as a unit."},
			{"Although it was raining, the match continued.", true, "Comma after introductory subordinate clause."},
			{"However the results were inconclusive.", false, "Missing comma after 'However'."},
		},
		Tips: []string{
			"Find the subject of the main clause. Everything before it that isn't the subject probably needs a comma after it.",
			"'However,' 'Therefore,' 'Meanwhile,' 'Furthermore,' — these transition words almost always need a comma after them.",
		},
		Exercises: []Exercise{{
			Instruction: "Add the missing comma to this sentence:",
			Prompt:      "Despite the setbacks the team delivered the project on time.",
			Hint:        "The introductory phrase is 'Despite the setbacks'. Add a comma after it.",
			ModelAnswer: "Despite the setbacks, the team delivered the project on time.",
			Checks: []Check{
				{"setbacks,", true, "✓ Comma placed after introductory phrase", 0.8},
				{"setbacks the", false, "✓ Missing comma corrected", 0.2},
			},
		}},
	},

	{
		ID: "r_p08", Category: "punctuation",
		Name:    "Compound-Modifier Hyphens",
		Summary: "Hyphenate two or more words that together modify a noun when they appear before the noun.",
		Explanation: `When two or more words work together as a single adjective before a noun, they are hyphenated to show they function as a unit: a well-known author, a fast-paced story, a two-year contract.

When the same modifiers follow the noun, hyphens are typically dropped: "The author is well known." "The contract is two years long."

Common exceptions:
• Adverb + adjective: if the modifier starts with -ly, no hyphen: "a highly regarded expert" (not "highly-regarded").
• Proper nouns: no hyphen needed: "a New York style pizza."
• Very + adjective: "a very fast car" (no hyphen).`,
		Examples: []Example{
			{"She gave a well-thought-out response.", true, "Compound modifier before noun — all parts hyphenated."},
			{"She gave a well thought out response.", false, "Missing hyphens — reader may parse 'well' as modifying 'she' or 'thought'."},
			{"Her response was well thought out.", true, "After the noun — no hyphens needed."},
			{"He is a highly-experienced surgeon.", false, "No hyphen needed after -ly adverbs."},
		},
		Tips: []string{
			"Ask: are these two words acting as a single adjective? If you could say 'adj noun' for each separately and it sounds odd, they need a hyphen.",
			"Remove the hyphen test: 'a known author' or 'a well author'? Both odd — so they belong together: well-known author.",
		},
		Exercises: []Exercise{{
			Instruction: "Add hyphens to form a correct compound modifier:",
			Prompt:      "She is a highly motivated self starting employee.",
			Hint:        "'Highly' + adjective: no hyphen. 'Self' + adjective/verb: hyphen.",
			ModelAnswer: "She is a highly motivated, self-starting employee.",
			Checks: []Check{
				{"self-starting", true, "✓ 'Self-starting' correctly hyphenated", 0.6},
				{"highly-motivated", false, "✓ 'Highly motivated' correctly left without hyphen", 0.4},
			},
		}},
	},

	// ═══════════════════════════════════ GRAMMAR ══════════════════════════════

	{
		ID: "r_g01", Category: "grammar",
		Name:    "Subject-Verb Agreement",
		Summary: "The verb must agree in number with its subject — singular subjects take singular verbs; plural subjects take plural verbs.",
		Explanation: `Agreement errors happen most often when subject and verb are separated by a phrase, or when collective nouns or indefinite pronouns are involved.

Traps to watch:
• Prepositional phrases between subject and verb: "The box of chocolates was (not were) left on the table." The subject is box, not chocolates.
• Collective nouns (team, committee, staff): in American English, take singular verbs: "The team is winning."
• Indefinite pronouns (each, everyone, anyone, nobody): always singular: "Everyone is invited."
• Neither/nor, either/or: verb agrees with the nearer subject: "Neither the driver nor the passengers were hurt."`,
		Examples: []Example{
			{"The data suggests a positive trend.", true, "Data is increasingly treated as singular in American English."},
			{"The team of volunteers is ready.", true, "Subject is 'team' (singular), not 'volunteers'."},
			{"A number of complaints were received.", true, "'A number of' is plural; 'the number' is singular."},
			{"Each of the students are responsible.", false, "'Each' is always singular — use 'is'."},
		},
		Tips: []string{
			"Strip out the prepositional phrase and check agreement with just the subject.",
			"'Each,' 'every,' 'either,' 'neither,' 'anyone,' 'everyone,' 'no one' are always singular.",
		},
		Exercises: []Exercise{{
			Instruction: "Fix the subject-verb agreement error:",
			Prompt:      "The quality of the reports have improved significantly this quarter.",
			Hint:        "The subject is 'quality', not 'reports'. Strip out the prepositional phrase.",
			ModelAnswer: "The quality of the reports has improved significantly this quarter.",
			Checks: []Check{
				{"quality of the reports has", true, "✓ Singular verb 'has' agrees with 'quality'", 0.7},
				{"reports have", false, "✓ Incorrect 'have' removed", 0.3},
			},
		}},
	},

	{
		ID: "r_g02", Category: "grammar",
		Name:    "Dangling Modifiers",
		Summary: "A participial or infinitive phrase must logically modify the subject of the main clause immediately following it.",
		Explanation: `A dangling modifier is a phrase — usually a participial phrase (-ing or -ed at the start) — that does not logically connect to the subject of the main clause. This creates absurdly illogical statements.

The fix is almost always to rewrite so the phrase clearly refers to the subject:

Wrong: "Walking home, the rain started." (The rain cannot walk.)
Right: "Walking home, I got caught in the rain."

Wrong: "Having eaten the pizza, the movie started." (The movie did not eat the pizza.)
Right: "Having eaten the pizza, we started the movie."

The rule: whatever the phrase describes must be the grammatical subject of the main clause.`,
		Examples: []Example{
			{"Having finished the exam, she handed in her paper.", true, "She finished the exam — subject matches."},
			{"Having finished the exam, the bell rang.", false, "The bell did not finish the exam. Dangling modifier."},
			{"Exhausted from the hike, we set up camp early.", true, "'We' were exhausted — subject matches."},
			{"Exhausted from the hike, the tent was set up.", false, "The tent was not exhausted. Rewrite: 'Exhausted from the hike, we set up the tent.'"},
		},
		Tips: []string{
			"Ask: who or what is doing the action in the phrase? That entity must be the sentence's subject.",
			"If the participial phrase is at the start, the very next noun after the comma should be what it describes.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite to eliminate the dangling modifier:",
			Prompt:      "Driving to work, the radio announced a traffic jam.",
			Hint:        "The radio cannot drive. Who was driving? Make that person the subject.",
			ModelAnswer: "Driving to work, I heard the radio announce a traffic jam.",
			Checks: []Check{
				{"driving to work, i", true, "✓ Subject 'I' follows the participial phrase", 0.6},
				{"radio announced", false, "✓ 'The radio announced' (illogical subject) removed", 0.4},
			},
		}},
	},

	{
		ID: "r_g03", Category: "grammar",
		Name:    "Pronoun Case: I vs. Me",
		Summary: "Use subject pronouns (I, he, she, we, they) when the pronoun is the subject; use object pronouns (me, him, her, us, them) as objects.",
		Explanation: `The confusion between I and me (and he/him, she/her, we/us, they/them) is extremely common, especially in compound constructions.

Test: remove the other person and see if the sentence still works.
"Between you and I" → "Between I" — wrong. → "Between me" — correct. So: "between you and me."
"She and I went" → "I went" — correct. ✓
"He invited she and I" → "He invited I" — wrong. → "He invited me" — correct. So: "He invited her and me."

Object pronouns follow: prepositions (to, for, between, with), verbs (they invited us), and "than/as" comparisons when a verb is implied.`,
		Examples: []Example{
			{"Between you and me, this is a secret.", true, "'Between' is a preposition; use object pronoun 'me'."},
			{"Between you and I, this is a secret.", false, "Common error — prepositions take object pronouns."},
			{"She is taller than I [am].", true, "'Than I' because the verb 'am' is implied."},
			{"Just between you and I.", false, "Sounds formal but is wrong — 'between you and me'."},
		},
		Tips: []string{
			"Remove the other person: 'He gave it to [me/I]' → 'He gave it to me.' Me wins.",
			"Prepositions (to, for, with, between, among, except) always take object pronouns.",
		},
		Exercises: []Exercise{{
			Instruction: "Correct the pronoun case error:",
			Prompt:      "The manager gave the assignment to Sarah and I.",
			Hint:        "Remove 'Sarah and' — would you say 'gave the assignment to I'?",
			ModelAnswer: "The manager gave the assignment to Sarah and me.",
			Checks: []Check{
				{"sarah and me", true, "✓ Object pronoun 'me' correct after 'to'", 0.8},
				{"sarah and i", false, "✓ Subject pronoun 'I' removed from object position", 0.2},
			},
		}},
	},

	{
		ID: "r_g04", Category: "grammar",
		Name:    "Who vs. Whom",
		Summary: "'Who' is a subject pronoun; 'whom' is an object pronoun. Substitute 'he/she' for who, 'him/her' for whom.",
		Explanation: `Who and whom follow the same rule as I/me or he/him — who is the subject (who did it?), whom is the object (to whom? gave it to whom?).

The substitution test: replace the who/whom with he or him in the embedded clause. If he sounds right, use who. If him sounds right, use whom.

Example: "To _____ did you give the report?"
Rearrange: "You gave the report to him." → him → whom.
Answer: "To whom did you give the report?"

Example: "_____ called?"
Rearrange: "He called." → he → who.
Answer: "Who called?"`,
		Examples: []Example{
			{"She is someone who I trust completely.", false, "'I trust her' → her → whom. Should be: whom I trust."},
			{"She is someone whom I trust completely.", true, "'I trust her' → whom. Correct."},
			{"Who is calling?", true, "He is calling → he → who. Correct."},
			{"Whom should I contact?", true, "I should contact him → him → whom. Correct."},
		},
		Tips: []string{
			"He/she = who. Him/her = whom. ('Him' and 'whom' both end in m.)",
			"Rearrange the clause so subject comes first, then test with he/him.",
		},
		Exercises: []Exercise{{
			Instruction: "Fill in who or whom correctly:",
			Prompt:      "The candidate _____ we hired has already impressed the team.",
			Hint:        "We hired him/her → 'him' → whom.",
			ModelAnswer: "The candidate whom we hired has already impressed the team.",
			Checks: []Check{
				{"candidate whom we", true, "✓ 'Whom' correct as object of 'hired'", 0.8},
				{"candidate who we", false, "✓ Subject pronoun 'who' not used as object", 0.2},
			},
		}},
	},

	{
		ID: "r_g05", Category: "grammar",
		Name:    "Parallel Structure",
		Summary: "Items in a list or paired constructions must share the same grammatical form: all nouns, all verbs, all gerunds, or all infinitives.",
		Explanation: `Parallel structure means using the same pattern for each item in a series. Mixing grammatical forms disrupts rhythm and confuses readers.

Non-parallel: "She likes running, to swim, and when she cycles." (gerund, infinitive, clause)
Parallel: "She likes running, swimming, and cycling." (all gerunds)

Also applies to:
• Paired connectives: both/and, either/or, neither/nor, not only/but also
  - Wrong: "She is not only talented but also works hard."
  - Right: "She is not only talented but also hardworking."
• Comparisons: "Reading is more rewarding than to watch television." → "...than watching television."`,
		Examples: []Example{
			{"The report must be clear, concise, and accurate.", true, "All adjectives — parallel."},
			{"The report must be clear, concise, and show accuracy.", false, "Mixes adjectives and a verb phrase."},
			{"She wants to travel, relax, and reading new books.", false, "Mixes infinitives and a gerund."},
			{"She wants to travel, relax, and read new books.", true, "All infinitives (to travel, [to] relax, [to] read)."},
		},
		Tips: []string{
			"List the items and label each: noun, verb, gerund, infinitive, clause. If they don't all match, revise.",
			"For 'not only X but also Y': the same part of speech must follow each connector.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite to fix the faulty parallel structure:",
			Prompt:      "The coach told us to warm up, that we should stretch, and running three laps.",
			Hint:        "Choose one form — infinitives work well here: 'to warm up, to stretch, and to run.'",
			ModelAnswer: "The coach told us to warm up, to stretch, and to run three laps.",
			Checks: []Check{
				{"to warm up", true, "✓ First element is an infinitive", 0.3},
				{"to stretch", true, "✓ Second element is an infinitive", 0.3},
				{"to run", true, "✓ Third element is an infinitive", 0.3},
				{"that we should", false, "✓ Clause structure removed", 0.1},
			},
		}},
	},

	{
		ID: "r_g06", Category: "grammar",
		Name:    "Active vs. Passive Voice",
		Summary: "In active voice, the subject performs the action. In passive voice, the subject receives the action. Prefer active for clarity.",
		Explanation: `Active voice: Subject → Verb → Object. "The committee approved the proposal."
Passive voice: Object → was/were + past participle → by + agent (optional). "The proposal was approved (by the committee)."

Active voice is typically clearer, more direct, and more energetic. It's shorter and shows who is responsible for the action.

Passive voice is appropriate when:
• The actor is unknown: "The painting was stolen."
• The actor is less important than the action: "The vaccine was developed in 2020."
• You want to avoid assigning blame: "Mistakes were made."

Never use passive voice merely to sound formal or academic. Active voice is almost always preferable.`,
		Examples: []Example{
			{"The team submitted the report.", true, "Active: team (subject) submitted (verb) the report (object)."},
			{"The report was submitted by the team.", false, "Passive — wordier and less direct."},
			{"The building was designed by Zaha Hadid.", true, "Passive appropriate: the building's design history, not Hadid's actions, is the focus."},
			{"It is believed that further study is needed.", false, "Who believes? Vague passive. Better: 'Researchers believe further study is needed.'"},
		},
		Tips: []string{
			"If you can add 'by zombies' after the verb and it makes sense, it's passive: 'The report was written [by zombies].'",
			"Look for 'was/were + past participle' — that's the passive construction.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite in active voice:",
			Prompt:      "The new policy was announced by the director at the meeting.",
			Hint:        "Make 'the director' the subject.",
			ModelAnswer: "The director announced the new policy at the meeting.",
			Checks: []Check{
				{"the director announced", true, "✓ Agent ('director') is now the subject", 0.6},
				{"was announced by", false, "✓ Passive construction removed", 0.4},
			},
		}},
	},

	{
		ID: "r_g07", Category: "grammar",
		Name:    "Lie vs. Lay",
		Summary: "'Lie' means to recline (no object needed). 'Lay' means to place something (always needs an object).",
		Explanation: `This is one of the most confused verb pairs in English. The confusion is compounded by the fact that the past tense of "lie" (lay) looks like the present tense of "lay."

LIE (to recline) — intransitive, no object needed:
Present: I lie down. She lies on the couch.
Past: Yesterday I lay down. She lay there for hours.
Past participle: I have lain here all morning.

LAY (to place) — transitive, always needs an object:
Present: I lay the book on the table.
Past: I laid the book on the table.
Past participle: I have laid the book on the table.

Memory trick: LAY needs an object — you LAY something somewhere.`,
		Examples: []Example{
			{"I need to lie down for a nap.", true, "No object — use 'lie.'"},
			{"I need to lay down for a nap.", false, "Wrong — 'lay' needs an object ('lay it down')."},
			{"She laid the document on the desk.", true, "'Laid' is past tense of 'lay'; 'document' is the object."},
			{"The dog laid on the rug all afternoon.", false, "The dog has no object to place — use 'lay' (past tense of lie): 'The dog lay on the rug.'"},
		},
		Tips: []string{
			"Lay = place. Lay the table. Lay it down. Always needs an object.",
			"Quick test: can you substitute 'place' or 'put'? If yes, use 'lay'. If not, use 'lie'.",
		},
		Exercises: []Exercise{{
			Instruction: "Choose and write the correct verb form:",
			Prompt:      "Please ___ the files on my desk before you go. (lay/lie)",
			Hint:        "The files are the object being placed — which verb needs an object?",
			ModelAnswer: "Please lay the files on my desk before you go.",
			Checks: []Check{
				{"lay the files", true, "✓ 'Lay' correct — files are the object being placed", 0.8},
				{"lie the files", false, "✓ 'Lie' not used with an object", 0.2},
			},
		}},
	},

	{
		ID: "r_g08", Category: "grammar",
		Name:    "Verb Tense Consistency",
		Summary: "Do not shift tenses without a reason. Stay in one tense unless the time frame genuinely changes.",
		Explanation: `Unnecessary tense shifts (usually between past and present) are jarring and confusing. Once you establish a tense — present for ongoing/habitual action, past for completed narrative — stick to it.

Acceptable shifts occur when the time frame genuinely changes:
"She worked for years [past] to master the skill that she now uses [present] every day."

Unacceptable (unnecessary) shifts:
"She walked into the room and sees him." (past → present, no reason)
"He turned off the lights, picked up his coat, and goes home." (past → present)

Literary present tense: when discussing a text, use present: "Hamlet debates [not debated] whether to act."`,
		Examples: []Example{
			{"She opened the door and walked inside.", true, "Consistent past tense throughout."},
			{"She opened the door and walks inside.", false, "Needless shift from past to present."},
			{"He studied hard, and now he understands the material.", true, "Legitimate shift: past studying → present understanding."},
			{"The author writes about grief, and the reader felt moved.", false, "Inconsistent: literary present, then past. Use: '...and the reader feels moved.'"},
		},
		Tips: []string{
			"Pick a tense for your narrative and write it on a sticky note. Check every verb.",
			"In literary analysis, always use the literary present: 'Hamlet says,' not 'Hamlet said.'",
		},
		Exercises: []Exercise{{
			Instruction: "Fix the tense inconsistency:",
			Prompt:      "She arrived at the office, poured herself coffee, and immediately starts answering emails.",
			Hint:        "The sentence is in past tense. Change the final verb to match.",
			ModelAnswer: "She arrived at the office, poured herself coffee, and immediately started answering emails.",
			Checks: []Check{
				{"started answering", true, "✓ 'Started' in past tense, consistent", 0.7},
				{"starts answering", false, "✓ Present-tense 'starts' removed", 0.3},
			},
		}},
	},

	// ══════════════════════════════════ SPELLING ══════════════════════════════

	{
		ID: "r_s01", Category: "spelling",
		Name:    "Affect vs. Effect",
		Summary: "'Affect' is usually a verb (to influence). 'Effect' is usually a noun (a result or outcome).",
		Explanation: `AFFECT (verb): to influence or have an impact on.
"The weather affects my mood." "How did the change affect sales?"

EFFECT (noun): the result, outcome, or consequence.
"The effect of the change was dramatic." "Side effects may include…"

Exceptions (rare):
• "Effect" as a verb: to bring about a change. "She effected a turnaround." (= she caused a turnaround)
• "Affect" as a noun: in psychology, an emotional state. "The patient displayed flat affect."

Memory trick: Affect is the Action (verb). Effect is the End result (noun). A-A, E-E.`,
		Examples: []Example{
			{"The new law will affect millions of workers.", true, "Affect = verb, to influence."},
			{"The new law will effect millions of workers.", false, "Effect as a verb means 'to bring about' — not the meaning intended here."},
			{"The effects of climate change are measurable.", true, "Effect = noun, the result."},
			{"The affects of climate change are measurable.", false, "'Affect' is not the noun form. Use 'effects'."},
		},
		Tips: []string{
			"A for Action (verb), E for End result (noun). Affect = Action, Effect = End result.",
			"Test: if you can replace the word with 'influence,' use 'affect.' If you can replace it with 'result,' use 'effect.'",
		},
		Exercises: []Exercise{{
			Instruction: "Fill in affect or effect:",
			Prompt:      "Poor sleep can ___ your ability to concentrate, and the ___ on your performance can be severe.",
			Hint:        "First blank: verb (to influence). Second blank: noun (the result).",
			ModelAnswer: "Poor sleep can affect your ability to concentrate, and the effect on your performance can be severe.",
			Checks: []Check{
				{"can affect your", true, "✓ 'Affect' as verb", 0.5},
				{"the effect on", true, "✓ 'Effect' as noun", 0.5},
			},
		}},
	},

	{
		ID: "r_s02", Category: "spelling",
		Name:    "Their / There / They're",
		Summary: "Three homophones with different meanings: ownership (their), location (there), contraction of 'they are' (they're).",
		Explanation: `THEIR — possessive pronoun: belongs to them.
"Their car is in the driveway." "The students raised their hands."

THERE — place or filler word.
"Put it over there." "There is no excuse." "There are three reasons."

THEY'RE — contraction of 'they are.'
"They're going to the store." (= They are going to the store.)

Test for they're: expand it. If 'they are' works, write 'they're.'
Test for their: substitute 'our' or 'my.' If that works, use 'their.'
Test for there: if neither above works, use 'there.'`,
		Examples: []Example{
			{"They're going to announce their decision over there.", true, "All three forms used correctly in one sentence."},
			{"Their going to the store.", false, "Should be 'they're' (they are going)."},
			{"The team lost there best player.", false, "Should be 'their' (belonging to the team)."},
			{"They put the report over their.", false, "Should be 'there' (location)."},
		},
		Tips: []string{
			"They're = they are (apostrophe replaces the 'a').",
			"Their = ownership. Think 'their heir' — both about possession.",
			"There = location. 'Here' is inside 'there' — both about place.",
		},
		Exercises: []Exercise{{
			Instruction: "Fill in their, there, or they're:",
			Prompt:      "___ expecting us to present ___ findings over ___.",
			Hint:        "First: contraction. Second: ownership. Third: place.",
			ModelAnswer: "They're expecting us to present their findings over there.",
			Checks: []Check{
				{"they're expecting", true, "✓ 'They're' = they are", 0.35},
				{"present their findings", true, "✓ 'Their' = belonging to them", 0.35},
				{"over there", true, "✓ 'There' = location", 0.3},
			},
		}},
	},

	{
		ID: "r_s03", Category: "spelling",
		Name:    "Your vs. You're",
		Summary: "'Your' shows ownership (your book). 'You're' is a contraction of 'you are'.",
		Explanation: `YOUR — possessive pronoun: belonging to you.
"Is that your bag?" "Your work is excellent."

YOU'RE — contraction of 'you are.'
"You're going to love this." "Are you're sure?" ← wrong; "Are you sure?" ← right.

The test: expand 'you're' to 'you are.' If it sounds right, use 'you're' (with apostrophe). If it sounds wrong, use 'your' (no apostrophe).

"You're welcome." → "You are welcome." ✓ → you're
"Your welcome." → "You are welcome." ✓ → but the intended meaning is ownership of the welcome, which doesn't make sense → use you're.`,
		Examples: []Example{
			{"You're going to love the new design.", true, "Expands to 'You are going to love…' ✓"},
			{"Your going to love the new design.", false, "Should be 'you're' — 'your' shows possession, not 'you are.'"},
			{"Please send your report by Friday.", true, "'Your' = ownership (the report belongs to you)."},
			{"Please send you're report by Friday.", false, "Should be 'your' — possession, not contraction."},
		},
		Tips: []string{
			"Expand it: 'you are.' If it fits, use 'you're.' If not, use 'your.'",
			"Apostrophe = something missing. You're = You [a]re.",
		},
		Exercises: []Exercise{{
			Instruction: "Fill in your or you're:",
			Prompt:      "If ___ ready, please send ___ application today.",
			Hint:        "First: 'you are ready.' Second: the application belongs to you.",
			ModelAnswer: "If you're ready, please send your application today.",
			Checks: []Check{
				{"if you're ready", true, "✓ 'You're' = you are", 0.5},
				{"send your application", true, "✓ 'Your' = possession", 0.5},
			},
		}},
	},

	{
		ID: "r_s04", Category: "spelling",
		Name:    "Its vs. It's",
		Summary: "'Its' is the possessive pronoun (no apostrophe). 'It's' is the contraction of 'it is' or 'it has'.",
		Explanation: `This pair trips up even careful writers because possessive pronouns (his, her, its, our, their) never take apostrophes — only contractions do.

ITS — possessive: belonging to it.
"The dog wagged its tail." "The company lost its biggest client."

IT'S — contraction: it is OR it has.
"It's raining." (It is raining.) "It's been a long week." (It has been a long week.)

Test: expand to 'it is' or 'it has.' If it works, use 'it's.' If not, use 'its.'`,
		Examples: []Example{
			{"The cat knocked its bowl off the counter.", true, "'Its' = belonging to the cat. No apostrophe."},
			{"It's going to be a beautiful day.", true, "Expands to 'It is going to be…' ✓"},
			{"The company revised it's strategy.", false, "'Its' needed — possession, not a contraction."},
			{"Its been three weeks since the launch.", false, "Expands to 'It is been' — wrong. Should be 'It's been' (it has been)."},
		},
		Tips: []string{
			"'It's' = 'it is' or 'it has.' Apostrophe = something is missing.",
			"His, her, its, our, their — no apostrophe, ever. They are already possessive.",
		},
		Exercises: []Exercise{{
			Instruction: "Fill in its or it's:",
			Prompt:      "___ clear that the project has lost ___ momentum.",
			Hint:        "First: 'it is clear.' Second: the momentum belongs to the project.",
			ModelAnswer: "It's clear that the project has lost its momentum.",
			Checks: []Check{
				{"it's clear", true, "✓ 'It's' = it is", 0.5},
				{"lost its momentum", true, "✓ 'Its' = possession, no apostrophe", 0.5},
			},
		}},
	},

	{
		ID: "r_s05", Category: "spelling",
		Name:    "Complement vs. Compliment",
		Summary: "'Complement' means something that completes or pairs well. 'Compliment' means praise or a flattering remark.",
		Explanation: `COMPLEMENT (verb/noun): to complete, enhance, or go well with something.
"The wine complements the cheese perfectly." (= pairs well with)
"A scarf would be a nice complement to that coat." (= something that completes the look)
"We have a full complement of staff." (= a complete set)

COMPLIMENT (verb/noun): to say something nice; a flattering remark.
"She complimented him on his presentation."
"He received many compliments after the speech."

Memory trick: compLEment = compLEte (both have 'le'). compLIment = flatter (think 'I like it').`,
		Examples: []Example{
			{"The sauce complements the pasta beautifully.", true, "Complement = enhances/pairs well with."},
			{"The sauce compliments the pasta beautifully.", false, "Sauces cannot give verbal praise. Use 'complements.'"},
			{"She received a sincere compliment from her manager.", true, "Compliment = verbal praise."},
			{"She received a sincere complement from her manager.", false, "A complement is something that completes. Use 'compliment' for praise."},
		},
		Tips: []string{
			"compLEment = compLEte. If it means 'goes with' or 'completes,' use compLEment.",
			"compLIment = 'I Like it.' If it means praise, use compLIment.",
		},
		Exercises: []Exercise{{
			Instruction: "Choose complement or compliment:",
			Prompt:      "The bold typography _______ the minimalist design, and the client _______ the team on their work.",
			Hint:        "First: does it 'complete' the design? Second: is it verbal praise?",
			ModelAnswer: "The bold typography complements the minimalist design, and the client complimented the team on their work.",
			Checks: []Check{
				{"typography complements", true, "✓ 'Complements' = pairs well with / enhances", 0.5},
				{"client complimented", true, "✓ 'Complimented' = gave verbal praise", 0.5},
			},
		}},
	},

	{
		ID: "r_s06", Category: "spelling",
		Name:    "Then vs. Than",
		Summary: "'Then' refers to time or sequence. 'Than' is used for comparisons.",
		Explanation: `THEN — time word: at that time, next, afterward.
"We had dinner, then went for a walk."
"If you finish early, then you can leave."
"Back then, things were different."

THAN — comparison word: used with comparisons.
"She is taller than her brother."
"I'd rather read than watch TV."
"No one knows more about this than you."

These are never interchangeable. If the sentence is comparing two things, use 'than.' If it expresses sequence or time, use 'then.'`,
		Examples: []Example{
			{"She is more experienced than any other candidate.", true, "Comparison — use 'than.'"},
			{"She is more experienced then any other candidate.", false, "Not a time word here. Use 'than' for comparisons."},
			{"First we review the draft, then we submit it.", true, "Sequence — use 'then.'"},
			{"First we review the draft, than we submit it.", false, "Not a comparison. Use 'then' for sequence."},
		},
		Tips: []string{
			"Then = time (then rhymes with when). Than = comparison (than rhymes with can — 'I can do better than you can')."},
		Exercises: []Exercise{{
			Instruction: "Fill in then or than:",
			Prompt:      "The results were better ___ expected, and ___ the team celebrated.",
			Hint:        "First: comparison. Second: sequence (next).",
			ModelAnswer: "The results were better than expected, and then the team celebrated.",
			Checks: []Check{
				{"better than expected", true, "✓ 'Than' for comparison", 0.5},
				{"and then the team", true, "✓ 'Then' for sequence", 0.5},
			},
		}},
	},

	// ══════════════════════════════ SENTENCE STRUCTURE ════════════════════════

	{
		ID: "r_st01", Category: "structure",
		Name:    "Sentence Fragments",
		Summary: "A complete sentence needs a subject and a finite verb. Phrases and subordinate clauses cannot stand alone.",
		Explanation: `A sentence fragment is a group of words that is punctuated as a sentence but lacks one or more of the essential components: a subject, a finite verb, or a complete thought.

Common fragment types:
1. Missing subject: "Ran to the store." (Who ran?)
2. Missing verb: "The tired and frustrated employees." (What did they do?)
3. Subordinate clause: "Although the weather was perfect." (What happened?)
4. Participial phrase: "Walking through the park." (Who? What happened?)

Fix: either (a) connect the fragment to the adjacent sentence, or (b) add the missing element to make it complete.`,
		Examples: []Example{
			{"Although the meeting was long, we reached a decision.", true, "Subordinate clause attached to a main clause — complete sentence."},
			{"Although the meeting was long.", false, "Subordinate clause alone — fragment. Leaves the reader hanging."},
			{"A brilliant solution to a complex problem.", false, "No verb. What happened with this solution?"},
			{"She proposed a brilliant solution to a complex problem.", true, "Subject (she) + verb (proposed) + complete thought."},
		},
		Tips: []string{
			"Ask three questions: Is there a subject? Is there a verb? Does it express a complete thought? All three must be yes.",
			"Words like 'although,' 'because,' 'if,' 'when,' 'since' signal subordinate clauses — they cannot stand alone.",
		},
		Exercises: []Exercise{{
			Instruction: "Make this fragment a complete sentence (add or attach what's missing):",
			Prompt:      "Hoping to impress the committee with her research.",
			Hint:        "This is a participial phrase — who is hoping? Add a subject and main verb.",
			ModelAnswer: "Hoping to impress the committee with her research, she prepared for weeks.",
			MinWords:    7,
			Checks: []Check{
				{"hoping to impress", true, "✓ Original phrase retained", 0.3},
				{"committee", true, "✓ Original context preserved", 0.2},
			},
		}},
	},

	{
		ID: "r_st02", Category: "structure",
		Name:    "Run-on Sentences",
		Summary: "A run-on sentence joins two or more independent clauses without proper punctuation or a conjunction.",
		Explanation: `A run-on (or fused sentence) occurs when two independent clauses are joined without any punctuation or connecting word. A comma splice (joining with only a comma) is a related error.

Four fixes:
1. Period: "She was late. The meeting had already started."
2. Semicolon: "She was late; the meeting had already started."
3. Comma + coordinating conjunction (FANBOYS): "She was late, and the meeting had already started."
4. Subordinating conjunction: "By the time she arrived, the meeting had already started."

Choose the fix that best reflects the relationship between the ideas. A semicolon implies close connection; a period implies more separation.`,
		Examples: []Example{
			{"The server crashed we lost all the data.", false, "Fused sentence — no punctuation between independent clauses."},
			{"The server crashed; we lost all the data.", true, "Semicolon joins two closely related clauses."},
			{"She opened the door she stepped inside she looked around.", false, "Three fused clauses."},
			{"She opened the door, stepped inside, and looked around.", true, "Compound verb structure — correct."},
		},
		Tips: []string{
			"If you feel yourself gasping for breath while reading a sentence, it may be a run-on.",
			"Find the subject + verb pairs. If there are two complete sentences crammed together, you have a run-on.",
		},
		Exercises: []Exercise{{
			Instruction: "Fix the run-on sentence:",
			Prompt:      "The proposal was rejected the team was devastated they had worked on it for months.",
			Hint:        "Find where the independent clauses end. You may use periods, semicolons, or conjunctions.",
			ModelAnswer: "The proposal was rejected. The team was devastated; they had worked on it for months.",
			Checks: []Check{
				{"rejected.", true, "✓ First clause properly ended", 0.4},
				{"devastated;", true, "✓ Second and third clauses connected with semicolon", 0.3},
				{"rejected the team", false, "✓ Fused clauses separated", 0.3},
			},
		}},
	},

	{
		ID: "r_st03", Category: "structure",
		Name:    "Misplaced Modifiers",
		Summary: "A modifier must be placed next to the word or phrase it describes; distance causes ambiguity or absurdity.",
		Explanation: `A misplaced modifier is a word or phrase placed too far from the element it modifies, causing ambiguity or unintended meaning.

Common culprits:
• "Only": "She only eats vegetables on Mondays." (Does she only eat — not cook — them? Or only on Mondays?) → "She eats vegetables only on Mondays."
• "Almost": "He almost drove to the store every day." (He almost drove but didn't? or almost every day?) → "He drove to the store almost every day."
• "Nearly," "just," "even," "simply" — place these immediately before what they modify.

Dangling modifiers (a related error): the modifier refers to something not even in the sentence.`,
		Examples: []Example{
			{"She almost earned $100,000 last year.", false, "Did she almost earn, or did she earn almost $100,000? Ambiguous. Better: 'She earned almost $100,000.'"},
			{"She earned almost $100,000 last year.", true, "'Almost' modifies '$100,000' directly."},
			{"The patient was referred to a specialist with a rare condition.", false, "Does the specialist have the rare condition? → 'The patient with a rare condition was referred to a specialist.'"},
			{"I only eat meat on Sundays.", false, "Only eat (not cook, serve, buy)? → 'I eat meat only on Sundays.'"},
		},
		Tips: []string{
			"Place limiting modifiers (only, just, almost, nearly, even) immediately before the word they limit.",
			"Read the sentence and ask: who or what is being modified? Then move the modifier next to it.",
		},
		Exercises: []Exercise{{
			Instruction: "Move the modifier to the correct position:",
			Prompt:      "She only told three people about the surprise party.",
			Hint:        "Did she only tell (not write, text, or call)? Or did she tell only three people?",
			ModelAnswer: "She told only three people about the surprise party.",
			Checks: []Check{
				{"told only three", true, "✓ 'Only' placed immediately before what it limits", 0.8},
				{"only told", false, "✓ Misplaced 'only' removed from before verb", 0.2},
			},
		}},
	},

	{
		ID: "r_st04", Category: "structure",
		Name:    "Parallel Lists",
		Summary: "Every item in a list must use the same grammatical form — nouns with nouns, verbs with verbs, phrases with phrases.",
		Explanation: `Faulty parallelism disrupts the rhythm of a sentence and confuses readers. In a list, every element must belong to the same grammatical category.

Non-parallel: "She is responsible for hiring, to manage budgets, and the training of staff."
Parallel (gerunds): "She is responsible for hiring, managing budgets, and training staff."
Parallel (nouns): "She is responsible for recruitment, budget management, and staff training."

Parallelism extends to:
• Paired elements (both/and, not only/but also, either/or)
• Comparisons ("Reading is more rewarding than to watch TV" → "...than watching TV")
• Outlines and bullet points (all fragments or all complete sentences — not mixed)`,
		Examples: []Example{
			{"The job requires attention to detail, teamwork, and communicating clearly.", false, "Mixes nouns and a gerund phrase."},
			{"The job requires attention to detail, teamwork, and clear communication.", true, "All nouns — parallel."},
			{"He not only speaks French but also writing Spanish.", false, "'Not only X but also Y' requires the same form: 'not only speaks but also writes.'"},
			{"He not only speaks French but also writes Spanish.", true, "Both verbs — parallel."},
		},
		Tips: []string{
			"For each item in a list, ask: what part of speech is this? They should all match.",
			"Bullet points in documents must be parallel: all start with a verb, or all are noun phrases — not a mix."},
		Exercises: []Exercise{{
			Instruction: "Rewrite to make the list parallel:",
			Prompt:      "Good writers read widely, they practice constantly, and showing patience with revision.",
			Hint:        "Choose one form for all three items. Try: 'read, practice, and show.'",
			ModelAnswer: "Good writers read widely, practice constantly, and show patience with revision.",
			Checks: []Check{
				{"read widely", true, "✓ First element: simple verb", 0.3},
				{"practice constantly", true, "✓ Second element: simple verb", 0.3},
				{"show patience", true, "✓ Third element: simple verb", 0.3},
				{"they practice", false, "✓ Unnecessary subject 'they' removed", 0.1},
			},
		}},
	},

	{
		ID: "r_st05", Category: "structure",
		Name:    "Cutting Wordiness",
		Summary: "Remove empty phrases and redundant words that add length without adding meaning.",
		Explanation: `Wordy writing buries your ideas in unnecessary words. Readers have to work harder and the message is diluted.

Common wordy phrases and their lean replacements:
• "due to the fact that" → "because"
• "in the event that" → "if"
• "at this point in time" → "now"
• "in spite of the fact that" → "although"
• "for the purpose of" → "to"
• "on a daily basis" → "daily"
• "in the near future" → "soon"
• "make a decision" → "decide"
• "is able to" → "can"
• "in my opinion, I believe" → just state the belief

Also cut redundancies: "absolutely essential," "completely finished," "end result," "future plans," "past history."`,
		Examples: []Example{
			{"Due to the fact that it rained, we stayed inside.", false, "Wordy. 'Due to the fact that' = 'because.'"},
			{"Because it rained, we stayed inside.", true, "Concise and clear."},
			{"The end result was a total failure.", false, "'End result' is redundant — 'result' implies end. 'Total failure' — drop 'total.'"},
			{"The result was a failure.", true, "Clean and direct."},
		},
		Tips: []string{
			"If a phrase can be replaced by one word, replace it.",
			"Read aloud. If you'd never say it in conversation, cut it.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite this sentence to remove wordiness:",
			Prompt:      "Due to the fact that the system is not able to process requests at this point in time, please try again in the near future.",
			Hint:        "Replace each wordy phrase: 'due to the fact that'→'because', 'is not able to'→'cannot', 'at this point in time'→'now', 'in the near future'→'soon'.",
			ModelAnswer: "Because the system cannot process requests now, please try again soon.",
			Checks: []Check{
				{"due to the fact that", false, "✓ Wordy phrase replaced", 0.25},
				{"is not able to", false, "✓ 'Is not able to' replaced with 'cannot'", 0.25},
				{"at this point in time", false, "✓ Wordy phrase replaced", 0.25},
				{"in the near future", false, "✓ 'In the near future' replaced with 'soon'", 0.25},
			},
		}},
	},

	{
		ID: "r_st06", Category: "structure",
		Name:    "Sentence Combining",
		Summary: "Combine short, choppy sentences into longer, more sophisticated ones using coordination, subordination, or relative clauses.",
		Explanation: `Choppy sentences can make writing feel jerky and immature. Varying sentence length and combining related ideas creates better flow and shows the relationship between ideas.

Techniques:
1. Coordination (and, but, so, or): "She worked late. She finished the project." → "She worked late, so she finished the project."
2. Subordination: "The storm hit. We lost power." → "When the storm hit, we lost power."
3. Relative clauses: "The report was submitted. It contained errors." → "The report, which contained errors, was submitted."
4. Participial phrases: "She studied hard. She passed the exam." → "Having studied hard, she passed the exam."`,
		Examples: []Example{
			{"He was tired. He was hungry. He kept working.", false, "Choppy — three short, disconnected sentences."},
			{"Though tired and hungry, he kept working.", true, "Subordinate clause + main clause — sophisticated and fluid."},
			{"The car was old. It still ran well.", false, "Choppy."},
			{"Although the car was old, it still ran well.", true, "Subordination shows the contrast clearly."},
		},
		Tips: []string{
			"Look for adjacent sentences that share a subject or show cause and effect, contrast, or sequence — those are candidates for combining.",
			"Use subordinating conjunctions (although, because, when, while, since) to show the relationship between ideas.",
		},
		Exercises: []Exercise{{
			Instruction: "Combine these two sentences into one:",
			Prompt:      "The documentary won three awards. It had a modest budget.",
			Hint:        "The budget and the awards are in contrast. Try 'although' or 'despite.'",
			ModelAnswer: "Although it had a modest budget, the documentary won three awards.",
			MinWords:    8,
			Checks: []Check{
				{"won three awards", true, "✓ Award detail retained", 0.3},
				{"budget", true, "✓ Budget detail retained", 0.3},
				{"although", true, "✓ Contrast expressed with subordinating conjunction", 0.4},
			},
		}},
	},

	// ═══════════════════════════ WRITING BEST PRACTICES ══════════════════════

	{
		ID: "r_bp01", Category: "practices",
		Name:    "Avoiding Clichés",
		Summary: "Clichés are exhausted phrases that have lost their impact through overuse. Replace them with fresh, specific language.",
		Explanation: `A cliché is a phrase so familiar that it no longer carries meaning — it slides past the reader without registering. Common examples:
"at the end of the day," "think outside the box," "low-hanging fruit," "hit the ground running," "move the needle," "game changer," "circle back," "bandwidth," "synergy," "going forward," "take it to the next level."

The problem: clichés substitute for actual thought. They're vague substitutes for specific meaning.

The fix: ask what you actually mean and say it directly and specifically.
Cliché: "We need to think outside the box."
Specific: "We need to consider approaches our competitors haven't tried."`,
		Examples: []Example{
			{"At the end of the day, we're all in this together.", false, "Two clichés in one sentence. What does this actually say?"},
			{"Ultimately, our goals are shared.", true, "Direct and clear."},
			{"The new manager hit the ground running.", false, "Cliché — vague. What specifically did she do?"},
			{"Within her first week, the new manager had reorganized the team's workflow and cut meeting time by half.", true, "Specific — shows rather than tells."},
		},
		Tips: []string{
			"If you've heard the phrase a hundred times, don't use it. Find the precise meaning behind it and write that.",
			"Ask: what do I actually mean? Write that instead of the shorthand phrase.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite without using any clichés:",
			Prompt:      "Going forward, we need to think outside the box and hit the ground running to move the needle.",
			Hint:        "What do these phrases actually mean in a real context? What specific actions are being requested?",
			ModelAnswer: "Starting now, we need creative approaches and fast execution to achieve measurable results.",
			Checks: []Check{
				{"going forward", false, "✓ Cliché 'going forward' removed", 0.25},
				{"outside the box", false, "✓ Cliché 'outside the box' removed", 0.25},
				{"hit the ground running", false, "✓ Cliché 'hit the ground running' removed", 0.25},
				{"move the needle", false, "✓ Cliché 'move the needle' removed", 0.25},
			},
		}},
	},

	{
		ID: "r_bp02", Category: "practices",
		Name:    "Simple Word Choice",
		Summary: "Prefer plain, direct words over unnecessarily complex synonyms. Use the simplest word that conveys your meaning.",
		Explanation: `Using long, complex words when simple ones will do — often called "purple prose" or "gobbledygook" — obscures meaning rather than conveying intelligence.

Common replacements:
• utilize → use
• facilitate → help, enable
• endeavour → try
• implement → do, put in place
• commence → start, begin
• terminate → end, fire
• in order to → to
• subsequent to → after
• prior to → before
• with regard to → about

The goal of writing is communication, not impressiveness. George Orwell's rule: "Never use a long word where a short one will do."`,
		Examples: []Example{
			{"Please use the form to complete your registration.", true, "Clear and direct."},
			{"Please utilize the form to facilitate your registration.", false, "'Utilize' and 'facilitate' add no meaning over 'use' and 'complete.'"},
			{"The company ended the contract.", true, "Simple and direct."},
			{"The company effectuated the termination of the contractual agreement.", false, "Four words become one unnecessary complexity."},
		},
		Tips: []string{
			"If a simpler word exists and means the same thing, use it.",
			"Read aloud: if you'd never say it in conversation, consider whether it belongs in writing.",
		},
		Exercises: []Exercise{{
			Instruction: "Simplify the vocabulary in this sentence:",
			Prompt:      "We endeavour to facilitate effective utilization of all available resources in order to commence operations.",
			Hint:        "endeavour→try, facilitate→help, utilization→use, in order to→to, commence→start.",
			ModelAnswer: "We try to help effectively use all available resources to start operations.",
			Checks: []Check{
				{"endeavour", false, "✓ 'Endeavour' simplified", 0.2},
				{"facilitate", false, "✓ 'Facilitate' simplified", 0.2},
				{"utilization", false, "✓ 'Utilization' simplified", 0.2},
				{"in order to", false, "✓ 'In order to' simplified to 'to'", 0.2},
				{"commence", false, "✓ 'Commence' simplified", 0.2},
			},
		}},
	},

	{
		ID: "r_bp03", Category: "practices",
		Name:    "Specific, Vivid Language",
		Summary: "Replace vague, generic words with specific nouns and precise verbs. Specificity creates vivid, memorable writing.",
		Explanation: `Vague writing tells; specific writing shows.

Vague nouns → specific nouns: "animal" → "falcon," "vehicle" → "rusted pickup truck," "person" → "my grandmother"

Vague verbs → precise verbs: "said" → "whispered," "walked" → "limped," "went" → "bolted," "ate" → "devoured"

Vague adjectives → specific details: "The room was messy" → "Takeout boxes covered the floor; three broken lamps listed against the wall."

The secret is sensory detail — what the reader can see, hear, smell, taste, or touch. Abstract labels ("She was nervous") tell the reader what to think; sensory detail ("Her hands trembled as she adjusted the mic") lets them experience it.`,
		Examples: []Example{
			{"The old dog made a noise in the garden.", false, "Vague: what dog? what noise? what kind of garden?"},
			{"The grey-muzzled hound bayed at the rising moon from the overgrown back yard.", true, "Specific breed, specific action, specific setting."},
			{"He got into his car and left.", false, "Every word is generic."},
			{"He slammed the car door and accelerated into the fog.", true, "Specific action verbs create a vivid picture."},
		},
		Tips: []string{
			"Replace every form of 'to be' and 'to have' you can with an active, specific verb.",
			"Ask: what exactly does this look like? What sound does it make? What is it called precisely?",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite with specific, vivid language (replace vague words):",
			Prompt:      "The person walked to the place and got a thing.",
			Hint:        "Give the person a role or name, make the place specific, make the action precise, name the thing.",
			ModelAnswer: "The journalist strode into the courthouse and retrieved a stack of trial transcripts.",
			MinWords:    8,
			Checks: []Check{
				{"walked", false, "✓ Vague 'walked' replaced with precise verb", 0.3},
				{"person", false, "✓ Vague 'person' replaced with specific role or name", 0.3},
				{"thing", false, "✓ Vague 'thing' replaced with specific noun", 0.4},
			},
		}},
	},

	{
		ID: "r_bp04", Category: "practices",
		Name:    "Avoiding Wordiness",
		Summary: "Remove empty intensifiers, redundant qualifiers, and hedging language that pad your writing without adding meaning.",
		Explanation: `Wordy writing comes in many forms beyond just using long phrases. Common traps:

1. Empty intensifiers: "very unique" (unique is absolute), "absolutely essential" (essential is absolute), "completely destroyed."
2. Hedging: "it seems as though," "in a sense," "kind of," "sort of," "somewhat" — unless you genuinely need to qualify.
3. Throat-clearing openers: "It is important to note that…," "It should be pointed out that…" → just say the thing.
4. "The fact that": "The fact that she resigned surprised everyone." → "Her resignation surprised everyone."
5. "There is/are" constructions: "There are three problems that need addressing." → "Three problems need addressing."`,
		Examples: []Example{
			{"There are many problems that exist in the current system.", false, "Wordy opener + redundant 'that exist.'"},
			{"The current system has many problems.", true, "Direct and active."},
			{"It is absolutely essential that all employees complete the training.", false, "'It is' opener + 'absolutely essential' (essential is already absolute)."},
			{"All employees must complete the training.", true, "Nine words instead of fifteen — same meaning."},
		},
		Tips: []string{
			"'There is/are' and 'It is/was' at the start of a sentence almost always signal wordiness.",
			"'The fact that' can always be cut: 'The fact that he lied' → 'His lie' or 'That he lied.'",
		},
		Exercises: []Exercise{{
			Instruction: "Cut the wordiness from this sentence:",
			Prompt:      "It is absolutely essential that there is a very clear understanding of the fact that deadlines must be met.",
			Hint:        "Remove 'It is', 'absolutely', 'there is', 'very', 'the fact that'. What's left is the core message.",
			ModelAnswer: "Deadlines must be met — and everyone must understand this clearly.",
			Checks: []Check{
				{"absolutely", false, "✓ Empty intensifier removed", 0.2},
				{"it is", false, "✓ Weak 'it is' opener removed", 0.2},
				{"there is", false, "✓ 'There is' construction removed", 0.2},
				{"the fact that", false, "✓ 'The fact that' removed", 0.2},
				{"very clear", false, "✓ 'Very' removed", 0.2},
			},
		}},
	},

	{
		ID: "r_bp05", Category: "practices",
		Name:    "Varying Sentence Length",
		Summary: "Mix short and long sentences to create rhythm, emphasize key points, and keep readers engaged.",
		Explanation: `Writing composed entirely of long, complex sentences exhausts readers. Writing composed entirely of short sentences feels choppy and simplistic. Varied sentence length creates rhythm and allows you to control emphasis.

Short sentences: great for emphasis, punchlines, dramatic moments, transitions.
"She won. Finally."
"He lied."

Long sentences: good for flowing descriptions, complex arguments, building tension.

A powerful technique: build tension with longer sentences and then deliver the punch in a short one.

"She had prepared for months, rehearsed every scenario, memorized every fact — and when the moment came, she froze."`,
		Examples: []Example{
			{"She ran. She fell. She got up. She ran again. She won.", false, "Monotonous short sentences — no rhythm or emphasis."},
			{"She ran. She fell. But she got up, and — refusing to stop — she crossed the finish line first.", true, "Mix of short and long; short sentence for emphasis."},
			{"Although the journey had been long and filled with countless setbacks that would have discouraged less persistent people, she persevered through each obstacle, learning from every failure and growing stronger with each challenge until, finally, she achieved the success she had sought for so many difficult and rewarding years.", false, "One endless sentence — exhausting."},
			{"The journey was long and full of setbacks. She persevered through each one, learning from every failure. Finally, she succeeded.", true, "Varied length; final short sentence gives weight to 'finally.'"},
		},
		Tips: []string{
			"After writing a paragraph, count your sentences by length: short (1-7 words), medium (8-20), long (21+). Aim for a mix.",
			"Use a short sentence after a long one for maximum impact — it lands like a full stop on an idea.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite varying the sentence length for better rhythm:",
			Prompt:      "She worked hard. She studied every day. She practiced her skills. She improved steadily. She succeeded.",
			Hint:        "Combine some sentences, keep at least one short for impact at the end.",
			ModelAnswer: "She worked hard, studying every day and practicing her skills. She improved steadily. She succeeded.",
			MinWords:    10,
			Checks: []Check{
				{"she succeeded", true, "✓ Short final sentence preserved for impact", 0.4},
				{"studied every day. she practiced", false, "✓ Choppy sequence reduced", 0.3},
			},
		}},
	},

	{
		ID: "r_bp06", Category: "practices",
		Name:    "Formal vs. Informal Tone",
		Summary: "Match your tone to your audience and context. Formal writing uses precise language, avoids slang and contractions, and maintains objectivity.",
		Explanation: `Formal writing (academic papers, business reports, professional emails) requires:
• No slang or colloquialisms ("basically," "pretty much," "kind of," "you know")
• Avoid contractions (write "do not" instead of "don't," "it is" instead of "it's")
• First person used sparingly (avoid "I think," "I believe" in academic writing — just make the assertion)
• Precise, measured vocabulary
• No exclamation marks for enthusiasm
• Third-person or neutral perspective

Informal writing (casual emails, social media, personal essays) allows contractions, first person, conversational phrases, and personality.

The key is knowing which register fits your context and being consistent.`,
		Examples: []Example{
			{"Climate change presents significant risks to global food security.", true, "Formal: precise, no contractions, objective."},
			{"Climate change is basically a really huge problem for like, food and stuff.", false, "Informal/sloppy: slang, vague, conversational filler."},
			{"The results don't support the initial hypothesis.", false, "Contraction ('don't') inappropriate in formal academic writing."},
			{"The results do not support the initial hypothesis.", true, "Formal: no contraction, direct statement."},
		},
		Tips: []string{
			"For formal writing, ctrl+find every contraction and expand it. Remove 'basically,' 'pretty,' 'kind of.'",
			"Ask: would this sentence appear in a published journal or respected newspaper? If not, adjust.",
		},
		Exercises: []Exercise{{
			Instruction: "Rewrite in a formal register:",
			Prompt:      "So basically, the data doesn't really show what we thought it would, which is kind of a problem.",
			Hint:        "Remove: 'So basically,' 'doesn't' (expand it), 'really,' 'kind of.' Make a direct, objective statement.",
			ModelAnswer: "The data does not support the initial hypothesis, which presents a significant challenge.",
			Checks: []Check{
				{"basically", false, "✓ 'Basically' removed", 0.2},
				{"doesn't", false, "✓ Contraction expanded", 0.2},
				{"really", false, "✓ Filler 'really' removed", 0.2},
				{"kind of", false, "✓ 'Kind of' removed", 0.2},
				{"does not", true, "✓ Contraction expanded to 'does not'", 0.2},
			},
		}},
	},
}
