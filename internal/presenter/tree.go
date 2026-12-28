package presenter

import (
	"slices"
	"strings"

	"pvfforge/internal/index"
)

type TreeNode struct {
	Path     string
	Name     string
	Label    string
	Color    string
	IsDir    bool
	Count    int
	Children []*TreeNode
}

type NodeLookup func(filePath string) (label, color string)

func BuildDirTree(paths []string) []*TreeNode {
	return BuildDirTreeWithLabels(paths, nil)
}

func BuildDirTreeWithLabels(paths []string, lookup NodeLookup) []*TreeNode {
	if !slices.IsSorted(paths) {
		paths = slices.Sorted(slices.Values(paths))
	}
	b := treeBuilder{
		slab:   make([]TreeNode, 0, min(len(paths)+len(paths)/8+16, 1<<16)),
		lookup: lookup,
	}
	return b.level(paths, 0)
}

func FilterPaths(paths []string, query string) []string {
	return FilterPathsWithLabels(paths, query, nil)
}

func FilterPathsWithLabels(paths []string, query string, lookup NodeLookup) []string {
	terms := strings.Fields(index.NormalizeZH(strings.ReplaceAll(query, "\\", "/")))
	if len(terms) == 0 {
		return paths
	}

	useLabels := slices.ContainsFunc(terms, func(t string) bool {
		return strings.IndexFunc(t, func(r rune) bool { return r >= 0x80 }) >= 0
	})
	labels := labelSearcher{lookup: lookup, dirs: map[string]string{}}
	var out []string
next:
	for _, p := range paths {
		folded := index.NormalizeZH(p)
		label, loaded := "", !useLabels
		for _, t := range terms {
			if strings.Contains(folded, t) {
				continue
			}
			if !loaded {
				label, loaded = labels.text(p), true
			}
			if !strings.Contains(label, t) {
				continue next
			}
		}
		out = append(out, p)
	}
	return out
}

type labelSearcher struct {
	lookup NodeLookup
	dirs   map[string]string
}

func (l *labelSearcher) text(p string) string {
	var parts []string
	if l.lookup != nil {
		if name, _ := l.lookup(p); name != "" {
			parts = append(parts, index.NormalizeZH(name))
		}
	}
	if label := DescribeFile(p, p); label != "" {
		parts = append(parts, index.NormalizeZH(label))
	}
	if slash := strings.LastIndexByte(p, '/'); slash > 0 {
		parts = append(parts, l.dir(p[:slash]))
	}
	return strings.Join(parts, "\n")
}

func (l *labelSearcher) dir(dir string) string {
	if text, ok := l.dirs[dir]; ok {
		return text
	}
	name, text := dir, ""
	if slash := strings.LastIndexByte(dir, '/'); slash >= 0 {
		name, text = dir[slash+1:], l.dir(dir[:slash])
	}
	if label := DescribeDir(dir, name); label != "" {
		text += "\n" + index.NormalizeZH(label)
	}
	l.dirs[dir] = text
	return text
}

type treeBuilder struct {
	slab   []TreeNode
	lookup NodeLookup
}

func (b *treeBuilder) node(n TreeNode) *TreeNode {
	if len(b.slab) == cap(b.slab) {
		b.slab = make([]TreeNode, 0, 1<<12)
	}
	b.slab = append(b.slab, n)
	return &b.slab[len(b.slab)-1]
}

func (b *treeBuilder) level(paths []string, skip int) []*TreeNode {
	var dirs, files []*TreeNode
	for i := 0; i < len(paths); {
		p := paths[i]
		rest := p[skip:]
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			if rest != "" && (i == 0 || paths[i-1] != p) {
				var label, color string
				if b.lookup != nil {
					label, color = b.lookup(p)
				}
				if label == "" {
					label = DescribeFile(p, rest)
				}
				files = append(files, b.node(TreeNode{Path: p, Name: rest, Label: label, Color: color, Count: 1}))
			}
			i++
			continue
		}
		prefix := p[:skip+slash+1]
		j := i + 1
		for j < len(paths) && strings.HasPrefix(paths[j], prefix) {
			j++
		}
		dirPath := prefix[:len(prefix)-1]
		dirName := rest[:slash]
		n := b.node(TreeNode{Path: dirPath, Name: dirName, Label: DescribeDir(dirPath, dirName), IsDir: true})
		n.Children = b.level(paths[i:j], len(prefix))
		for _, c := range n.Children {
			n.Count += c.Count
		}
		dirs = append(dirs, n)
		i = j
	}
	slices.SortStableFunc(dirs, func(x, y *TreeNode) int { return strings.Compare(x.Name, y.Name) })
	return append(dirs, files...)
}
