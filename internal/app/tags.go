package app

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

type tagDraft struct {
	tokens *ui.Signal[[]string]
	query  *ui.Signal[string]
}

func tagOptions(tasks []session.Task) []string {
	var tags []string
	seen := make(map[string]bool)
	for i := range tasks {
		for _, tag := range tasks[i].Tags {
			if !seen[tag] {
				tags = append(tags, tag)
				seen[tag] = true
			}
		}
	}
	return tags
}

func (d *tagDraft) field(initial []string, options func() []string) {
	if d.tokens == nil {
		d.tokens = ui.NewSignalFunc(slices.Clone(initial), slices.Equal[[]string])
		d.query = ui.NewSignal("")
	}
	ui.Text(locales.TransferTags()).Style(s.FontSize(12))
	ui.TokenField(d.tokens, func() []string {
		query := strings.ToLower(strings.TrimSpace(d.query.Get()))
		var matches []string
		for _, tag := range options() {
			if strings.Contains(strings.ToLower(tag), query) {
				matches = append(matches, tag)
			}
		}
		return matches
	}).Label(locales.TransferTags()).Query(d.query).Style(s.Width(s.Fill))
}

// Include the final tag even when Save is clicked before Enter.
func (d *tagDraft) values() []string {
	if d.tokens == nil {
		return nil
	}
	tags := slices.Clone(d.tokens.Peek())
	for tag := range strings.SplitSeq(d.query.Peek(), ",") {
		tag = strings.TrimSpace(tag)
		if tag != "" && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags
}

func (d *tagDraft) commit() []string {
	tags := d.values()
	d.tokens.Set(tags)
	d.query.Set("")
	return tags
}
