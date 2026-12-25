// Package demo writes a made-up repository with the history of a small
// program for a tea shop: a few releases, one with a number that is too
// small, and commits that wait for the next one.
package demo

import (
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/repo"
)

// story lists commits, oldest first. A line that starts with "@" tags the
// commit before it; "side" and "join" start and merge a branch.
var story = []string{
	"feat: list the teas in stock",
	"feat(menu): show prices beside the teas",
	"docs: explain how to add a tea",
	"@v0.1.0 first tasting",
	"fix(menu): sort teas by name, whatever their case",
	"feat(kettle): warn when the water is too hot for green tea\n\nCloses #4",
	"test(kettle): the temperatures of all teas",
	"@v0.2.0 warmer",
	"fix: do not count empty tins as stock (#7)",
	"@v0.2.1",
	"feat(orders): take orders from the counter",
	"feat(orders): print a slip for the kitchen",
	"feat(menu)!: weigh tea in grams\n\nBREAKING CHANGE: ounces in `menu.json` are no longer read; multiply them by 28.35",
	"docs: a page for the people at the counter",
	"@v1.0.0 open for business",
	"perf(orders): look up teas without reading the whole menu",
	"fix(kettle): keep the lid closed until the water is off\n\nRefs: #15",
	"@v1.0.1",
	"feat(menu): mark teas without caffeine",
	"ci: run the tests on every push",
	"@v1.1.0 evening teas",
	"feat(orders): split a bill among guests",
	"fix(orders): round to whole cents",
	"@v1.1.1",
	"side",
	"feat(kettle): remember the last temperature",
	"fix(kettle): show degrees in the unit of the shop",
	"join Merge branch 'kettle-memory'",
	"refactor(menu): one type for all prices",
	"fix(menu): read files saved with a byte order mark (#23)",
	"@v1.2.0 a kettle with a memory",
	"fix(orders): a tip is no longer taxed\n\nCloses #27",
	"chore: update the year in the license",
	"@v1.2.1",
	"feat(orders): discounts for regular guests",
	"Fix typo",
	"fix(menu): Prices above 100 lined up wrong.",
	"feat(kettle): whistle in three keys",
	"!revert: whistle in three keys",
	"feat(menu): search teas by aroma\n\nCloses #31",
	"fix(kettle): keep steeping time when the power fails (#33)",
	"docs(orders): how discounts add up",
	"feat(orders)!: number orders per day\n\nLong numbers were hard to call out.\n\nBREAKING CHANGE: order numbers start at 1 every morning; use the new field `day` to tell them apart\nRefs: #29",
	"perf(menu): keep the parsed menu in memory",
	"feat(menu): show today's cake\n\nbreaking change: the field `extra` is gone",
	"test(menu): a menu without any tea",
}

// Write puts the repository into a folder that has none.
func Write(dir string) error {
	b, err := repo.Create(dir)
	if err != nil {
		return err
	}
	b.Remote("https://git.example.com/teahouse/kettle.git")
	at := time.Date(2026, 1, 12, 9, 20, 0, 0, time.FixedZone("", 3600))
	people := []string{"Ada Example", "Sam Example", "Ada Example", "Kim Example"}
	var head, trunk repo.Hash
	for i, s := range story {
		if tag, ok := strings.CutPrefix(s, "@"); ok {
			name, text, _ := strings.Cut(tag, " ")
			b.Tag(name, head, text)
			at = at.AddDate(0, 0, 5)
			continue
		}
		if s == "side" {
			trunk = head
			continue
		}
		at = at.Add(time.Duration(19+i*7%11) * time.Hour)
		var parents []repo.Hash
		if head != (repo.Hash{}) {
			parents = append(parents, head)
		}
		who := people[i%len(people)]
		if m, ok := strings.CutPrefix(s, "join "); ok {
			s, parents = m, []repo.Hash{trunk, head}
		}
		if m, ok := strings.CutPrefix(s, "!"); ok {
			s = m + "\n\nThe neighbours complained.\n\nRefs: " + head.Short()
		}
		head = b.Commit(who, at, s, parents...)
	}
	return b.Finish(head)
}
