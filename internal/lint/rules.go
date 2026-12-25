// Package lint reads commit messages the way a careful reviewer would.
package lint

// Levels of a rule.
const (
	Bad  = "bad"  // the changelog or the version would come out wrong
	Warn = "warn" // people will stumble over it
	Info = "info"
)

// Rule is an entry of the catalog.
type Rule struct {
	Code  string `json:"code"`
	Level string `json:"level"`
	Title string `json:"title"`
	Why   string `json:"why"`
	Bad   string `json:"bad"`
	Good  string `json:"good"`
}

// Rules lists what is looked for. The examples are also the tests.
var Rules = []Rule{
	{"no-type", Bad, "The first line has no type", "The commit is in no changelog and raises no version.", "Add oolong to the menu", "feat: add oolong to the menu"},
	{"no-space", Bad, "No space after the colon", "Tools do not take it for a type then.", "fix:close the lid", "fix: close the lid"},
	{"unknown-type", Bad, "A type the settings do not have", "The commit counts for nothing.", "feature: add a timer", "feat: add a timer"},
	{"unknown-scope", Bad, "A scope the settings do not have", "The same part ends up under two names.", "fix(kitchn): close the lid", "fix(kitchen): close the lid"},
	{"no-blank-line", Bad, "The second line is not empty", "Git takes both lines for the subject.", "fix: close the lid\nIt let the steam out.", "fix: close the lid\n\nIt let the steam out."},
	{"breaking-lost", Bad, "A breaking change that is not recognised", "It has to be written BREAKING CHANGE, with a colon; otherwise the major number stays.", "feat: weigh in grams\n\nBreaking change: ounces are gone", "feat: weigh in grams\n\nBREAKING CHANGE: ounces are gone"},
	{"left-over", Bad, "A fixup that was not squashed", "It was meant to disappear in a rebase.", "fixup! fix: close the lid", "fix: close the lid"},
	{"revert-blind", Warn, "A revert that does not say of what", "Without the hash both commits stay in the notes.", "revert: add a timer", "revert: add a timer\n\nRefs: 676104e"},
	{"header-long", Warn, "A long first line", "Lists cut it off.", "fix: close the lid of the big kettle before the water boils over and wets the stove", "fix: close the lid before the water boils over"},
	{"vague", Warn, "A description that says nothing", "In the changelog it stands alone, without the diff.", "fix: bug", "fix: close the lid"},
	{"upper-type", Warn, "A type in capitals", "It works here, but not with every tool.", "Fix: close the lid", "fix: close the lid"},
	{"full-stop", Info, "A full stop at the end", "The first line is a title.", "fix: close the lid.", "fix: close the lid"},
	{"capital", Info, "A description that starts with a capital", "Entries of a changelog look uneven.", "fix: Close the lid", "fix: close the lid"},
	{"past-tense", Info, "Not written as an instruction", "Git itself writes Merge and Revert, so the log reads as one.", "fix: closed the lid", "fix: close the lid"},
	{"breaking-silent", Info, "A breaking change without a word on what to do", "Whoever updates has to find out alone.", "feat!: weigh in grams", "feat!: weigh in grams\n\nBREAKING CHANGE: multiply ounces by 28.35"},
	{"body-long", Info, "Long lines in the text", "Git does not wrap them.", "fix: close the lid\n\nThe steam went out of the kettle and into the small kitchen, where it settled on the window and the walls.", "fix: close the lid\n\nThe steam went out of the kettle."},
}

func rule(code string) Rule {
	for _, r := range Rules {
		if r.Code == code {
			return r
		}
	}
	return Rule{Code: code, Level: Info, Title: code}
}
