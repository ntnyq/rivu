package app

import (
	"path"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/ntnyq/rivu/internal/session"
	"github.com/ntnyq/rivu/locales"
)

type fileTreeState struct {
	search        string
	paths         []string
	query         string
	all, filtered *fileOutline
}

type fileOutline struct {
	outline  ui.OutlineState[string]
	selected int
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
	query := strings.ToLower(strings.TrimSpace(s.search))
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
		outline:  ui.OutlineState[string]{Generation: 1, Indent: 10},
		selected: -1,
		nodes:    make(map[string]*fileNode),
	}
	tree.outline.List.Selected = &tree.selected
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
	for name, node := range tree.nodes {
		if node.children != nil {
			slices.Sort(node.children)
			tree.outline.Open.Add(name)
		}
	}
	return tree
}

// A filtered outline contains only matching descendants, including for directory priority changes.
func fileTree(c *ui.Context, files []session.File, state *fileTreeState, enabled bool, change func([]int, int)) ui.Element {
	ui.TextInput(c, &state.search).Label(locales.FilesSearch()).Placeholder(locales.FilesSearch())
	tree := state.visible(files)
	labels := [...]string{locales.FilesPrioritySkip(), locales.FilesPriorityNormal(), locales.FilesPriorityHigh()}
	outline := ui.Outline(c.Key("files"), &tree.outline, tree.roots, func(name string) []string {
		return tree.nodes[name].children
	}, func(name string) {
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
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, path.Base(name)).FontSize(11).SingleLine().Tooltip(name)
			ui.Row(c).Gap(6).Children(func() {
				ui.Text(c, bytes(size)).FontSize(10).Grow(1)
				menuControl(c, name+" "+locales.FilesPriorityLabel(), label).Disabled(!enabled).Menu(func(m *ui.Menu) {
					for i, label := range labels {
						if m.Item(label).Checked(priority == i).Chosen() {
							change(indices, i)
						}
					}
				})
			})
		})
	})
	const previewRows = 5
	rowHeight := c.Theme().Space(2) + 40
	return outline.Label(locales.FilesTitle()).Height(float32(min(previewRows, tree.outline.Rows())) * rowHeight)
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
