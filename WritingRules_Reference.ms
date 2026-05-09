.\" Writing Rules Reference Guide — groff ms source
.\" Build: groff -ms -Tpdf WritingRules_Reference.ms > WritingRules_Reference.pdf
.\"
.\" ── Page geometry ──────────────────────────────────────────────────────────────
.nr PD 0.35v
.nr PS 11
.nr VS 14
.nr LL 6.5i
.nr LT 6.5i
.nr HM 1i
.nr FM 1i
.nr PO 1i
.\"
.\" ── Macro: rule entry block ─────────────────────────────────────────────────────
.de RULE
.NH 2
\\$1
..
.de CAT
.LP
.I "Category: \\$1"
..
.de SUM
.LP
.B "Summary: "
\\$1
..
.de SEC
.LP
.B "\\$1"
..
.\" ── Title ────────────────────────────────────────────────────────────────────
.TL
Writing Rules
.br
\s[16]Complete Reference Guide\s0
.AU
Writing Rules Practice App
.AI
34 Rules \(em 5 Categories \(em Exercises & Evaluation
.AB
This reference guide documents all 34 writing rules covered by the Writing Rules
practice application. Each rule includes a plain-language explanation, annotated
good and bad examples, practical tips, and a description of the associated
writing exercise. Rules are grouped into five categories: Punctuation,
Grammar, Spelling, Sentence Structure, and Writing Best Practices.
.AE
.\"
.\" ════════════════════════════════════════════════════════════════════════════
.\" SECTION 1: PUNCTUATION
.\" ════════════════════════════════════════════════════════════════════════════
.NH 1
Punctuation
.PP
Punctuation marks are the traffic signals of written language.
Used correctly, they eliminate ambiguity, control pace, and guide the reader
through complex ideas. This section covers eight of the most important and
most frequently misused punctuation rules.
.\"
.\" ─── Rule P1 ────────────────────────────────────────────────────────────────
.RULE "The Oxford Comma"
.CAT "Punctuation"
.SUM "Use a comma before \(oqand\(cq or \(oqor\(cq in a series of three or more items to prevent ambiguity."
.SEC "Explanation"
.PP
The Oxford comma (also called the serial comma) is placed immediately before the
coordinating conjunction in a series of three or more items. Without it, the final two
items can appear to be a single unit, sometimes producing unintentionally comical or
misleading results.
.PP
Style guides disagree: The Chicago Manual of Style recommends the Oxford comma; AP style
traditionally omits it in simple lists. In formal, academic, or technical writing, using
it consistently is the safer choice. It never creates ambiguity \(em it can only remove it.
.SEC "Examples"
.RS
.IP "[OK]" 8
We invited the professor, a poet, and a musician.
.br
.I "(Three distinct guests; no confusion.)"
.IP "[NO]" 8
We invited the professor, a poet and a musician.
.br
.I "(Reads as if the poet and musician are one person.)"
.IP "[OK]" 8
I love my parents, Lady Gaga, and Humpty Dumpty.
.br
.I "(Oxford comma keeps the list unambiguous.)"
.IP "[NO]" 8
I love my parents, Lady Gaga and Humpty Dumpty.
.br
.I "(Suggests Lady Gaga and Humpty Dumpty might be the parents.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
When in doubt, add the comma \(em it is never wrong to use it.
.IP \(bu 4
Ask: could the last two items be misread as a pair? If yes, add the Oxford comma.
.RE
.SEC "Exercise"
.RS
.PP
.I "Add the Oxford comma to correct this sentence:"
.LP
\fIShe packed sunscreen a hat and a water bottle.\fR
.LP
Correct answer: \fBShe packed sunscreen, a hat, and a water bottle.\fR
.RE
.\"
.\" ─── Rule P2 ────────────────────────────────────────────────────────────────
.RULE "Apostrophes: Possessive vs. Contraction"
.CAT "Punctuation"
.SUM "Apostrophes mark ownership (dog\(aqs) or missing letters in contractions (don\(aqt). They are never used to form plurals."
.SEC "Explanation"
.PP
Apostrophes have two jobs: (1) showing possession, and (2) marking the omission of
letters in contractions.
.PP
For singular possessives, add apostrophe + s: \fIthe cat\(aqs bowl\fR, \fIthe boss\(aqs office\fR.
For plural nouns ending in s, add only an apostrophe: \fIthe students\(aq books\fR.
For irregular plurals (children, men), add apostrophe + s: \fIthe children\(aqs toys\fR.
.PP
Contractions: \fIit\(aqs\fR = it is, \fIthey\(aqre\fR = they are, \fIyou\(aqre\fR = you are, \fIdon\(aqt\fR = do not.
.PP
The most common error is the \(lqgrocer\(aqs apostrophe\(rq \(em using an apostrophe to form a
simple plural: \(lqapple\(aqs for sale\(rq is wrong. Plurals never need apostrophes.
.SEC "Examples"
.RS
.IP "[OK]" 8
The team\(aqs victory was unexpected.
.br
.I "(Singular possessive: one team.)"
.IP "[OK]" 8
The teams\(aq scores were posted.
.br
.I "(Plural possessive: multiple teams.)"
.IP "[NO]" 8
The dog\(aqs were barking all night.
.br
.I "(Apostrophe used incorrectly to form a plural.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Test contractions: expand them. If \(lqit is\(rq fits, write \(lqit\(aqs\(rq. If not, write \(lqits\(rq.
.IP \(bu 4
Never use an apostrophe to make a word plural (no: \(lqthe 1980\(aqs\(rq; yes: \(lqthe 1980s\(rq).
.RE
.SEC "Exercise"
.RS
.I "Correct the apostrophe error:"
.LP
\fIThe companys policy is to review all employees performance each year.\fR
.LP
Correct answer: \fBThe company\(aqs policy is to review all employees\(aq performance each year.\fR
.RE
.\"
.\" ─── Rule P3 ────────────────────────────────────────────────────────────────
.RULE "Semicolons"
.CAT "Punctuation"
.SUM "A semicolon joins two closely related independent clauses without a coordinating conjunction."
.SEC "Explanation"
.PP
A semicolon (;) is stronger than a comma but weaker than a period. It signals that two
independent clauses are so closely related in meaning that a full stop would feel too abrupt.
.PP
.B "Rule 1"
\(em Between independent clauses: \(lqShe worked hard; she succeeded.\(rq
.br
.B "Rule 2"
\(em With conjunctive adverbs: \(lqHe was exhausted; however, he finished the race.\(rq
(Semicolon before; comma after the adverb.)
.br
.B "Rule 3"
\(em In complex lists: when list items contain commas, use semicolons to separate them:
\(lqWe visited Paris, France; Rome, Italy; and Madrid, Spain.\(rq
.PP
Do NOT use a semicolon before a subordinating conjunction (because, although, since)
or before a phrase that cannot stand alone.
.SEC "Examples"
.RS
.IP "[OK]" 8
The deadline is Friday; I need to start today.
.br
.I "(Two independent clauses, closely related.)"
.IP "[NO]" 8
She was tired; but she kept going.
.br
.I "(Don\(aqt use semicolon + coordinating conjunction. Use a comma.)"
.IP "[OK]" 8
We hired writers from Austin, Texas; Denver, Colorado; and Boston, Massachusetts.
.br
.I "(Semicolons in a complex list.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Both sides of a semicolon must be able to stand alone as a complete sentence.
.IP \(bu 4
Think of it as a \(lqsoft period\(rq \(em it links, rather than separates.
.RE
.SEC "Exercise"
.RS
.I "Join these two sentences with a semicolon (do not use \(oqand\(cq or \(oqbut\(cq):"
.LP
\fIThe storm knocked out the power. We lit candles and continued working.\fR
.LP
Correct answer: \fBThe storm knocked out the power; we lit candles and continued working.\fR
.RE
.\"
.\" ─── Rule P4 ────────────────────────────────────────────────────────────────
.RULE "Colons"
.CAT "Punctuation"
.SUM "A colon introduces a list, explanation, or quotation \(em but only after a complete independent clause."
.SEC "Explanation"
.PP
A colon (:) says \(lqwhat follows explains or illustrates what came before.\(rq
It must be preceded by a grammatically complete independent clause \(em never by a verb or preposition.
.PP
.B "Correct uses:"
introducing a list (\(lqBring three items: a pen, paper, and your ID.\(rq);
introducing an explanation (\(lqThere was one problem: the budget was gone.\(rq);
introducing a long quotation in formal writing;
between a title and subtitle.
.PP
.B "Wrong uses:"
after a verb (\(lqShe needed: milk, eggs, and butter.\(rq);
after a preposition (\(lqWe talked about: grammar and punctuation.\(rq).
.SEC "Examples"
.RS
.IP "[OK]" 8
He had one goal: to finish the marathon.
.br
.I "(Complete clause before the colon; explanation after.)"
.IP "[NO]" 8
She brought: cheese, wine, and crackers.
.br
.I "(Colon after a verb \(em wrong. Remove the colon.)"
.IP "[OK]" 8
Remember this: talent without effort means nothing.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Test: could you replace the colon with \(lqnamely\(rq or \(lqwhich is\(rq? If yes, it probably works.
.IP \(bu 4
Cover the colon and everything after. Is what remains a complete sentence? If not, remove the colon.
.RE
.SEC "Exercise"
.RS
.I "Add a colon in the correct position:"
.LP
\fIThe package contained three items a manual a power cord and a warranty card.\fR
.LP
Correct answer: \fBThe package contained three items: a manual, a power cord, and a warranty card.\fR
.RE
.\"
.\" ─── Rule P5 ────────────────────────────────────────────────────────────────
.RULE "Em Dashes"
.CAT "Punctuation"
.SUM "An em dash (\(em) sets off information with stronger emphasis than a comma or parenthesis."
.SEC "Explanation"
.PP
The em dash (\(em) is the longest of the three dashes. It has no spaces on either side
in American English.
.PP
.B "Uses:"
(1) Emphasis or interruption: \(lqShe finally arrived\(emtwo hours late.\(rq
(2) Setting off a phrase (like parentheses, but stronger): \(lqThe result\(emafter months of work\(emwas disappointing.\(rq
(3) Abrupt break in dialogue: \(lq\(oqI never meant to\(em\(cq she stopped herself.\(rq
(4) Introducing a summary: \(lqHard work, persistence, sacrifice\(emthese are the ingredients of success.\(rq
.PP
.B "Don\(aqt confuse with:"
hyphen (-) which joins words (well-known, twenty-three); or en dash (\(en) which marks ranges (pages 10\(en20).
.SEC "Examples"
.RS
.IP "[OK]" 8
The decision\(emand it was a difficult one\(emchanged everything.
.IP "[NO]" 8
She was right - and I had to admit it.
.br
.I "(Hyphen used instead of em dash. Use \(em with no spaces.)"
.IP "[NO]" 8
He won the award \(en finally.
.br
.I "(En dash used instead of em dash.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Mac: Option+Shift+Minus. Windows: Alt+0151. Most word processors auto-convert two hyphens.
.IP \(bu 4
No spaces around an em dash in American English.
.RE
.SEC "Exercise"
.RS
.I "Replace the parentheses with em dashes:"
.LP
\fIThe campaign (which had lasted six months) finally ended.\fR
.LP
Correct answer: \fBThe campaign\(emwhich had lasted six months\(emfinally ended.\fR
.RE
.\"
.\" ─── Rule P6 ────────────────────────────────────────────────────────────────
.RULE "Comma Splices"
.CAT "Punctuation"
.SUM "A comma splice incorrectly joins two independent clauses with only a comma."
.SEC "Explanation"
.PP
A comma splice occurs when two complete sentences are joined with just a comma \(em without
a coordinating conjunction (and, but, or, nor, for, yet, so). It is one of the most common
punctuation errors in English.
.PP
.B "Four ways to fix a comma splice:"
(1) Period: \(lqI was tired. I went to bed.\(rq
(2) Semicolon: \(lqI was tired; I went to bed.\(rq
(3) Comma + coordinating conjunction: \(lqI was tired, so I went to bed.\(rq
(4) Subordinating conjunction: \(lqBecause I was tired, I went to bed.\(rq
.SEC "Examples"
.RS
.IP "[NO]" 8
She finished the report, she submitted it early.
.br
.I "(Comma splice \(em two independent clauses with only a comma.)"
.IP "[OK]" 8
She finished the report; she submitted it early.
.IP "[OK]" 8
She finished the report, and she submitted it early.
.IP "[OK]" 8
She finished the report. She submitted it early.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Test: can each side of the comma stand alone as a sentence? If yes, a comma alone is not enough.
.IP \(bu 4
FANBOYS = For And Nor But Or Yet So \(em the only conjunctions that can pair with a comma to join sentences.
.RE
.SEC "Exercise"
.RS
.I "Fix the comma splice (any valid method):"
.LP
\fIThe meeting ran long, nobody got to finish presenting.\fR
.LP
Correct answer: \fBThe meeting ran long; nobody got to finish presenting.\fR
.RE
.\"
.\" ─── Rule P7 ────────────────────────────────────────────────────────────────
.RULE "Introductory Commas"
.CAT "Punctuation"
.SUM "Use a comma after an introductory word, phrase, or clause that precedes the main clause."
.SEC "Explanation"
.PP
When a sentence begins with an introductory element \(em a word (Nevertheless, However),
a phrase (In the morning, After dinner), or a subordinate clause (Although she was tired,
When the phone rang) \(em a comma should follow it before the main clause.
.PP
The comma signals where the introductory material ends and the main idea begins. Without it,
readers may initially misparse the sentence. Short prepositional phrases are sometimes
acceptable without a comma, but adding one is always safe.
.SEC "Examples"
.RS
.IP "[OK]" 8
After the long meeting, we went for coffee.
.br
.I "(Comma after introductory prepositional phrase.)"
.IP "[NO]" 8
After the long meeting we went for coffee.
.br
.I "(Missing comma \(em reader initially reads \(oqmeeting we\(cq as a unit.)"
.IP "[OK]" 8
Although it was raining, the match continued.
.IP "[NO]" 8
However the results were inconclusive.
.br
.I "(Missing comma after \(oqHowever\(cq.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Find the subject of the main clause. Everything before it that isn\(aqt the subject
probably needs a comma after it.
.IP \(bu 4
\(lqHowever,\(rq \(lqTherefore,\(rq \(lqMeanwhile,\(rq \(lqFurthermore\(rq \(em these almost always need a comma after them.
.RE
.SEC "Exercise"
.RS
.I "Add the missing comma:"
.LP
\fIDespite the setbacks the team delivered the project on time.\fR
.LP
Correct answer: \fBDespite the setbacks, the team delivered the project on time.\fR
.RE
.\"
.\" ─── Rule P8 ────────────────────────────────────────────────────────────────
.RULE "Compound-Modifier Hyphens"
.CAT "Punctuation"
.SUM "Hyphenate two or more words that together modify a noun when they appear before the noun."
.SEC "Explanation"
.PP
When two or more words work together as a single adjective before a noun, they are
hyphenated to show they function as a unit: a well-known author, a fast-paced story,
a two-year contract. When the same modifiers follow the noun, hyphens are typically dropped:
\(lqThe author is well known.\(rq
.PP
.B "Common exceptions:"
If the modifier starts with -ly, no hyphen: \(lqa highly regarded expert\(rq (not \(lqhighly-regarded\(rq).
Proper nouns need no hyphen: \(lqa New York style pizza.\(rq
.SEC "Examples"
.RS
.IP "[OK]" 8
She gave a well-thought-out response.
.br
.I "(Compound modifier before noun \(em all parts hyphenated.)"
.IP "[NO]" 8
She gave a well thought out response.
.IP "[OK]" 8
Her response was well thought out.
.br
.I "(After the noun \(em no hyphens needed.)"
.IP "[NO]" 8
He is a highly-experienced surgeon.
.br
.I "(No hyphen after -ly adverbs.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Ask: are these two words acting as a single adjective?
.IP \(bu 4
Remove-the-hyphen test: \(lqa known author\(rq or \(lqa well author\(rq? Both odd \(em so they belong together: well-known author.
.RE
.SEC "Exercise"
.RS
.I "Add hyphens where needed:"
.LP
\fIShe is a highly motivated self starting employee.\fR
.LP
Correct answer: \fBShe is a highly motivated, self-starting employee.\fR
.RE
.\"
.\" ════════════════════════════════════════════════════════════════════════════
.\" SECTION 2: GRAMMAR
.\" ════════════════════════════════════════════════════════════════════════════
.NH 1
Grammar
.PP
Grammar rules govern the structure and form of words and sentences. Errors in grammar
undermine credibility and, more importantly, obscure meaning. This section covers eight
of the most commonly tested and most frequently broken grammar rules.
.\"
.\" ─── Rule G1 ────────────────────────────────────────────────────────────────
.RULE "Subject-Verb Agreement"
.CAT "Grammar"
.SUM "The verb must agree in number with its subject \(em singular subjects take singular verbs; plural subjects take plural verbs."
.SEC "Explanation"
.PP
Agreement errors happen most often when subject and verb are separated by a phrase,
or when collective nouns or indefinite pronouns are involved.
.PP
.B "Traps to watch:"
Prepositional phrases between subject and verb (\(lqThe box of chocolates was left\(rq \(em subject is
\fIbox\fR, not \fIchocolates\fR); collective nouns in American English take singular verbs (\(lqThe team
is winning.\(rq); indefinite pronouns (each, everyone, anyone, nobody) are always singular;
neither/nor and either/or: the verb agrees with the nearer subject.
.SEC "Examples"
.RS
.IP "[OK]" 8
The team of volunteers is ready.
.br
.I "(Subject is \(oqteam\(cq (singular), not \(oqvolunteers\(cq.)"
.IP "[NO]" 8
Each of the students are responsible.
.br
.I "(\(oqEach\(cq is always singular \(em use \(oqis\(cq.)"
.IP "[OK]" 8
A number of complaints were received.
.br
.I "(\(oqA number of\(cq is plural; \(oqthe number\(cq is singular.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Strip out the prepositional phrase and check agreement with just the subject.
.IP \(bu 4
\(oqEach,\(cq \(oqevery,\(cq \(oqeither,\(cq \(oqneither,\(cq \(oqanyone,\(cq \(oqeveryone,\(cq \(oqno one\(cq are always singular.
.RE
.SEC "Exercise"
.RS
.I "Fix the subject-verb agreement error:"
.LP
\fIThe quality of the reports have improved significantly this quarter.\fR
.LP
Correct answer: \fBThe quality of the reports has improved significantly this quarter.\fR
.RE
.\"
.\" ─── Rule G2 ────────────────────────────────────────────────────────────────
.RULE "Dangling Modifiers"
.CAT "Grammar"
.SUM "A participial or infinitive phrase must logically modify the subject of the main clause immediately following it."
.SEC "Explanation"
.PP
A dangling modifier is a phrase \(em usually a participial phrase (-ing or -ed at the start) \(em
that does not logically connect to the subject of the main clause.
.PP
Wrong: \(lqWalking home, the rain started.\(rq (The rain cannot walk.)
.br
Right: \(lqWalking home, I got caught in the rain.\(rq
.PP
The rule: whatever the phrase describes must be the grammatical subject of the main clause.
.SEC "Examples"
.RS
.IP "[OK]" 8
Having finished the exam, she handed in her paper.
.br
.I "(She finished the exam \(em subject matches.)"
.IP "[NO]" 8
Having finished the exam, the bell rang.
.br
.I "(The bell did not finish the exam. Dangling modifier.)"
.IP "[OK]" 8
Exhausted from the hike, we set up camp early.
.IP "[NO]" 8
Exhausted from the hike, the tent was set up.
.br
.I "(The tent was not exhausted.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Ask: who or what is doing the action in the phrase? That entity must be the sentence\(aqs subject.
.IP \(bu 4
If the participial phrase is at the start, the very next noun after the comma should be what it describes.
.RE
.SEC "Exercise"
.RS
.I "Rewrite to eliminate the dangling modifier:"
.LP
\fIDriving to work, the radio announced a traffic jam.\fR
.LP
Correct answer: \fBDriving to work, I heard the radio announce a traffic jam.\fR
.RE
.\"
.\" ─── Rule G3 ────────────────────────────────────────────────────────────────
.RULE "Pronoun Case: I vs. Me"
.CAT "Grammar"
.SUM "Use subject pronouns (I, he, she, we, they) when the pronoun is the subject; use object pronouns (me, him, her, us, them) as objects."
.SEC "Explanation"
.PP
The confusion between I and me is extremely common, especially in compound constructions.
.PP
.B "Test:"
remove the other person and see if the sentence still works.
\(lqBetween you and I\(rq \(em> \(lqBetween I\(rq \(em wrong. \(em> \(lqBetween me\(rq \(em correct.
So: \(lqbetween you and me.\(rq
.PP
Object pronouns follow: prepositions (to, for, between, with), verbs (they invited us),
and than/as comparisons when a verb is implied.
.SEC "Examples"
.RS
.IP "[OK]" 8
Between you and me, this is a secret.
.br
.I "(\(oqBetween\(cq is a preposition; use object pronoun \(oqme\(cq.)"
.IP "[NO]" 8
Between you and I, this is a secret.
.br
.I "(Common error \(em prepositions take object pronouns.)"
.IP "[OK]" 8
She is taller than I [am].
.br
.I "(\(oqThan I\(cq because the verb \(oqam\(cq is implied.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Remove the other person: \(lqHe gave it to [me/I]\(rq -> \(lqHe gave it to me.\(rq Me wins.
.IP \(bu 4
Prepositions (to, for, with, between, among, except) always take object pronouns.
.RE
.SEC "Exercise"
.RS
.I "Correct the pronoun case error:"
.LP
\fIThe manager gave the assignment to Sarah and I.\fR
.LP
Correct answer: \fBThe manager gave the assignment to Sarah and me.\fR
.RE
.\"
.\" ─── Rule G4 ────────────────────────────────────────────────────────────────
.RULE "Who vs. Whom"
.CAT "Grammar"
.SUM "\(oqWho\(cq is a subject pronoun; \(oqwhom\(cq is an object pronoun. Substitute \(oqhe/she\(cq for who, \(oqhim/her\(cq for whom."
.SEC "Explanation"
.PP
Who and whom follow the same rule as I/me: \fIwho\fR is the subject (who did it?), \fIwhom\fR is
the object (to whom? gave it to whom?).
.PP
.B "The substitution test:"
replace who/whom with \fIhe\fR or \fIhim\fR in the embedded clause. If \fIhe\fR sounds right, use \fIwho\fR.
If \fIhim\fR sounds right, use \fIwhom\fR.
.PP
Example: \(lqTo ___ did you give the report?\(rq Rearrange: \(lqYou gave the report to him.\(rq
-> him -> \fBwhom\fR.
.SEC "Examples"
.RS
.IP "[OK]" 8
She is someone whom I trust completely.
.br
.I "(\(oqI trust her\(cq -> her -> whom.)"
.IP "[NO]" 8
She is someone who I trust completely.
.br
.I "(Should be \(oqwhom\(cq \(em I trust her, not she.)"
.IP "[OK]" 8
Whom should I contact?
.br
.I "(I should contact him -> him -> whom.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
He/she = who. Him/her = whom. (\(oqHim\(cq and \(oqwhom\(cq both end in m.)
.IP \(bu 4
Rearrange the clause so subject comes first, then test with he/him.
.RE
.SEC "Exercise"
.RS
.I "Fill in who or whom correctly:"
.LP
\fIThe candidate ___ we hired has already impressed the team.\fR
.LP
Correct answer: \fBThe candidate whom we hired has already impressed the team.\fR
.RE
.\"
.\" ─── Rule G5 ────────────────────────────────────────────────────────────────
.RULE "Parallel Structure"
.CAT "Grammar"
.SUM "Items in a list or paired constructions must share the same grammatical form."
.SEC "Explanation"
.PP
Parallel structure means using the same pattern for each item in a series. Mixing
grammatical forms disrupts rhythm and confuses readers.
.PP
Non-parallel: \(lqShe likes running, to swim, and when she cycles.\(rq (gerund, infinitive, clause)
.br
Parallel: \(lqShe likes running, swimming, and cycling.\(rq (all gerunds)
.PP
Also applies to paired connectives: both/and, either/or, neither/nor, not only/but also.
Wrong: \(lqShe is not only talented but also works hard.\(rq
Right: \(lqShe is not only talented but also hardworking.\(rq
.SEC "Examples"
.RS
.IP "[OK]" 8
The report must be clear, concise, and accurate.
.br
.I "(All adjectives \(em parallel.)"
.IP "[NO]" 8
The report must be clear, concise, and show accuracy.
.br
.I "(Mixes adjectives and a verb phrase.)"
.IP "[OK]" 8
She wants to travel, relax, and read new books.
.br
.I "(All infinitives: to travel, [to] relax, [to] read.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
List the items and label each: noun, verb, gerund, infinitive, clause. If they don\(aqt all match, revise.
.IP \(bu 4
For \(oqnot only X but also Y\(cq: the same part of speech must follow each connector.
.RE
.SEC "Exercise"
.RS
.I "Rewrite to fix the faulty parallel structure:"
.LP
\fIThe coach told us to warm up, that we should stretch, and running three laps.\fR
.LP
Correct answer: \fBThe coach told us to warm up, to stretch, and to run three laps.\fR
.RE
.\"
.\" ─── Rule G6 ────────────────────────────────────────────────────────────────
.RULE "Active vs. Passive Voice"
.CAT "Grammar"
.SUM "In active voice, the subject performs the action. Prefer active for clarity."
.SEC "Explanation"
.PP
.B "Active voice:"
Subject -> Verb -> Object. \(lqThe committee approved the proposal.\(rq
.br
.B "Passive voice:"
Object -> was/were + past participle -> by + agent (optional). \(lqThe proposal was approved (by the committee).\(rq
.PP
Active voice is typically clearer, more direct, and more energetic. It\(aqs shorter and shows
who is responsible for the action.
.PP
.B "Passive is appropriate when:"
the actor is unknown (\(lqThe painting was stolen.\(rq); the actor is less important than the action
(\(lqThe vaccine was developed in 2020.\(rq); or you want to avoid assigning blame (\(lqMistakes were made.\(rq).
.SEC "Examples"
.RS
.IP "[OK]" 8
The team submitted the report.
.br
.I "(Active: team (subject) submitted (verb) the report (object).)"
.IP "[NO]" 8
The report was submitted by the team.
.br
.I "(Passive \(em wordier and less direct.)"
.IP "[NO]" 8
It is believed that further study is needed.
.br
.I "(Who believes? Vague passive.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
If you can add \(lqby zombies\(rq after the verb and it makes sense, it\(aqs passive: \(lqThe report was written [by zombies].\(rq
.IP \(bu 4
Look for \(lqwas/were + past participle\(rq \(em that\(aqs the passive construction.
.RE
.SEC "Exercise"
.RS
.I "Rewrite in active voice:"
.LP
\fIThe new policy was announced by the director at the meeting.\fR
.LP
Correct answer: \fBThe director announced the new policy at the meeting.\fR
.RE
.\"
.\" ─── Rule G7 ────────────────────────────────────────────────────────────────
.RULE "Lie vs. Lay"
.CAT "Grammar"
.SUM "\(oqLie\(cq means to recline (no object needed). \(oqLay\(cq means to place something (always needs an object)."
.SEC "Explanation"
.PP
This is one of the most confused verb pairs in English. The confusion is compounded by the
fact that the past tense of \(lqlie\(rq (\fIlay\fR) looks like the present tense of \(lqlay.\(rq
.PP
.B "LIE (to recline)"
\(em intransitive, no object needed:
.br
Present: I lie down. She lies on the couch.
.br
Past: Yesterday I lay down.
.br
Past participle: I have lain here all morning.
.PP
.B "LAY (to place)"
\(em transitive, always needs an object:
.br
Present: I lay the book on the table.
.br
Past: I laid the book on the table.
.br
Past participle: I have laid the book on the table.
.SEC "Examples"
.RS
.IP "[OK]" 8
I need to lie down for a nap.
.br
.I "(No object \(em use \(oqlie.\(cq)"
.IP "[NO]" 8
I need to lay down for a nap.
.br
.I "(Wrong \(em \(oqlay\(cq needs an object.)"
.IP "[OK]" 8
She laid the document on the desk.
.br
.I "(\(oqLaid\(cq is past tense of \(oqlay\(cq; \(oqdocument\(cq is the object.)"
.IP "[NO]" 8
The dog laid on the rug all afternoon.
.br
.I "(The dog has no object to place \(em use \(oqlay\(cq: \(oqThe dog lay on the rug.\(cq)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Lay = place. Lay the table. Lay it down. Always needs an object.
.IP \(bu 4
Quick test: can you substitute \(oqplace\(cq or \(oqput\(cq? If yes, use \(oqlay\(cq. If not, use \(oqlie\(cq.
.RE
.SEC "Exercise"
.RS
.I "Choose the correct verb form:"
.LP
\fIPlease ___ the files on my desk before you go. (lay/lie)\fR
.LP
Correct answer: \fBPlease lay the files on my desk before you go.\fR
.RE
.\"
.\" ─── Rule G8 ────────────────────────────────────────────────────────────────
.RULE "Verb Tense Consistency"
.CAT "Grammar"
.SUM "Do not shift tenses without a reason. Stay in one tense unless the time frame genuinely changes."
.SEC "Explanation"
.PP
Unnecessary tense shifts (usually between past and present) are jarring and confusing.
Once you establish a tense, stick to it.
.PP
.B "Acceptable shift:"
\(lqShe worked for years [past] to master the skill that she now uses [present] every day.\(rq
(Time frame genuinely changes.)
.PP
.B "Unacceptable shift:"
\(lqShe walked into the room and sees him.\(rq (past -> present, no reason)
.PP
.B "Literary present:"
when discussing a text, use present tense. \(lqHamlet debates [not debated] whether to act.\(rq
.SEC "Examples"
.RS
.IP "[OK]" 8
She opened the door and walked inside.
.br
.I "(Consistent past tense.)"
.IP "[NO]" 8
She opened the door and walks inside.
.br
.I "(Needless shift from past to present.)"
.IP "[NO]" 8
The author writes about grief, and the reader felt moved.
.br
.I "(Inconsistent: literary present, then past.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Pick a tense for your narrative and write it on a sticky note. Check every verb.
.IP \(bu 4
In literary analysis, always use the literary present: \(lqHamlet says,\(rq not \(lqHamlet said.\(rq
.RE
.SEC "Exercise"
.RS
.I "Fix the tense inconsistency:"
.LP
\fIShe arrived at the office, poured herself coffee, and immediately starts answering emails.\fR
.LP
Correct answer: \fBShe arrived at the office, poured herself coffee, and immediately started answering emails.\fR
.RE
.\"
.\" ════════════════════════════════════════════════════════════════════════════
.\" SECTION 3: SPELLING
.\" ════════════════════════════════════════════════════════════════════════════
.NH 1
Spelling: Commonly Confused Words
.PP
Many spelling errors are not misspellings in the traditional sense \(em they are
\fIhomophones\fR and \fInear-homophones\fR: words that sound alike but have different spellings
and meanings. Spell-checkers cannot catch these errors. This section covers six of the
most frequently confused pairs and groups.
.\"
.\" ─── Rule S1 ────────────────────────────────────────────────────────────────
.RULE "Affect vs. Effect"
.CAT "Spelling"
.SUM "\(oqAffect\(cq is usually a verb (to influence). \(oqEffect\(cq is usually a noun (a result)."
.SEC "Explanation"
.PP
.B "AFFECT (verb):"
to influence or have an impact on.
\(lqThe weather affects my mood.\(rq \(lqHow did the change affect sales?\(rq
.PP
.B "EFFECT (noun):"
the result, outcome, or consequence.
\(lqThe effect of the change was dramatic.\(rq \(lqSide effects may include\(el\(rq
.PP
.B "Exceptions (rare):"
\fIEffect\fR as a verb means \(lqto bring about\(rq: \(lqShe effected a turnaround.\(rq
\fIAffect\fR as a noun is a psychology term for emotional state: \(lqThe patient displayed flat affect.\(rq
.PP
.B "Memory trick:"
Affect is the Action (verb). Effect is the End result (noun).
.SEC "Examples"
.RS
.IP "[OK]" 8
The new law will affect millions of workers.
.br
.I "(Affect = verb, to influence.)"
.IP "[NO]" 8
The affects of climate change are measurable.
.br
.I "(\(oqAffect\(cq is not the noun form. Use \(oqeffects\(cq.)"
.IP "[OK]" 8
The effects of climate change are measurable.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
A for Action (verb), E for End result (noun).
.IP \(bu 4
If you can replace the word with \(lqinfluence,\(rq use \(oqaffect.\(cq If you can replace it with \(oqresult,\(cq use \(oqeffect.\(cq
.RE
.SEC "Exercise"
.RS
.I "Fill in affect or effect:"
.LP
\fIPoor sleep can ___ your ability to concentrate, and the ___ on your performance can be severe.\fR
.LP
Correct answer: \fBPoor sleep can affect your ability to concentrate, and the effect on your performance can be severe.\fR
.RE
.\"
.\" ─── Rule S2 ────────────────────────────────────────────────────────────────
.RULE "Their / There / They\(aqre"
.CAT "Spelling"
.SUM "Three homophones: ownership (their), location (there), contraction of \(oqthey are\(cq (they\(aqre)."
.SEC "Explanation"
.PP
.B "THEIR"
\(em possessive pronoun: belongs to them.
\(lqTheir car is in the driveway.\(rq
.PP
.B "THERE"
\(em place or filler word.
\(lqPut it over there.\(rq \(lqThere is no excuse.\(rq
.PP
.B "THEY\(aqRE"
\(em contraction of \(oqthey are.\(cq
\(lqThey\(aqre going to the store.\(rq (= They are going to the store.)
.PP
Test for \fIthey\(aqre\fR: expand it. If \(lqthey are\(rq works, write \(oqthey\(aqre.\(cq
Test for \fItheir\fR: substitute \(lqour\(rq or \(lqmy.\(rq If that works, use \(oqtheir.\(cq
.SEC "Examples"
.RS
.IP "[OK]" 8
They\(aqre going to announce their decision over there.
.br
.I "(All three forms used correctly in one sentence.)"
.IP "[NO]" 8
Their going to the store.
.br
.I "(Should be \(oqthey\(aqre\(cq \(em they are going.)"
.IP "[NO]" 8
They put the report over their.
.br
.I "(Should be \(oqthere\(cq \(em location.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
They\(aqre = they are (apostrophe replaces the \(oqa\(cq).
.IP \(bu 4
Their = ownership. Think \(oqtheir heir\(cq \(em both about possession.
.IP \(bu 4
There = location. \(oqHere\(cq is inside \(oqthere\(cq \(em both about place.
.RE
.SEC "Exercise"
.RS
.I "Fill in their, there, or they\(aqre:"
.LP
\fI___ expecting us to present ___ findings over ___.\fR
.LP
Correct answer: \fBThey\(aqre expecting us to present their findings over there.\fR
.RE
.\"
.\" ─── Rule S3 ────────────────────────────────────────────────────────────────
.RULE "Your vs. You\(aqre"
.CAT "Spelling"
.SUM "\(oqYour\(cq shows ownership. \(oqYou\(aqre\(cq is a contraction of \(oqyou are.\(cq"
.SEC "Explanation"
.PP
.B "YOUR"
\(em possessive pronoun: belonging to you.
\(lqIs that your bag?\(rq \(lqYour work is excellent.\(rq
.PP
.B "YOU\(aqRE"
\(em contraction of \(oqyou are.\(cq
\(lqYou\(aqre going to love this.\(rq
.PP
.B "The test:"
expand \(oqyou\(aqre\(cq to \(oqyou are.\(cq If it sounds right, use \(oqyou\(aqre\(cq (with apostrophe). If it sounds wrong, use \(oqyour\(cq (no apostrophe).
.SEC "Examples"
.RS
.IP "[OK]" 8
You\(aqre going to love the new design.
.br
.I "(Expands to \(oqYou are going to love\(el\(cq ✓)"
.IP "[NO]" 8
Your going to love the new design.
.br
.I "(Should be \(oqyou\(aqre\(cq \(em \(oqyour\(cq shows possession, not \(oqyou are.\(cq)"
.IP "[OK]" 8
Please send your report by Friday.
.br
.I "(\(oqYour\(cq = ownership.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Expand it: \(oqyou are.\(cq If it fits, use \(oqyou\(aqre.\(cq If not, use \(oqyour.\(cq
.IP \(bu 4
Apostrophe = something missing. You\(aqre = You [a]re.
.RE
.SEC "Exercise"
.RS
.I "Fill in your or you\(aqre:"
.LP
\fIIf ___ ready, please send ___ application today.\fR
.LP
Correct answer: \fBIf you\(aqre ready, please send your application today.\fR
.RE
.\"
.\" ─── Rule S4 ────────────────────────────────────────────────────────────────
.RULE "Its vs. It\(aqs"
.CAT "Spelling"
.SUM "\(oqIts\(cq is the possessive pronoun (no apostrophe). \(oqIt\(aqs\(cq is the contraction of \(oqit is\(cq or \(oqit has.\(cq"
.SEC "Explanation"
.PP
This pair trips up even careful writers because possessive pronouns (his, her, its, our, their)
never take apostrophes \(em only contractions do.
.PP
.B "ITS"
\(em possessive: belonging to it.
\(lqThe dog wagged its tail.\(rq \(lqThe company lost its biggest client.\(rq
.PP
.B "IT\(aqS"
\(em contraction: it is OR it has.
\(lqIt\(aqs raining.\(rq (It is raining.) \(lqIt\(aqs been a long week.\(rq (It has been\(el)
.PP
.B "Test:"
expand to \(oqit is\(cq or \(oqit has.\(cq If it works, use \(oqit\(aqs.\(cq If not, use \(oqits.\(cq
.SEC "Examples"
.RS
.IP "[OK]" 8
The cat knocked its bowl off the counter.
.br
.I "(\(oqIts\(cq = belonging to the cat. No apostrophe.)"
.IP "[NO]" 8
The company revised it\(aqs strategy.
.br
.I "(\(oqIts\(cq needed \(em possession, not a contraction.)"
.IP "[NO]" 8
Its been three weeks since the launch.
.br
.I "(Expands to \(oqIt is been\(cq \(em wrong. Should be \(oqIt\(aqs been\(cq (it has been).)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
\(oqIt\(aqs\(cq = \(oqit is\(cq or \(oqit has.\(cq Apostrophe = something is missing.
.IP \(bu 4
His, her, its, our, their \(em no apostrophe, ever. They are already possessive.
.RE
.SEC "Exercise"
.RS
.I "Fill in its or it\(aqs:"
.LP
\fI___ clear that the project has lost ___ momentum.\fR
.LP
Correct answer: \fBIt\(aqs clear that the project has lost its momentum.\fR
.RE
.\"
.\" ─── Rule S5 ────────────────────────────────────────────────────────────────
.RULE "Complement vs. Compliment"
.CAT "Spelling"
.SUM "\(oqComplement\(cq means something that completes or pairs well. \(oqCompliment\(cq means praise."
.SEC "Explanation"
.PP
.B "COMPLEMENT (verb/noun):"
to complete, enhance, or go well with something.
\(lqThe wine complements the cheese perfectly.\(rq
\(lqA scarf would be a nice complement to that coat.\(rq
.PP
.B "COMPLIMENT (verb/noun):"
to say something nice; a flattering remark.
\(lqShe complimented him on his presentation.\(rq
.PP
.B "Memory trick:"
compLEment = compLEte (both have \(oqle\(cq). compLIment = flatter (think \(oqI like it\(cq).
.SEC "Examples"
.RS
.IP "[OK]" 8
The sauce complements the pasta beautifully.
.br
.I "(Complement = enhances/pairs well with.)"
.IP "[NO]" 8
The sauce compliments the pasta beautifully.
.br
.I "(Sauces cannot give verbal praise. Use \(oqcomplements.\(cq)"
.IP "[OK]" 8
She received a sincere compliment from her manager.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
compLEment = compLEte. If it means \(oqgoes with\(cq or \(oqcompletes,\(cq use compLEment.
.IP \(bu 4
compLIment = \(oqI Like it.\(cq If it means praise, use compLIment.
.RE
.SEC "Exercise"
.RS
.I "Choose complement or compliment:"
.LP
\fIThe bold typography _______ the minimalist design, and the client _______ the team on their work.\fR
.LP
Correct answer: \fBThe bold typography complements the minimalist design, and the client complimented the team on their work.\fR
.RE
.\"
.\" ─── Rule S6 ────────────────────────────────────────────────────────────────
.RULE "Then vs. Than"
.CAT "Spelling"
.SUM "\(oqThen\(cq refers to time or sequence. \(oqThan\(cq is used for comparisons."
.SEC "Explanation"
.PP
.B "THEN"
\(em time word: at that time, next, afterward.
\(lqWe had dinner, then went for a walk.\(rq
\(lqIf you finish early, then you can leave.\(rq
.PP
.B "THAN"
\(em comparison word: used with comparisons.
\(lqShe is taller than her brother.\(rq
\(lqI\(aqd rather read than watch TV.\(rq
.PP
These are never interchangeable. If the sentence is comparing two things, use \(oqthan.\(cq
If it expresses sequence or time, use \(oqthen.\(cq
.SEC "Examples"
.RS
.IP "[OK]" 8
She is more experienced than any other candidate.
.br
.I "(Comparison \(em use \(oqthan.\(cq)"
.IP "[NO]" 8
She is more experienced then any other candidate.
.br
.I "(Not a time word here. Use \(oqthan\(cq for comparisons.)"
.IP "[OK]" 8
First we review the draft, then we submit it.
.br
.I "(Sequence \(em use \(oqthen.\(cq)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Then = time (then rhymes with when). Than = comparison (than rhymes with can).
.RE
.SEC "Exercise"
.RS
.I "Fill in then or than:"
.LP
\fIThe results were better ___ expected, and ___ the team celebrated.\fR
.LP
Correct answer: \fBThe results were better than expected, and then the team celebrated.\fR
.RE
.\"
.\" ════════════════════════════════════════════════════════════════════════════
.\" SECTION 4: SENTENCE STRUCTURE
.\" ════════════════════════════════════════════════════════════════════════════
.NH 1
Sentence Structure
.PP
A well-structured sentence is the fundamental unit of all clear writing. This section
addresses six structural problems that frequently appear in first drafts: fragments,
run-ons, misplaced modifiers, faulty parallelism, wordiness, and choppy sentence
sequences. Mastering these allows you to write with confidence and variety.
.\"
.\" ─── Rule ST1 ────────────────────────────────────────────────────────────────
.RULE "Sentence Fragments"
.CAT "Sentence Structure"
.SUM "A complete sentence needs a subject and a finite verb. Phrases and subordinate clauses cannot stand alone."
.SEC "Explanation"
.PP
A sentence fragment is a group of words punctuated as a sentence but lacking one or more
essential components: a subject, a finite verb, or a complete thought.
.PP
.B "Common fragment types:"
(1) Missing subject: \(lqRan to the store.\(rq
(2) Missing verb: \(lqThe tired and frustrated employees.\(rq
(3) Subordinate clause: \(lqAlthough the weather was perfect.\(rq
(4) Participial phrase: \(lqWalking through the park.\(rq
.PP
.B "Fix:"
either (a) connect the fragment to the adjacent sentence, or (b) add the missing element.
.SEC "Examples"
.RS
.IP "[OK]" 8
Although the meeting was long, we reached a decision.
.br
.I "(Subordinate clause attached to a main clause \(em complete sentence.)"
.IP "[NO]" 8
Although the meeting was long.
.br
.I "(Subordinate clause alone \(em fragment. Leaves the reader hanging.)"
.IP "[NO]" 8
A brilliant solution to a complex problem.
.br
.I "(No verb. What happened with this solution?)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Ask three questions: Is there a subject? Is there a verb? Does it express a complete thought?
All three must be yes.
.IP \(bu 4
Words like \(oqalthough,\(cq \(oqbecause,\(cq \(oqif,\(cq \(oqwhen,\(cq \(oqsince\(cq signal subordinate clauses that cannot stand alone.
.RE
.SEC "Exercise"
.RS
.I "Make this fragment a complete sentence:"
.LP
\fIHoping to impress the committee with her research.\fR
.LP
Correct answer: \fBHoping to impress the committee with her research, she prepared for weeks.\fR
.RE
.\"
.\" ─── Rule ST2 ────────────────────────────────────────────────────────────────
.RULE "Run-on Sentences"
.CAT "Sentence Structure"
.SUM "A run-on sentence joins two or more independent clauses without proper punctuation or a conjunction."
.SEC "Explanation"
.PP
A run-on (or fused sentence) occurs when two independent clauses are joined without any
punctuation or connecting word. A comma splice (joining with only a comma) is a related error.
.PP
.B "Four fixes:"
(1) Period. (2) Semicolon. (3) Comma + coordinating conjunction (FANBOYS).
(4) Subordinating conjunction.
.PP
Choose the fix that best reflects the relationship between the ideas. A semicolon implies
close connection; a period implies more separation.
.SEC "Examples"
.RS
.IP "[NO]" 8
The server crashed we lost all the data.
.br
.I "(Fused sentence \(em no punctuation between independent clauses.)"
.IP "[OK]" 8
The server crashed; we lost all the data.
.IP "[NO]" 8
She opened the door she stepped inside she looked around.
.br
.I "(Three fused clauses.)"
.IP "[OK]" 8
She opened the door, stepped inside, and looked around.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
If you feel yourself gasping for breath while reading a sentence, it may be a run-on.
.IP \(bu 4
Find the subject + verb pairs. If there are two complete sentences crammed together, you have a run-on.
.RE
.SEC "Exercise"
.RS
.I "Fix the run-on sentence:"
.LP
\fIThe proposal was rejected the team was devastated they had worked on it for months.\fR
.LP
Correct answer: \fBThe proposal was rejected. The team was devastated; they had worked on it for months.\fR
.RE
.\"
.\" ─── Rule ST3 ────────────────────────────────────────────────────────────────
.RULE "Misplaced Modifiers"
.CAT "Sentence Structure"
.SUM "A modifier must be placed next to the word or phrase it describes; distance causes ambiguity."
.SEC "Explanation"
.PP
A misplaced modifier is a word or phrase placed too far from the element it modifies,
causing ambiguity or unintended meaning.
.PP
.B "Common culprits:"
\(lqonly\(rq: \(lqShe only eats vegetables on Mondays.\(rq (Does she only eat \(em not cook \(em them? Or only on Mondays?)
Better: \(lqShe eats vegetables only on Mondays.\(rq
.PP
\(lqalmost,\(rq \(lqnearly,\(rq \(lqjust,\(rq \(lqeven,\(rq \(lqsimply\(rq \(em place these immediately before what they modify.
.SEC "Examples"
.RS
.IP "[NO]" 8
She almost earned $100,000 last year.
.br
.I "(Did she almost earn, or did she earn almost $100,000? Better: \(oqShe earned almost $100,000.\(cq)"
.IP "[OK]" 8
She earned almost $100,000 last year.
.IP "[NO]" 8
The patient was referred to a specialist with a rare condition.
.br
.I "(Does the specialist have the condition? -> \(oqThe patient with a rare condition was referred to a specialist.\(cq)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Place limiting modifiers (only, just, almost, nearly, even) immediately before the word they limit.
.IP \(bu 4
Read the sentence and ask: who or what is being modified? Then move the modifier next to it.
.RE
.SEC "Exercise"
.RS
.I "Move the modifier to the correct position:"
.LP
\fIShe only told three people about the surprise party.\fR
.LP
Correct answer: \fBShe told only three people about the surprise party.\fR
.RE
.\"
.\" ─── Rule ST4 ────────────────────────────────────────────────────────────────
.RULE "Parallel Lists"
.CAT "Sentence Structure"
.SUM "Every item in a list must use the same grammatical form."
.SEC "Explanation"
.PP
Faulty parallelism disrupts the rhythm of a sentence and confuses readers. In a list,
every element must belong to the same grammatical category.
.PP
Non-parallel: \(lqShe is responsible for hiring, to manage budgets, and the training of staff.\(rq
.br
Parallel (gerunds): \(lqShe is responsible for hiring, managing budgets, and training staff.\(rq
.PP
Parallelism also extends to paired elements (both/and, not only/but also, either/or),
comparisons, outlines, and bullet points.
.SEC "Examples"
.RS
.IP "[NO]" 8
The job requires attention to detail, teamwork, and communicating clearly.
.br
.I "(Mixes nouns and a gerund phrase.)"
.IP "[OK]" 8
The job requires attention to detail, teamwork, and clear communication.
.br
.I "(All nouns \(em parallel.)"
.IP "[NO]" 8
He not only speaks French but also writing Spanish.
.IP "[OK]" 8
He not only speaks French but also writes Spanish.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
For each item in a list, ask: what part of speech is this? They should all match.
.IP \(bu 4
Bullet points in documents must be parallel: all start with a verb, or all are noun phrases \(em not a mix.
.RE
.SEC "Exercise"
.RS
.I "Rewrite to make the list parallel:"
.LP
\fIGood writers read widely, they practice constantly, and showing patience with revision.\fR
.LP
Correct answer: \fBGood writers read widely, practice constantly, and show patience with revision.\fR
.RE
.\"
.\" ─── Rule ST5 ────────────────────────────────────────────────────────────────
.RULE "Cutting Wordiness"
.CAT "Sentence Structure"
.SUM "Remove empty phrases and redundant words that add length without adding meaning."
.SEC "Explanation"
.PP
Wordy writing buries your ideas. Common wordy phrases and their lean replacements:
.RS
.IP "\(bu" 4
\(lqdue to the fact that\(rq -> \(lqbecause\(rq
.IP "\(bu" 4
\(lqin the event that\(rq -> \(lqif\(rq
.IP "\(bu" 4
\(lqat this point in time\(rq -> \(lqnow\(rq
.IP "\(bu" 4
\(lqin spite of the fact that\(rq -> \(lqalthough\(rq
.IP "\(bu" 4
\(lqon a daily basis\(rq -> \(lqdaily\(rq
.IP "\(bu" 4
\(lqmake a decision\(rq -> \(lqdecide\(rq
.IP "\(bu" 4
\(lqis able to\(rq -> \(lqcan\(rq
.RE
.PP
Also cut redundancies: \(lqabsolutely essential,\(rq \(lqcompletely finished,\(rq \(lqend result,\(rq \(lqfuture plans,\(rq \(lqpast history.\(rq
.SEC "Examples"
.RS
.IP "[NO]" 8
Due to the fact that it rained, we stayed inside.
.br
.I "(\(oqDue to the fact that\(cq = \(oqbecause.\(cq)"
.IP "[OK]" 8
Because it rained, we stayed inside.
.IP "[NO]" 8
The end result was a total failure.
.br
.I "(\(oqEnd result\(cq is redundant. \(oqTotal failure\(cq \(em drop \(oqtotal.\(cq)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
If a phrase can be replaced by one word, replace it.
.IP \(bu 4
Read aloud. If you\(aqd never say it in conversation, cut it.
.RE
.SEC "Exercise"
.RS
.I "Rewrite to remove wordiness:"
.LP
\fIDue to the fact that the system is not able to process requests at this point in time, please try again in the near future.\fR
.LP
Correct answer: \fBBecause the system cannot process requests now, please try again soon.\fR
.RE
.\"
.\" ─── Rule ST6 ────────────────────────────────────────────────────────────────
.RULE "Sentence Combining"
.CAT "Sentence Structure"
.SUM "Combine short, choppy sentences into longer ones using coordination, subordination, or relative clauses."
.SEC "Explanation"
.PP
Choppy sentences make writing feel jerky and immature. Combining related ideas creates
better flow and shows the relationship between them.
.PP
.B "Techniques:"
(1) Coordination (and, but, so, or). (2) Subordination (when, because, although).
(3) Relative clauses (which, who, that). (4) Participial phrases (Having studied\(el, Exhausted by\(el).
.SEC "Examples"
.RS
.IP "[NO]" 8
He was tired. He was hungry. He kept working.
.br
.I "(Choppy \(em three short, disconnected sentences.)"
.IP "[OK]" 8
Though tired and hungry, he kept working.
.br
.I "(Subordinate clause + main clause \(em sophisticated and fluid.)"
.IP "[OK]" 8
Although the car was old, it still ran well.
.br
.I "(Subordination shows the contrast clearly.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Look for adjacent sentences that share a subject or show cause/effect, contrast, or sequence.
.IP \(bu 4
Use subordinating conjunctions (although, because, when, while, since) to show relationships.
.RE
.SEC "Exercise"
.RS
.I "Combine these two sentences into one:"
.LP
\fIThe documentary won three awards. It had a modest budget.\fR
.LP
Correct answer: \fBAlthough it had a modest budget, the documentary won three awards.\fR
.RE
.\"
.\" ════════════════════════════════════════════════════════════════════════════
.\" SECTION 5: WRITING BEST PRACTICES
.\" ════════════════════════════════════════════════════════════════════════════
.NH 1
Writing Best Practices
.PP
Grammatical correctness is necessary but not sufficient for good writing. The rules in
this section address the higher-level craft decisions that separate competent writing
from compelling writing: word choice, tone, rhythm, specificity, and concision.
.\"
.\" ─── Rule BP1 ────────────────────────────────────────────────────────────────
.RULE "Avoiding Clich\['e]s"
.CAT "Writing Best Practices"
.SUM "Clich\['e]s are exhausted phrases that have lost their impact through overuse. Replace them with fresh, specific language."
.SEC "Explanation"
.PP
A clich\['e] is a phrase so familiar that it no longer carries meaning \(em it slides past
the reader without registering. Common examples: \(lqat the end of the day,\(rq \(lqthink outside
the box,\(rq \(lqlow-hanging fruit,\(rq \(lqhit the ground running,\(rq \(lqmove the needle,\(rq \(lqgame changer,\(rq
\(lqcircle back,\(rq \(lqsynergy,\(rq \(lqgoing forward.\(rq
.PP
The problem: clich\['e]s substitute for actual thought. They are vague shortcuts that replace
specific meaning.
.PP
The fix: ask what you actually mean and say it directly and specifically.
.PP
Clich\['e]: \(lqWe need to think outside the box.\(rq
.br
Specific: \(lqWe need to consider approaches our competitors haven\(aqt tried.\(rq
.SEC "Examples"
.RS
.IP "[NO]" 8
At the end of the day, we\(aqre all in this together.
.br
.I "(Two clich\['e]s in one sentence. What does this actually say?)"
.IP "[OK]" 8
Ultimately, our goals are shared.
.IP "[NO]" 8
The new manager hit the ground running.
.br
.I "(Clich\['e] \(em vague. What specifically did she do?)"
.IP "[OK]" 8
Within her first week, the new manager had reorganized the team\(aqs workflow and cut meeting time by half.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
If you\(aqve heard the phrase a hundred times, don\(aqt use it. Find the precise meaning behind it and write that.
.IP \(bu 4
Ask: what do I actually mean? Write that instead of the shorthand phrase.
.RE
.SEC "Exercise"
.RS
.I "Rewrite without using any clich\['e]s:"
.LP
\fIGoing forward, we need to think outside the box and hit the ground running to move the needle.\fR
.LP
Correct answer: \fBStarting now, we need creative approaches and fast execution to achieve measurable results.\fR
.RE
.\"
.\" ─── Rule BP2 ────────────────────────────────────────────────────────────────
.RULE "Simple Word Choice"
.CAT "Writing Best Practices"
.SUM "Prefer plain, direct words over unnecessarily complex synonyms."
.SEC "Explanation"
.PP
Using long, complex words when simple ones will do obscures meaning rather than conveying
intelligence. George Orwell\(aqs rule: \(lqNever use a long word where a short one will do.\(rq
.PP
.B "Common replacements:"
\(lqutilize\(rq -> \(lquse\(rq;
\(lqfacilitate\(rq -> \(lqhelp, enable\(rq;
\(lqendeavour\(rq -> \(lqtry\(rq;
\(lqimplement\(rq -> \(lqdo, put in place\(rq;
\(lqcommence\(rq -> \(lqstart, begin\(rq;
\(lqterminate\(rq -> \(lqend, fire\(rq;
\(lqin order to\(rq -> \(lqto\(rq;
\(lqprior to\(rq -> \(lqbefore\(rq;
\(lqwith regard to\(rq -> \(lqabout.\(rq
.SEC "Examples"
.RS
.IP "[OK]" 8
Please use the form to complete your registration.
.IP "[NO]" 8
Please utilize the form to facilitate your registration.
.br
.I "(\(oqUtilize\(cq and \(oqfacilitate\(cq add no meaning over \(oquse\(cq and \(oqcomplete.\(cq)"
.IP "[OK]" 8
The company ended the contract.
.IP "[NO]" 8
The company effectuated the termination of the contractual agreement.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
If a simpler word exists and means the same thing, use it.
.IP \(bu 4
Read aloud: if you\(aqd never say it in conversation, consider whether it belongs in writing.
.RE
.SEC "Exercise"
.RS
.I "Simplify the vocabulary in this sentence:"
.LP
\fIWe endeavour to facilitate effective utilization of all available resources in order to commence operations.\fR
.LP
Correct answer: \fBWe try to help effectively use all available resources to start operations.\fR
.RE
.\"
.\" ─── Rule BP3 ────────────────────────────────────────────────────────────────
.RULE "Specific, Vivid Language"
.CAT "Writing Best Practices"
.SUM "Replace vague, generic words with specific nouns and precise verbs. Specificity creates vivid, memorable writing."
.SEC "Explanation"
.PP
Vague writing tells; specific writing shows.
.PP
Vague nouns -> specific nouns: \(lqanimal\(rq -> \(lqfalcon;\(rq \(lqvehicle\(rq -> \(lqrusted pickup truck;\(rq \(lqperson\(rq -> \(lqmy grandmother.\(rq
.PP
Vague verbs -> precise verbs: \(lqsaid\(rq -> \(lqwhispered;\(rq \(lqwalked\(rq -> \(lqlimped;\(rq \(lqate\(rq -> \(lqdevoured.\(rq
.PP
The secret is sensory detail \(em what the reader can see, hear, smell, taste, or touch.
Abstract labels (\(lqShe was nervous\(rq) tell the reader what to think; sensory detail
(\(lqHer hands trembled as she adjusted the mic\(rq) lets them experience it.
.SEC "Examples"
.RS
.IP "[NO]" 8
The old dog made a noise in the garden.
.br
.I "(Vague: what dog? what noise? what garden?)"
.IP "[OK]" 8
The grey-muzzled hound bayed at the rising moon from the overgrown back yard.
.br
.I "(Specific breed, specific action, specific setting.)"
.IP "[NO]" 8
He got into his car and left.
.IP "[OK]" 8
He slammed the car door and accelerated into the fog.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
Replace every form of \(oqto be\(cq and \(oqto have\(cq you can with an active, specific verb.
.IP \(bu 4
Ask: what exactly does this look like? What sound does it make? What is it called precisely?
.RE
.SEC "Exercise"
.RS
.I "Rewrite with specific, vivid language:"
.LP
\fIThe person walked to the place and got a thing.\fR
.LP
Correct answer: \fBThe journalist strode into the courthouse and retrieved a stack of trial transcripts.\fR
.RE
.\"
.\" ─── Rule BP4 ────────────────────────────────────────────────────────────────
.RULE "Avoiding Wordiness"
.CAT "Writing Best Practices"
.SUM "Remove empty intensifiers, redundant qualifiers, and hedging language that pad your writing without adding meaning."
.SEC "Explanation"
.PP
Wordy writing comes in many forms. Common traps:
.RS
.IP "1." 4
Empty intensifiers: \(lqvery unique\(rq (unique is absolute), \(lqabsolutely essential,\(rq \(lqcompletely destroyed.\(rq
.IP "2." 4
Hedging: \(lqit seems as though,\(rq \(lqin a sense,\(rq \(lqkind of,\(rq \(lqsort of.\(rq
.IP "3." 4
Throat-clearing openers: \(lqIt is important to note that\(el\(rq -> just say the thing.
.IP "4." 4
\(lqThe fact that\(rq: \(lqThe fact that she resigned surprised everyone.\(rq -> \(lqHer resignation surprised everyone.\(rq
.IP "5." 4
\(lqThere is/are\(rq constructions: \(lqThere are three problems that need addressing.\(rq -> \(lqThree problems need addressing.\(rq
.RE
.SEC "Examples"
.RS
.IP "[NO]" 8
There are many problems that exist in the current system.
.br
.I "(Wordy opener + redundant \(oqthat exist.\(cq)"
.IP "[OK]" 8
The current system has many problems.
.IP "[NO]" 8
It is absolutely essential that all employees complete the training.
.IP "[OK]" 8
All employees must complete the training.
.br
.I "(Nine words instead of fifteen \(em same meaning.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
\(lqThere is/are\(rq and \(lqIt is/was\(rq at the start of a sentence almost always signal wordiness.
.IP \(bu 4
\(lqThe fact that\(cq can always be cut: \(oqThe fact that he lied\(cq -> \(oqHis lie\(cq or \(oqThat he lied.\(cq
.RE
.SEC "Exercise"
.RS
.I "Cut the wordiness from this sentence:"
.LP
\fIIt is absolutely essential that there is a very clear understanding of the fact that deadlines must be met.\fR
.LP
Correct answer: \fBDeadlines must be met \(em and everyone must understand this clearly.\fR
.RE
.\"
.\" ─── Rule BP5 ────────────────────────────────────────────────────────────────
.RULE "Varying Sentence Length"
.CAT "Writing Best Practices"
.SUM "Mix short and long sentences to create rhythm, emphasize key points, and keep readers engaged."
.SEC "Explanation"
.PP
Writing composed entirely of long, complex sentences exhausts readers. Writing composed
entirely of short sentences feels choppy and simplistic. Varied sentence length creates
rhythm and allows you to control emphasis.
.PP
.B "Short sentences:"
great for emphasis, punchlines, dramatic moments.
\(lqShe won. Finally.\(rq \(lqHe lied.\(rq
.PP
.B "Long sentences:"
good for flowing descriptions, complex arguments, building tension.
.PP
.B "A powerful technique:"
build tension with longer sentences, then deliver the punch in a short one.
.br
\(lqShe had prepared for months, rehearsed every scenario, memorized every fact \(em and when the moment came, she froze.\(rq
.SEC "Examples"
.RS
.IP "[NO]" 8
She ran. She fell. She got up. She ran again. She won.
.br
.I "(Monotonous short sentences \(em no rhythm or emphasis.)"
.IP "[OK]" 8
She ran. She fell. But she got up, and \(em refusing to stop \(em she crossed the finish line first.
.br
.I "(Mix of short and long; short sentence for emphasis.)"
.RE
.SEC "Tips"
.RS
.IP \(bu 4
After writing a paragraph, count your sentences by length: short (1\(en7 words), medium (8\(en20),
long (21+). Aim for a mix.
.IP \(bu 4
Use a short sentence after a long one for maximum impact.
.RE
.SEC "Exercise"
.RS
.I "Rewrite varying the sentence length for better rhythm:"
.LP
\fIShe worked hard. She studied every day. She practiced her skills. She improved steadily. She succeeded.\fR
.LP
Correct answer: \fBShe worked hard, studying every day and practicing her skills. She improved steadily. She succeeded.\fR
.RE
.\"
.\" ─── Rule BP6 ────────────────────────────────────────────────────────────────
.RULE "Formal vs. Informal Tone"
.CAT "Writing Best Practices"
.SUM "Match your tone to your audience and context. Formal writing uses precise language, avoids slang and contractions."
.SEC "Explanation"
.PP
.B "Formal writing"
(academic papers, business reports, professional emails) requires:
no slang or colloquialisms; no contractions (write \(oqdo not\(cq instead of \(oqdon\(aqt\(cq);
first person used sparingly; precise, measured vocabulary; no exclamation marks for enthusiasm;
third-person or neutral perspective.
.PP
.B "Informal writing"
(casual emails, social media, personal essays) allows contractions, first person,
conversational phrases, and personality.
.PP
The key is knowing which register fits your context and being consistent.
.SEC "Examples"
.RS
.IP "[OK]" 8
Climate change presents significant risks to global food security.
.br
.I "(Formal: precise, no contractions, objective.)"
.IP "[NO]" 8
Climate change is basically a really huge problem for like, food and stuff.
.br
.I "(Informal/sloppy: slang, vague, conversational filler.)"
.IP "[NO]" 8
The results don\(aqt support the initial hypothesis.
.br
.I "(Contraction \(oqdon\(aqt\(cq inappropriate in formal academic writing.)"
.IP "[OK]" 8
The results do not support the initial hypothesis.
.RE
.SEC "Tips"
.RS
.IP \(bu 4
For formal writing, find every contraction and expand it. Remove \(oqbasically,\(cq \(oqpretty,\(cq \(oqkind of.\(cq
.IP \(bu 4
Ask: would this sentence appear in a published journal or respected newspaper? If not, adjust.
.RE
.SEC "Exercise"
.RS
.I "Rewrite in a formal register:"
.LP
\fISo basically, the data doesn\(aqt really show what we thought it would, which is kind of a problem.\fR
.LP
Correct answer: \fBThe data does not support the initial hypothesis, which presents a significant challenge.\fR
.RE
.\"
.\" ════════════════════════════════════════════════════════════════════════════
.\" QUICK REFERENCE
.\" ════════════════════════════════════════════════════════════════════════════
.bp
.NH 1
Quick Reference: All 34 Rules
.PP
.TS
tab(|) allbox;
lB lB lB
l l lw(3.2i).
#|Category|Rule
_
P1|Punctuation|The Oxford Comma
P2|Punctuation|Apostrophes: Possessive vs. Contraction
P3|Punctuation|Semicolons
P4|Punctuation|Colons
P5|Punctuation|Em Dashes
P6|Punctuation|Comma Splices
P7|Punctuation|Introductory Commas
P8|Punctuation|Compound-Modifier Hyphens
G1|Grammar|Subject-Verb Agreement
G2|Grammar|Dangling Modifiers
G3|Grammar|Pronoun Case: I vs. Me
G4|Grammar|Who vs. Whom
G5|Grammar|Parallel Structure
G6|Grammar|Active vs. Passive Voice
G7|Grammar|Lie vs. Lay
G8|Grammar|Verb Tense Consistency
S1|Spelling|Affect vs. Effect
S2|Spelling|Their / There / They\(aqre
S3|Spelling|Your vs. You\(aqre
S4|Spelling|Its vs. It\(aqs
S5|Spelling|Complement vs. Compliment
S6|Spelling|Then vs. Than
ST1|Sentence Structure|Sentence Fragments
ST2|Sentence Structure|Run-on Sentences
ST3|Sentence Structure|Misplaced Modifiers
ST4|Sentence Structure|Parallel Lists
ST5|Sentence Structure|Cutting Wordiness
ST6|Sentence Structure|Sentence Combining
BP1|Best Practices|Avoiding Clich\['e]s
BP2|Best Practices|Simple Word Choice
BP3|Best Practices|Specific, Vivid Language
BP4|Best Practices|Avoiding Wordiness
BP5|Best Practices|Varying Sentence Length
BP6|Best Practices|Formal vs. Informal Tone
.TE
