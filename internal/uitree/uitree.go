package uitree

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type rawNode struct {
	Text        string    `xml:"text,attr"`
	Hint        string    `xml:"hint,attr"`
	ResourceID  string    `xml:"resource-id,attr"`
	Class       string    `xml:"class,attr"`
	ContentDesc string    `xml:"content-desc,attr"`
	Clickable   string    `xml:"clickable,attr"`
	Enabled     string    `xml:"enabled,attr"`
	Focusable   string    `xml:"focusable,attr"`
	Scrollable  string    `xml:"scrollable,attr"`
	Checked     string    `xml:"checked,attr"`
	Bounds      string    `xml:"bounds,attr"`
	Children    []rawNode `xml:"node"`
}

type rawHierarchy struct {
	Nodes []rawNode `xml:"node"`
}

type Element struct {
	Ref        string `json:"ref"`
	Role       string `json:"role"`
	Label      string `json:"label,omitempty"`
	ResourceID string `json:"id,omitempty"`
	Clickable  bool   `json:"clickable,omitempty"`
	Scrollable bool   `json:"scrollable,omitempty"`
	Checked    bool   `json:"checked,omitempty"`
	CenterX    int    `json:"x"`
	CenterY    int    `json:"y"`
	Bounds     string `json:"bounds"`
}

type CompactTree struct {
	Elements       []Element `json:"elements"`
	RawBytes       int       `json:"raw_bytes"`
	CompactBytes   int       `json:"compact_bytes"`
	ReductionPct   float64   `json:"reduction_pct"`
}

var boundsRe = regexp.MustCompile(`\[(\d+),(\d+)\]\[(\d+),(\d+)\]`)

func ParseAndroidXML(xmlData string) (CompactTree, error) {
	var h rawHierarchy
	if err := xml.Unmarshal([]byte(xmlData), &h); err != nil {
		return CompactTree{}, fmt.Errorf("parse uiautomator xml: %w", err)
	}

	var elems []Element
	counter := 0

	var walk func(nodes []rawNode)
	walk = func(nodes []rawNode) {
		for _, n := range nodes {
			clickable := n.Clickable == "true"
			scrollable := n.Scrollable == "true"
			checked := n.Checked == "true"
			label := strings.TrimSpace(n.Text)
			if label == "" {
				label = strings.TrimSpace(n.ContentDesc)
			}
			if label == "" {
				label = strings.TrimSpace(n.Hint)
			}
			shortID := shortResourceID(n.ResourceID)
			role := shortClass(n.Class)

			if clickable || scrollable || label != "" || isInputRole(role) {
				cx, cy, valid := centerOf(n.Bounds)
				if valid {
					counter++
					elems = append(elems, Element{
						Ref:        fmt.Sprintf("@e%d", counter),
						Role:       role,
						Label:      label,
						ResourceID: shortID,
						Clickable:  clickable,
						Scrollable: scrollable,
						Checked:    checked,
						CenterX:    cx,
						CenterY:    cy,
						Bounds:     n.Bounds,
					})
				}
			}
			walk(n.Children)
		}
	}
	walk(h.Nodes)

	tree := CompactTree{
		Elements: elems,
		RawBytes: len(xmlData),
	}
	rendered := tree.RenderText()
	tree.CompactBytes = len(rendered)
	if tree.RawBytes > 0 {
		red := (1.0 - float64(tree.CompactBytes)/float64(tree.RawBytes)) * 100.0
		if red < 0 {
			red = 0
		}
		tree.ReductionPct = red
	}
	return tree, nil
}

func (c CompactTree) RenderText() string {
	var b strings.Builder
	for _, e := range c.Elements {
		var flags []string
		if e.Clickable {
			flags = append(flags, "tap")
		}
		if e.Scrollable {
			flags = append(flags, "scroll")
		}
		if e.Checked {
			flags = append(flags, "checked")
		}
		flagStr := ""
		if len(flags) > 0 {
			flagStr = " [" + strings.Join(flags, ",") + "]"
		}
		idStr := ""
		if e.ResourceID != "" {
			idStr = " #" + e.ResourceID
		}
		labelStr := ""
		if e.Label != "" {
			labelStr = fmt.Sprintf(" %q", e.Label)
		}
		fmt.Fprintf(&b, "%s %s%s%s%s (%d,%d)\n", e.Ref, e.Role, idStr, labelStr, flagStr, e.CenterX, e.CenterY)
	}
	return b.String()
}

