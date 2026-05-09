package main

import "math/rand"

type Category struct {
	ID    string
	Label string
}

var Categories = []Category{
	{"punctuation", "Punctuation"},
	{"grammar", "Grammar"},
	{"spelling", "Spelling"},
	{"structure", "Sentence Structure"},
	{"practices", "Writing Best Practices"},
}

type Question struct {
	ID          string
	Category    string
	Difficulty  int // 1=easy 2=medium 3=hard
	Text        string
	Choices     [4]string
	Answer      int // 0-indexed
	Explanation string
}

var allQuestions = []Question{
	// ─── PUNCTUATION ─────────────────────────────────────────────────────────

	{
		ID: "p01", Category: "punctuation", Difficulty: 1,
		Text: "Which sentence correctly uses the Oxford comma?",
		Choices: [4]string{
			"I bought apples, oranges and bananas.",
			"I bought apples, oranges, and bananas.",
			"I bought apples oranges, and bananas.",
			"I bought, apples, oranges, and bananas.",
		},
		Answer:      1,
		Explanation: `The Oxford comma appears before the final "and" in a series. It prevents ambiguity: "I love my parents, Batman and Robin" without it could mean your parents ARE Batman and Robin.`,
	},
	{
		ID: "p02", Category: "punctuation", Difficulty: 1,
		Text: `Where should a comma be placed in: "Before I left I said goodbye"?`,
		Choices: [4]string{
			"Before I left, I said goodbye.",
			"Before, I left I said goodbye.",
			"Before I left I, said goodbye.",
			"No comma is needed.",
		},
		Answer:      0,
		Explanation: "A comma follows an introductory subordinate clause. Without it, the sentence can be hard to parse at first glance.",
	},
	{
		ID: "p03", Category: "punctuation", Difficulty: 1,
		Text: "Which sentence correctly uses an apostrophe for a singular possessive?",
		Choices: [4]string{
			"The dogs bone was buried.",
			"The dogs' bone was buried.",
			"The dog's bone was buried.",
			"The dogs's bone was buried.",
		},
		Answer:      2,
		Explanation: "For singular possessives, add apostrophe + s (dog's). The form dogs' would indicate the bone belongs to multiple dogs.",
	},
	{
		ID: "p04", Category: "punctuation", Difficulty: 1,
		Text: "Which correctly punctuates a compound sentence with a coordinating conjunction?",
		Choices: [4]string{
			"I wanted to go but she didn't.",
			"I wanted to go, but she didn't.",
			"I wanted to go; But she didn't.",
			"I wanted to go, but, she didn't.",
		},
		Answer:      1,
		Explanation: "Use a comma before a coordinating conjunction (FANBOYS: for, and, nor, but, or, yet, so) when joining two independent clauses.",
	},
	{
		ID: "p05", Category: "punctuation", Difficulty: 2,
		Text: "When is a semicolon the best choice?",
		Choices: [4]string{
			"To introduce a list after a complete clause.",
			"Before a coordinating conjunction like 'but'.",
			"To join two closely related independent clauses without a conjunction.",
			"To separate items in any list.",
		},
		Answer:      2,
		Explanation: "Semicolons join two independent clauses that are closely related in meaning, without using a coordinating conjunction. Example: \"She studied hard; she passed with flying colors.\"",
	},
	{
		ID: "p06", Category: "punctuation", Difficulty: 2,
		Text: "Which sentence correctly uses a colon?",
		Choices: [4]string{
			"I need: milk, eggs, and bread.",
			"I need milk, eggs: and bread.",
			"I need three things: milk, eggs, and bread.",
			"I need three things, milk: eggs, and bread.",
		},
		Answer:      2,
		Explanation: "A colon introduces a list only when the clause before it is a complete independent clause. \"I need:\" is not a complete sentence, so choice A is wrong.",
	},
	{
		ID: "p07", Category: "punctuation", Difficulty: 2,
		Text: "Which correctly uses an em dash (—)?",
		Choices: [4]string{
			"She was surprised - to say the least.",
			"She was surprised – to say the least.",
			"She was surprised—to say the least.",
			"She was surprised... to say the least.",
		},
		Answer:      2,
		Explanation: "Em dashes (—) are used for strong emphasis or interruption and appear without spaces on either side. A hyphen (-) is too short; an en dash (–) is for ranges.",
	},
	{
		ID: "p08", Category: "punctuation", Difficulty: 2,
		Text: `He asked, "Are you ready?" — which punctuation placement is correct here?`,
		Choices: [4]string{
			`He asked, "Are you ready"?`,
			`He asked, "Are you ready?"`,
			`He asked "Are you ready?"`,
			`He asked, "are you ready?"`,
		},
		Answer:      1,
		Explanation: "When the quoted material is a question, the question mark goes inside the closing quotation mark. The comma before the dialogue tag is required.",
	},
	{
		ID: "p09", Category: "punctuation", Difficulty: 2,
		Text: "Which correctly hyphenates a compound modifier before a noun?",
		Choices: [4]string{
			"She gave a well thought out response.",
			"She gave a well-thought-out response.",
			"She gave a well thought-out response.",
			"She gave a well-thought out response.",
		},
		Answer:      1,
		Explanation: "When a compound modifier precedes a noun, all its parts are hyphenated: well-thought-out. After a noun the hyphens are dropped: \"Her response was well thought out.\"",
	},
	{
		ID: "p10", Category: "punctuation", Difficulty: 1,
		Text: "An ellipsis should contain how many dots?",
		Choices: [4]string{
			"Two dots (..).",
			"Three dots (...).",
			"Four dots (....) at the end of a sentence.",
			"As many as needed for effect.",
		},
		Answer:      1,
		Explanation: "An ellipsis always uses exactly three dots (...). At the end of a complete sentence some styles add a period (four dots total), but three dots is always correct for a trailing thought.",
	},
	{
		ID: "p11", Category: "punctuation", Difficulty: 2,
		Text: "Which sentence contains a comma splice?",
		Choices: [4]string{
			"I was tired, so I went to bed.",
			"I was tired; I went to bed.",
			"I was tired, I went to bed.",
			"Although I was tired, I stayed up.",
		},
		Answer:      2,
		Explanation: "A comma splice joins two independent clauses with only a comma. Fix it with a semicolon, a period, or a coordinating conjunction: \"I was tired, so I went to bed.\"",
	},
	{
		ID: "p12", Category: "punctuation", Difficulty: 2,
		Text: "Which correctly sets off a nonrestrictive (parenthetical) phrase with commas?",
		Choices: [4]string{
			"My brother who lives in Paris called me.",
			"My brother, who lives in Paris, called me.",
			"My brother, who lives in Paris called me.",
			"My brother who lives in Paris, called me.",
		},
		Answer:      1,
		Explanation: "Nonrestrictive clauses — those that add extra, removable information — are enclosed by commas on both sides. \"Who lives in Paris\" is extra info, not needed to identify which brother.",
	},
	{
		ID: "p13", Category: "punctuation", Difficulty: 3,
		Text: `Which sentence correctly omits the comma before "that"?`,
		Choices: [4]string{
			"The book, that she lent me, was fascinating.",
			"The book, that she lent me was fascinating.",
			"The book that she lent me was fascinating.",
			"The book that, she lent me, was fascinating.",
		},
		Answer:      2,
		Explanation: `"That" introduces restrictive (essential) clauses — no commas. "Which" introduces nonrestrictive (extra) clauses — needs commas. Never use commas around a "that" clause.`,
	},
	{
		ID: "p14", Category: "punctuation", Difficulty: 2,
		Text: "Which correctly distinguishes plural from plural possessive?",
		Choices: [4]string{
			"The students' books were left on the tables. (multiple students)",
			"The student's books were left on the tables. (multiple students)",
			"The students's books were left on the tables. (multiple students)",
			"The students books were left on the tables. (multiple students)",
		},
		Answer:      0,
		Explanation: "For a plural noun ending in s, add only an apostrophe: students'. For a singular: student's. Never add 's to a word already ending in s to form a regular plural possessive.",
	},
	{
		ID: "p15", Category: "punctuation", Difficulty: 3,
		Text: `Which punctuation correctly integrates "however" as a conjunctive adverb?`,
		Choices: [4]string{
			"I wanted to go, however I was busy.",
			"I wanted to go however, I was busy.",
			"I wanted to go; however, I was busy.",
			"I wanted to go however I was busy.",
		},
		Answer:      2,
		Explanation: "Conjunctive adverbs (however, therefore, moreover) between two independent clauses require a semicolon before and a comma after: \"; however,\".",
	},

	// ─── GRAMMAR ─────────────────────────────────────────────────────────────

	{
		ID: "g01", Category: "grammar", Difficulty: 1,
		Text: "Which sentence demonstrates correct subject-verb agreement?",
		Choices: [4]string{
			"The team are playing well today.",
			"The team is playing well today.",
			"The teams is playing well today.",
			"Each of the players are ready.",
		},
		Answer:      1,
		Explanation: "In American English, collective nouns like \"team\" take a singular verb. \"Each\" also takes a singular verb: \"Each of the players is ready.\"",
	},
	{
		ID: "g02", Category: "grammar", Difficulty: 2,
		Text: "Which sentence avoids a dangling modifier?",
		Choices: [4]string{
			"Walking to school, the rain started to fall.",
			"Walking to school, I got caught in the rain.",
			"Walking to school, the rain caught me.",
			"The rain fell while walking to school.",
		},
		Answer:      1,
		Explanation: "A participial phrase must modify the subject of the main clause. \"Walking to school\" must describe the subject — I — not the rain.",
	},
	{
		ID: "g03", Category: "grammar", Difficulty: 1,
		Text: "Which sentence uses the correct pronoun?",
		Choices: [4]string{
			"Between you and I, this is a secret.",
			"Between you and me, this is a secret.",
			"Between I and you, this is a secret.",
			"Between you and myself, this is a secret.",
		},
		Answer:      1,
		Explanation: "\"Between\" is a preposition; it must be followed by object pronouns (me, him, her, us, them) — never subject pronouns (I, he, she, we, they) or reflexive pronouns (myself).",
	},
	{
		ID: "g04", Category: "grammar", Difficulty: 2,
		Text: "Which sentence uses \"who\" correctly?",
		Choices: [4]string{
			"Who did you speak to?",
			"The person who called is here.",
			"To who was the letter sent?",
			"Who did they give the award to?",
		},
		Answer:      1,
		Explanation: "\"Who\" is a subject pronoun (who called). \"Whom\" is an object pronoun (to whom, gave whom). Test: if you can answer with \"he\" use who; if \"him\" use whom.",
	},
	{
		ID: "g05", Category: "grammar", Difficulty: 1,
		Text: "Which sentence maintains correct parallel structure?",
		Choices: [4]string{
			"She likes running, to swim, and cycling.",
			"She likes running, swimming, and cycling.",
			"She likes to run, swimming, and to cycle.",
			"She likes run, swim, and cycling.",
		},
		Answer:      1,
		Explanation: "Items in a series must share the same grammatical form. All three must be gerunds (running, swimming, cycling) or all infinitives (to run, to swim, to cycle).",
	},
	{
		ID: "g06", Category: "grammar", Difficulty: 2,
		Text: "Which sentence correctly uses \"whom\"?",
		Choices: [4]string{
			"Whom is calling?",
			"Whom wants to go first?",
			"To whom it may concern.",
			"Whom called yesterday?",
		},
		Answer:      2,
		Explanation: "\"Whom\" is used as an object — here as the object of the preposition \"to.\" In options A, B, and D, the word is a subject, so \"who\" is correct.",
	},
	{
		ID: "g07", Category: "grammar", Difficulty: 2,
		Text: "Which sentence uses the past perfect tense correctly?",
		Choices: [4]string{
			"By the time she arrived, he already left.",
			"By the time she arrived, he had already left.",
			"By the time she arrives, he already left.",
			"By the time she arrived, he has already left.",
		},
		Answer:      1,
		Explanation: "When one past action precedes another, use the past perfect (had + past participle) for the earlier action. \"He had left\" happened before \"she arrived.\"",
	},
	{
		ID: "g08", Category: "grammar", Difficulty: 2,
		Text: "Which sentence uses \"that\" vs \"which\" correctly?",
		Choices: [4]string{
			"The book which I borrowed was torn. (no extra info intended)",
			"The book that I borrowed was torn. (identifies which book)",
			"The book, that I borrowed, was torn.",
			"The book, which I borrowed was torn.",
		},
		Answer:      1,
		Explanation: "\"That\" introduces restrictive clauses (essential to meaning, no commas). \"Which\" introduces nonrestrictive clauses (extra info, with commas): \"The book, which I borrowed last week, was torn.\"",
	},
	{
		ID: "g09", Category: "grammar", Difficulty: 1,
		Text: "Which sentence is in active voice?",
		Choices: [4]string{
			"The report was written by Sarah.",
			"The report had been written by Sarah.",
			"Sarah wrote the report.",
			"It was Sarah who wrote the report.",
		},
		Answer:      2,
		Explanation: "Active voice: subject performs the action (Sarah wrote). Passive voice: subject receives the action (report was written). Active voice is typically clearer and more direct.",
	},
	{
		ID: "g10", Category: "grammar", Difficulty: 2,
		Text: "Which sentence correctly uses \"lie\" vs \"lay\"?",
		Choices: [4]string{
			"I'm going to lay down for a nap.",
			"The dog lied down on the rug.",
			"She laid on the couch all afternoon.",
			"I'm going to lie down for a nap.",
		},
		Answer:      3,
		Explanation: "\"Lie\" (lie/lay/lain) = to recline (no object). \"Lay\" (lay/laid/laid) = to place something (needs an object). \"I lie down\" is correct; \"I lay the book down\" is correct.",
	},
	{
		ID: "g11", Category: "grammar", Difficulty: 2,
		Text: "Which sentence correctly handles neither/nor agreement?",
		Choices: [4]string{
			"Neither the cat nor the dogs was hungry.",
			"Neither the cat nor the dogs were hungry.",
			"Neither the dogs nor the cat were hungry.",
			"Neither the dogs nor the cat was hungry.",
		},
		Answer:      3,
		Explanation: "With neither/nor (and either/or), the verb agrees with the closer subject. \"The cat\" (singular) is closer to the verb, so use \"was.\" If the plural were closer: \"Neither the cat nor the dogs were hungry\" — that would be choice B.",
	},
	{
		ID: "g12", Category: "grammar", Difficulty: 2,
		Text: "Which sentence has correct pronoun-antecedent agreement?",
		Choices: [4]string{
			"Everyone should bring their own lunch.",
			"Everyone should bring his own lunch.",
			"Everyone should bring its own lunch.",
			"Everyone should bring one's own lunch.",
		},
		Answer:      0,
		Explanation: "Modern usage accepts \"their\" as a singular gender-neutral pronoun. \"Everyone...their\" is widely accepted and avoids gender assumptions. \"His\" alone is considered exclusionary in contemporary writing.",
	},
	{
		ID: "g13", Category: "grammar", Difficulty: 2,
		Text: "Which sentence uses an adjective/adverb correctly?",
		Choices: [4]string{
			"I feel badly about what happened.",
			"She did good on the exam.",
			"He ran quick to catch the bus.",
			"I feel bad about what happened.",
		},
		Answer:      3,
		Explanation: "\"Feel\" is a linking verb; it takes an adjective, not an adverb. \"I feel bad\" (adjective) is correct. \"I feel badly\" would mean your sense of touch is impaired. Similarly, \"She did well\" (adverb) is correct.",
	},
	{
		ID: "g14", Category: "grammar", Difficulty: 2,
		Text: "Which sentence has correct subject-verb agreement with \"each\"?",
		Choices: [4]string{
			"Each of the students are responsible.",
			"Each of the students is responsible.",
			"Each students are responsible.",
			"Each student are responsible.",
		},
		Answer:      1,
		Explanation: "\"Each\" is always singular, even when followed by \"of + plural noun.\" The verb must be singular: \"Each of the students is.\" Do not be misled by the plural noun between \"each\" and the verb.",
	},
	{
		ID: "g15", Category: "grammar", Difficulty: 1,
		Text: "Which sentence correctly avoids a double negative?",
		Choices: [4]string{
			"I don't have no money.",
			"I don't have none.",
			"I don't have any money.",
			"I haven't got no money.",
		},
		Answer:      2,
		Explanation: "In standard English, two negatives cancel each other out or create an error. \"Don't have no\" uses two negatives. The correct form uses one: \"I don't have any\" or \"I have no money.\"",
	},

	// ─── SPELLING ────────────────────────────────────────────────────────────

	{
		ID: "s01", Category: "spelling", Difficulty: 1,
		Text: "Which is spelled correctly?",
		Choices: [4]string{
			"Accomodate",
			"Acommodate",
			"Accommodate",
			"Accommodaate",
		},
		Answer:      2,
		Explanation: "\"Accommodate\" has double c and double m. A memory aid: it can accommodate two cots and two mattresses (double c, double m).",
	},
	{
		ID: "s02", Category: "spelling", Difficulty: 1,
		Text: "Which is spelled correctly?",
		Choices: [4]string{
			"Definately",
			"Definitly",
			"Definetely",
			"Definitely",
		},
		Answer:      3,
		Explanation: "\"Definitely\" comes from the root \"finite.\" Think: de-FINITE-ly. The misspelling \"definately\" is extremely common — there is no 'a' in the middle.",
	},
	{
		ID: "s03", Category: "spelling", Difficulty: 1,
		Text: "Which sentence uses the correct word?",
		Choices: [4]string{
			"The weather will effect your plans.",
			"The whether will affect your plans.",
			"The weather will affect your plans.",
			"The weather will effect you're plans.",
		},
		Answer:      2,
		Explanation: "\"Affect\" is usually a verb (to influence); \"effect\" is usually a noun (a result). Memory: Affect is the Action; Effect is the End result.",
	},
	{
		ID: "s04", Category: "spelling", Difficulty: 2,
		Text: "Which is spelled correctly?",
		Choices: [4]string{
			"Occurance",
			"Occurence",
			"Ocurrence",
			"Occurrence",
		},
		Answer:      3,
		Explanation: "\"Occurrence\" has double c and double r. The root is \"occur\" (double r in past tense: occurred, occurring), plus the suffix \"-ence.\"",
	},
	{
		ID: "s05", Category: "spelling", Difficulty: 1,
		Text: "Which sentence uses the correct homophone?",
		Choices: [4]string{
			"Their going to the store.",
			"There going to the store.",
			"They're going to the store.",
			"Theyre going to the store.",
		},
		Answer:      2,
		Explanation: "\"They're\" = they are (contraction). \"Their\" = belonging to them (possessive). \"There\" = a place or filler word. Test: expand the contraction — \"They are going to the store\" makes sense.",
	},
	{
		ID: "s06", Category: "spelling", Difficulty: 1,
		Text: "Which is spelled correctly?",
		Choices: [4]string{
			"Neccessary",
			"Neccesary",
			"Necesary",
			"Necessary",
		},
		Answer:      3,
		Explanation: "\"Necessary\" has one c and two s's. Memory aid: one Collar and two Socks (1c, 2s). Or: it's necessary for a shirt to have one Collar and two Sleeves.",
	},
	{
		ID: "s07", Category: "spelling", Difficulty: 1,
		Text: "Which sentence uses the correct word?",
		Choices: [4]string{
			"Your welcome to join us.",
			"Yor welcome to join us.",
			"You're welcome to join us.",
			"Youre welcome to join us.",
		},
		Answer:      2,
		Explanation: "\"You're\" = you are (contraction). \"Your\" = belonging to you (possessive). Test: \"You are welcome to join us\" — yes, so use you're.",
	},
	{
		ID: "s08", Category: "spelling", Difficulty: 2,
		Text: "Which is spelled correctly?",
		Choices: [4]string{
			"Embarassment",
			"Embarrasment",
			"Embarrassment",
			"Embarassement",
		},
		Answer:      2,
		Explanation: "\"Embarrassment\" has double r and double s. Memory: it's Really Really Super Stressful to be embarrassed (rr, ss).",
	},
	{
		ID: "s09", Category: "spelling", Difficulty: 2,
		Text: "Which sentence uses the correct word?",
		Choices: [4]string{
			"She received a complement on her dress.",
			"She recieved a compliment on her dress.",
			"She received a compliment on her dress.",
			"She recieved a complement on her dress.",
		},
		Answer:      2,
		Explanation: "\"Compliment\" = praise or flattery. \"Complement\" = something that completes or pairs well. Also: \"receive\" follows the \"i before e except after c\" rule.",
	},
	{
		ID: "s10", Category: "spelling", Difficulty: 1,
		Text: "Which is spelled correctly?",
		Choices: [4]string{
			"Seperate",
			"Separrate",
			"Seperrate",
			"Separate",
		},
		Answer:      3,
		Explanation: "\"Separate\" — remember there is A RAT in sepARAte. The 'a' in the middle is the most commonly confused letter.",
	},
	{
		ID: "s11", Category: "spelling", Difficulty: 1,
		Text: "Which word follows the \"i before e\" rule correctly?",
		Choices: [4]string{
			"Recieve",
			"Beleive",
			"Recive",
			"Receive",
		},
		Answer:      3,
		Explanation: "\"I before E, except after C\" — since \"receive\" has a C before the ie/ei combination, use ei: receive. \"Believe\" has no C before it, so it uses ie: believe.",
	},
	{
		ID: "s12", Category: "spelling", Difficulty: 2,
		Text: "Which sentence uses the correct word?",
		Choices: [4]string{
			"The school principle gave a speech.",
			"The school principal gave a speech.",
			"The school princapal gave a speech.",
			"The school principel gave a speech.",
		},
		Answer:      1,
		Explanation: "\"Principal\" (school leader, or main/primary) ends in -al like \"pal\" — the principal is your pal. \"Principle\" = a fundamental rule or belief.",
	},

	// ─── SENTENCE STRUCTURE ──────────────────────────────────────────────────

	{
		ID: "st01", Category: "structure", Difficulty: 1,
		Text: "Which is a grammatically complete sentence?",
		Choices: [4]string{
			"Running through the park on a sunny afternoon.",
			"Although the rain had stopped by noon.",
			"She ran through the park on a sunny afternoon.",
			"Because the weather was finally perfect.",
		},
		Answer:      2,
		Explanation: "A complete sentence needs a subject and a finite verb. Options A is a phrase; B and D are subordinate clauses that cannot stand alone. Only C has a subject (She) and a main verb (ran).",
	},
	{
		ID: "st02", Category: "structure", Difficulty: 1,
		Text: `Which best corrects the run-on: "I went to the store I bought milk"?`,
		Choices: [4]string{
			"I went to the store I, bought milk.",
			"I went to the store, I bought milk.",
			"I went to the store; I bought milk.",
			"I went to the store and, I bought milk.",
		},
		Answer:      2,
		Explanation: "Two independent clauses can be joined with a semicolon, separated with a period, or connected with a coordinating conjunction + comma. A semicolon alone (without a conjunction) is a clean fix.",
	},
	{
		ID: "st03", Category: "structure", Difficulty: 2,
		Text: "Which sentence fixes the misplaced modifier?",
		Choices: [4]string{
			"I almost drove my children to school every day.",
			"Almost every day I drove my children to school.",
			"I drove my children to school almost every day.",
			"I drove almost my children to school every day.",
		},
		Answer:      2,
		Explanation: "\"Almost\" must be placed directly before what it modifies. \"Almost every day\" modifies the frequency — so it belongs next to \"every day,\" not next to \"drove.\"",
	},
	{
		ID: "st04", Category: "structure", Difficulty: 2,
		Text: "Which sentence demonstrates correct parallel structure?",
		Choices: [4]string{
			"The job requires accuracy, to be fast, and showing initiative.",
			"The job requires accuracy, speed, and initiative.",
			"The job requires being accurate, speed, and to show initiative.",
			"The job requires accuracy, being fast, and to show initiative.",
		},
		Answer:      1,
		Explanation: "All items in a list must share the same grammatical form. \"Accuracy, speed, and initiative\" are all nouns. The other options mix nouns, gerunds, and infinitives.",
	},
	{
		ID: "st05", Category: "structure", Difficulty: 2,
		Text: `Which best corrects the fragment: "Because she was tired."?`,
		Choices: [4]string{
			"Because she was tired. She slept.",
			"She slept because she was tired.",
			"Because, she was tired and slept.",
			"Being tired because she slept.",
		},
		Answer:      1,
		Explanation: "A subordinate clause starting with \"because\" cannot stand alone. Attach it to a main clause: \"She slept because she was tired.\" Placing the main clause first or second are both valid.",
	},
	{
		ID: "st06", Category: "structure", Difficulty: 2,
		Text: "Which avoids an unnecessary passive construction?",
		Choices: [4]string{
			"The ball was kicked by the boy.",
			"The ball had been kicked by the boy.",
			"The boy kicked the ball.",
			"It was the ball that the boy kicked.",
		},
		Answer:      2,
		Explanation: "Active voice (subject performs the action) is generally clearer and more direct. Passive is appropriate when the actor is unknown or less important than the receiver.",
	},
	{
		ID: "st07", Category: "structure", Difficulty: 2,
		Text: "Which correctly punctuates an appositive phrase?",
		Choices: [4]string{
			"My friend Sarah who is a doctor gave me advice.",
			"My friend, Sarah, who is a doctor gave me advice.",
			"My friend Sarah, a doctor, gave me advice.",
			"My friend Sarah a doctor gave me advice.",
		},
		Answer:      2,
		Explanation: "A nonrestrictive appositive (extra identifying information) is set off by commas. \"A doctor\" renames and identifies Sarah, so it gets commas. If there's only one friend Sarah, her name is already a nonrestrictive appositive, but the minimal fix is to set off \"a doctor.\"",
	},
	{
		ID: "st08", Category: "structure", Difficulty: 1,
		Text: "Which correctly combines two clauses using a subordinating conjunction?",
		Choices: [4]string{
			"Although I was tired. I finished the work.",
			"I finished the work, although was tired.",
			"Although I was tired, I finished the work.",
			"Although, I was tired, I finished the work.",
		},
		Answer:      2,
		Explanation: "When a subordinate clause (introduced by although, because, if, when, etc.) comes before the main clause, it is followed by a comma. When it comes after, no comma is needed.",
	},
	{
		ID: "st09", Category: "structure", Difficulty: 3,
		Text: "Which sentence most effectively combines these two: \"The storm hit. It caused flooding.\"",
		Choices: [4]string{
			"The storm hit and it caused flooding.",
			"The storm that hit caused flooding.",
			"The storm hit, and it caused flooding.",
			"The storm hit, causing widespread flooding.",
		},
		Answer:      3,
		Explanation: "A participial phrase (\"causing widespread flooding\") tightens the sentence by eliminating the repeated subject and the weak \"it.\" It also lets you add specific detail (widespread) naturally.",
	},
	{
		ID: "st10", Category: "structure", Difficulty: 3,
		Text: "Which sentence best demonstrates varied sentence structure for better flow?",
		Choices: [4]string{
			"She ran. She fell. She got up. She ran. She won.",
			"She ran fast. She fell hard. She got up fast. She ran again. She finally won.",
			"She ran, fell, and got up. Refusing to quit, she raced ahead and won.",
			"Running and falling and getting up and running again, she managed to cross the finish line.",
		},
		Answer:      2,
		Explanation: "Good writing varies sentence length to create rhythm. Option C combines short punchy clauses with a longer one, using a participial phrase for variety. A and B are monotonous; D is a run-on.",
	},
	{
		ID: "st11", Category: "structure", Difficulty: 3,
		Text: "Which sentence avoids an awkward dangling infinitive?",
		Choices: [4]string{
			"To improve your writing, practice is essential.",
			"To improve your writing, you must practice.",
			"To improve your writing, it requires practice.",
			"To improve your writing, practicing is what you need.",
		},
		Answer:      1,
		Explanation: "The infinitive phrase \"To improve your writing\" must modify the subject of the main clause. Only \"you\" can improve your writing — so \"you must practice\" is correct. In A/C/D, \"practice,\" \"it,\" and \"practicing\" are the subjects, which can't do the improving.",
	},
	{
		ID: "st12", Category: "structure", Difficulty: 2,
		Text: "Which sentence uses a relative clause without a vague pronoun reference?",
		Choices: [4]string{
			"I told my friend that she should call her boss, which upset her.",
			"I upset my friend by telling her to call her boss.",
			"My telling her to call her boss upset my friend.",
			"I told her to call her boss which made her upset.",
		},
		Answer:      1,
		Explanation: "\"Which\" in option A has no clear antecedent — did the telling, the calling, or the boss upset her? Option B eliminates the pronoun issue entirely by restructuring the sentence with a clear subject and direct verb.",
	},

	// ─── WRITING BEST PRACTICES ──────────────────────────────────────────────

	{
		ID: "bp01", Category: "practices", Difficulty: 1,
		Text: "Which version is most concise without losing meaning?",
		Choices: [4]string{
			"Due to the fact that it was raining, we stayed inside.",
			"On account of the rainy conditions, we stayed inside.",
			"Because it was raining, we stayed inside.",
			"Given that there was rain, we made the decision to stay inside.",
		},
		Answer:      2,
		Explanation: "\"Due to the fact that\" is almost always replaceable with \"because.\" Trim wordy phrases to their core: due to the fact that → because; in the event that → if; at this point in time → now.",
	},
	{
		ID: "bp02", Category: "practices", Difficulty: 1,
		Text: "Which sentence avoids a cliché?",
		Choices: [4]string{
			"At the end of the day, we need to think outside the box.",
			"When all is said and done, we need out-of-the-box thinking.",
			"Ultimately, we need creative solutions to this challenge.",
			"At the end of the day, we need to push the envelope.",
		},
		Answer:      2,
		Explanation: "Clichés (\"at the end of the day,\" \"think outside the box,\" \"push the envelope\") are exhausted phrases that weaken writing. Replace them with specific, fresh language that actually conveys your meaning.",
	},
	{
		ID: "bp03", Category: "practices", Difficulty: 1,
		Text: "Which demonstrates the clearest word choice?",
		Choices: [4]string{
			"She utilized the implement to facilitate the task completion.",
			"She availed herself of the tool to effect the task's accomplishment.",
			"She made use of the tool in order to complete the task.",
			"She used the tool to complete the task.",
		},
		Answer:      3,
		Explanation: "Prefer simple, direct words over unnecessarily complex synonyms. \"Use\" is clearer than \"utilize\"; \"complete\" is cleaner than \"facilitate completion.\" Complexity for its own sake obscures meaning.",
	},
	{
		ID: "bp04", Category: "practices", Difficulty: 2,
		Text: "Which is the best topic sentence for a paragraph about climate change threats?",
		Choices: [4]string{
			"There are many things to consider about climate change.",
			"Climate change is a topic that is very important today.",
			"Climate change poses three immediate threats to coastal cities.",
			"I want to talk about climate change and how it affects people.",
		},
		Answer:      2,
		Explanation: "A strong topic sentence is specific and announces exactly what the paragraph will cover. Option C tells the reader precisely what to expect (three threats, coastal cities). The others are vague or use first-person where inappropriate.",
	},
	{
		ID: "bp05", Category: "practices", Difficulty: 2,
		Text: "Which uses the most specific, vivid language?",
		Choices: [4]string{
			"The dog made a noise.",
			"The old dog made a loud sound.",
			"The dog vocalized in a loud manner.",
			"The old hound bayed at the rising moon.",
		},
		Answer:      3,
		Explanation: "Specific verbs and nouns create vivid, engaging prose. \"Bayed\" is more precise than \"made a noise.\" Concrete details (\"old hound,\" \"rising moon\") place the reader in the scene without vague filler.",
	},
	{
		ID: "bp06", Category: "practices", Difficulty: 1,
		Text: "Which sentence avoids redundancy?",
		Choices: [4]string{
			"She returned back to her hometown.",
			"She came back and returned to her hometown.",
			"She returned to her hometown.",
			"She went back, returning to her hometown.",
		},
		Answer:      2,
		Explanation: "\"Return back\" is redundant — \"return\" already means to go back. Other common redundancies: \"advance forward,\" \"past history,\" \"free gift,\" \"end result,\" \"final outcome.\"",
	},
	{
		ID: "bp07", Category: "practices", Difficulty: 2,
		Text: "Which paragraph demonstrates the best structure?",
		Choices: [4]string{
			"Dogs make good pets. Cats also make good pets. Fish can be pets too.",
			"I think dogs are good pets. I have had dogs. My dog is named Rex.",
			"Dogs are pets. Dogs are loyal. Dogs are trainable. Dogs are friendly.",
			"Dogs make outstanding companions. Their loyalty, trainability, and affection make them uniquely suited to family life.",
		},
		Answer:      3,
		Explanation: "A good paragraph opens with a clear topic sentence, then develops it with specific supporting details. Option D states a claim and immediately supports it. The others list disconnected facts or repeat the same idea.",
	},
	{
		ID: "bp08", Category: "practices", Difficulty: 1,
		Text: "Which best avoids wordiness?",
		Choices: [4]string{
			"In the event that you cannot attend, please notify us.",
			"If you cannot attend, please notify us.",
			"Should the situation arise in which you are unable to attend, we would appreciate notification.",
			"In the case that you might possibly be unable to attend, please do notify us.",
		},
		Answer:      1,
		Explanation: "Wordy phrases should be replaced with concise equivalents: \"in the event that\" → \"if\"; \"at this point in time\" → \"now\"; \"in spite of the fact that\" → \"although.\"",
	},
	{
		ID: "bp09", Category: "practices", Difficulty: 2,
		Text: "Which demonstrates appropriate tone for formal academic writing?",
		Choices: [4]string{
			"So basically, climate change is like, really bad for everyone.",
			"OMG climate change is such a huge problem for all of us!!!",
			"Climate change is bad. Very bad. Something must be done.",
			"Climate change presents significant and measurable risks to global ecosystems.",
		},
		Answer:      3,
		Explanation: "Formal writing uses precise language, avoids slang and contractions, omits filler words (basically, like, so), and maintains an objective, measured tone. It does not use exclamation marks for emphasis.",
	},
	{
		ID: "bp10", Category: "practices", Difficulty: 2,
		Text: "Which sentence \"shows\" rather than \"tells\"?",
		Choices: [4]string{
			"She was very nervous before her speech.",
			"She felt nervous and scared as she walked onstage.",
			"Her hands trembled as she gripped the podium, her mouth gone dry.",
			"Being nervous is something she experienced before speeches.",
		},
		Answer:      2,
		Explanation: "\"Show, don't tell\" means using specific sensory details instead of abstract labels. \"Hands trembled,\" \"gripped the podium,\" \"mouth gone dry\" put the reader in the character's body. Options A and B merely label the emotion.",
	},
	{
		ID: "bp11", Category: "practices", Difficulty: 2,
		Text: "Which transition best signals a contrast between two ideas?",
		Choices: [4]string{
			"The study showed strong results. Furthermore, the sample size was small.",
			"The study showed strong results. In addition, the sample size was small.",
			"The study showed strong results. However, the sample size was small.",
			"The study showed strong results. Consequently, the sample size was small.",
		},
		Answer:      2,
		Explanation: "\"However\" signals contrast or a counterpoint. \"Furthermore\" and \"in addition\" signal continuation or addition. \"Consequently\" signals a result. A small sample size is a limitation that contrasts with strong results.",
	},
	{
		ID: "bp12", Category: "practices", Difficulty: 3,
		Text: "Which revision best applies the principle of \"cutting to the bone\"?",
		Choices: [4]string{
			"It is important that writers avoid the use of unnecessary words.",
			"Writers should avoid the use of unnecessary words.",
			"Writers should avoid unnecessary words.",
			"In writing, avoiding the usage of unnecessary wordy language is important.",
		},
		Answer:      2,
		Explanation: "\"Avoid unnecessary words\" is redundant — \"avoid\" already implies cutting. \"The use of\" adds nothing. \"It is important that\" is a weak opener. Option C is the leanest version that retains full meaning.",
	},
}

func GetQuestions(category string, difficulty int, count int, shuffle bool) []Question {
	var pool []Question
	for _, q := range allQuestions {
		if category != "" && category != "mixed" && q.Category != category {
			continue
		}
		if difficulty > 0 && q.Difficulty > difficulty {
			continue
		}
		pool = append(pool, q)
	}
	if shuffle {
		rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	}
	if count > 0 && count < len(pool) {
		return pool[:count]
	}
	return pool
}

func CategoryLabel(id string) string {
	for _, c := range Categories {
		if c.ID == id {
			return c.Label
		}
	}
	return "Mixed"
}
