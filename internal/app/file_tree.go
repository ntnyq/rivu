package app

import (
	"path"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

type fileTreeState struct {
	search        *ui.Signal[string]
	paths         []string
	query         string
	all, filtered *fileOutline
}

type fileOutline struct {
	outline  *ui.TreeElement[string, string]
	expanded *ui.Set[string]
	selected *ui.Signal[string]
	roots    []string
	nodes    map[string]*fileNode
}

type fileNode struct {
	children []string
	indices  []int
}

func (s *fileTreeState) visible(files []session.File) *fileOutline {
	if s.all == nil || !slices.EqualFunc(s.paths, files, func(p string, f session.File) bool { return p == f.Path }) {
		s.paths = s.paths[:0]
		for _, file := range files {
			s.paths = append(s.paths, file.Path)
		}
		s.all = buildFileOutline(s.paths, "")
		s.query = ""
		s.filtered = nil
	}
	if s.search == nil {
		s.search = ui.NewSignal("")
	}
	query := strings.ToLower(strings.TrimSpace(s.search.Get()))
	if query == "" {
		s.query = ""
		s.filtered = nil
		return s.all
	}
	if query != s.query {
		s.filtered = buildFileOutline(s.paths, query)
		s.query = query
	}
	return s.filtered
}

func buildFileOutline(paths []string, query string) *fileOutline {
	tree := &fileOutline{
		selected: ui.NewSignal(""),
		nodes:    make(map[string]*fileNode),
	}

	for i, name := range paths {
		if query != "" && !strings.Contains(strings.ToLower(name), query) {
			continue
		}
		for current := name; current != "."; current = path.Dir(current) {
			node := tree.nodes[current]
			if node == nil {
				node = &fileNode{}
				tree.nodes[current] = node
			}
			node.indices = append(node.indices, i)
		}
	}
	for name := range tree.nodes {
		if dir := path.Dir(name); dir != "." {
			parent := tree.nodes[dir]
			parent.children = append(parent.children, name)
		} else {
			tree.roots = append(tree.roots, name)
		}
	}
	slices.Sort(tree.roots)
	var expanded []string
	for name, node := range tree.nodes {
		if node.children != nil {
			slices.Sort(node.children)
			expanded = append(expanded, name)
		}
	}
	tree.expanded = ui.NewSet(expanded...)
	return tree
}

// A filtered outline contains only matching descendants, including for directory priority changes.
func fileTree(files []session.File, state *fileTreeState, enabled bool, change func([]int, int)) ui.Element {
	c := ui.Current()
	if state.search == nil {
		state.search = ui.NewSignal("")
	}
	ui.TextInput(state.search).Placeholder(locales.FilesSearch()).Label(locales.FilesSearch())
	var changes revision
	return ui.Column().Style(style.MinHeight(0)).Children(func() {
		ui.Dynamic(func() {
			changes.observe()
			tree := state.visible(files)
			labels := [...]string{locales.FilesPrioritySkip(), locales.FilesPriorityNormal(), locales.FilesPriorityHigh()}
			tree.outline = ui.Tree(tree.roots, func(name string) string { return name }, func(name string) []string {
				return tree.nodes[name].children
			}, func(name string, _ ui.TreeRow) {
				indices := tree.nodes[name].indices
				var size int64
				priority := files[indices[0]].Priority
				for _, i := range indices {
					size += files[i].Size
					if files[i].Priority != priority {
						priority = -1
					}
				}
				label := locales.FilesPriorityMixed()
				if priority >= 0 && priority < len(labels) {
					label = labels[priority]
				}
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
					ui.Text(path.Base(name)).Style(style.FontSize(11), style.SingleLine(true)).Tooltip(name)
					ui.Row().Style(style.Gap(6)).Children(func() {
						ui.Text(bytes(size)).Style(style.FontSize(10), style.Grow(1))
						menuControl(name+" "+locales.FilesPriorityLabel(), label).Disabled(!enabled).Menu(func(m *ui.Menu) {
							for i, label := range labels {
								m.Item(label).Checked(priority == i).OnClick(func() {
									change(indices, i)
									changes.refresh()
								})
							}
						})
					})
				})
			}).Expanded(tree.expanded).Indent(10).Select(tree.selected).RowLabel(path.Base)

			const previewRows = 5
			rowHeight := c.Theme().Space(2) + 40
			tree.outline.RowHeight(rowHeight).Label(locales.FilesTitle()).Style(style.Height(float32(min(previewRows, len(tree.nodes)))*rowHeight), style.Grow(1), style.MinHeight(0)).Key("files")
		})
	})
}

func parseTags(raw string) []string {
	var tags []string
	seen := map[string]bool{}
	for _, tag := range strings.Split(raw, ",") {
		tag = strings.TrimSpace(tag)
		if tag != "" && !seen[tag] {
			tags = append(tags, tag)
			seen[tag] = true
		}
	}
	return tags
}