func (c CompactTree) RenderJSON() (string, error) {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func (c CompactTree) FindRef(ref string) (Element, bool) {
	for _, e := range c.Elements {
		if e.Ref == ref {
			return e, true
		}
	}
	return Element{}, false
}

// FindByText locates an element by label (exact case-insensitive first, then substring).
func (c CompactTree) FindByText(query string) (Element, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return Element{}, false
	}
	for _, e := range c.Elements {
		if strings.ToLower(e.Label) == q {
			return e, true
		}
	}
	for _, e := range c.Elements {
		if strings.Contains(strings.ToLower(e.Label), q) {
			return e, true
		}
	}
	return Element{}, false
}

// FindByID locates an element by short resource-id (exact first, then case-insensitive substring).
func (c CompactTree) FindByID(id string) (Element, bool) {
	q := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(id, "#")))
	if q == "" {
		return Element{}, false
	}
	for _, e := range c.Elements {
		if strings.ToLower(e.ResourceID) == q {
			return e, true
		}
	}
	for _, e := range c.Elements {
		if strings.Contains(strings.ToLower(e.ResourceID), q) {
			return e, true
		}
	}
	return Element{}, false
}

// Filter returns all elements matching query across label, resource-id, or role.
func (c CompactTree) Filter(query string) []Element {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return c.Elements
	}
	var out []Element
	for _, e := range c.Elements {
		if strings.Contains(strings.ToLower(e.Label), q) ||
			strings.Contains(strings.ToLower(e.ResourceID), q) ||
			strings.Contains(strings.ToLower(e.Role), q) {
			out = append(out, e)
		}
	}
	return out
}

// Match locates an element by resource-id (when id != "") or label text (when text != "").
func (c CompactTree) Match(text, id string) (Element, bool) {
	if strings.TrimSpace(id) != "" {
		return c.FindByID(id)
	}
	if strings.TrimSpace(text) != "" {
		return c.FindByText(text)
	}
	return Element{}, false
}

// SuggestSummary returns a compact hint listing up to limit visible elements for AI self-correction.
func (c CompactTree) SuggestSummary(limit int) string {
	if len(c.Elements) == 0 {
		return "(no elements in last dump)"
	}
	if limit <= 0 || limit > len(c.Elements) {
		limit = len(c.Elements)
	}
	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		e := c.Elements[i]
		desc := e.Ref
		if e.ResourceID != "" {
			desc += " #" + e.ResourceID
		}
		if e.Label != "" {
			desc += fmt.Sprintf(" %q", e.Label)
		}
		parts = append(parts, desc)
	}
	return strings.Join(parts, ", ")
}

func centerOf(bounds string) (int, int, bool) {
	m := boundsRe.FindStringSubmatch(bounds)
	if len(m) != 5 {
		return 0, 0, false
	}
	x1, _ := strconv.Atoi(m[1])
	y1, _ := strconv.Atoi(m[2])
	x2, _ := strconv.Atoi(m[3])
	y2, _ := strconv.Atoi(m[4])
	if x2 <= x1 || y2 <= y1 {
		return 0, 0, false
	}
	return (x1 + x2) / 2, (y1 + y2) / 2, true
}

func shortResourceID(id string) string {
	if idx := strings.LastIndex(id, "/"); idx >= 0 && idx+1 < len(id) {
		return id[idx+1:]
	}
	return id
}

func shortClass(cls string) string {
	if idx := strings.LastIndex(cls, "."); idx >= 0 && idx+1 < len(cls) {
		return cls[idx+1:]
	}
	return cls
}

func isInputRole(role string) bool {
	return strings.Contains(strings.ToLower(role), "edittext") || strings.Contains(strings.ToLower(role), "input")
}
