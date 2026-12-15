package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The skills in skills/ name tools, their arguments and the fields of
// their replies. These tests fail when a tool changes and a skill still
// names the old one, and when a new tool is missing from the tier
// table in velociraptor-basics.

// A name in backticks that looks like a tool, argument or field:
// lower case words joined by underscores.
var skillNameRegex = regexp.MustCompile("`([a-z]+(?:_[a-z]+)+)`")

func readSkills(t *testing.T) map[string]string {
	paths, err := filepath.Glob(filepath.Join("skills", "*", "SKILL.md"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	skills := make(map[string]string)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		skills[path] = string(data)
	}
	return skills
}

func allTools(t *testing.T) map[string]bool {
	session := connect(t, newFake(), Options{
		Tiers: map[string]bool{TierRead: true, TierCollect: true, TierHunt: true, TierQuery: true,
			TierServer: true}})
	res, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)

	tools := make(map[string]bool)
	for _, tool := range res.Tools {
		tools[tool.Name] = true
	}
	return tools
}

// Every name a skill puts in backticks is a tool, or appears in what
// the tools tell the model (argument names, values in descriptions),
// or is a JSON field of a tool's reply.
func TestSkillsNameRealTools(t *testing.T) {
	session := connect(t, newFake(), Options{
		Tiers: map[string]bool{TierRead: true, TierCollect: true, TierHunt: true, TierQuery: true,
			TierServer: true}})
	res, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	tool_list, err := json.Marshal(res.Tools)
	require.NoError(t, err)

	sources, err := filepath.Glob("*.go")
	require.NoError(t, err)
	go_source := ""
	for _, path := range sources {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		go_source += string(data)
	}

	for path, text := range readSkills(t) {
		for _, match := range skillNameRegex.FindAllStringSubmatch(text, -1) {
			name := match[1]
			known := regexp.MustCompile(`\b`+name+`\b`).MatchString(string(tool_list)) ||
				strings.Contains(go_source, `json:"`+name+`"`) ||
				strings.Contains(go_source, `json:"`+name+`,`)
			assert.True(t, known, "%s names `%s`, which no tool, argument or reply field has", path, name)
		}
	}
}

// The tier table in velociraptor-basics lists every tool, so a model
// that loads it knows what each tier offers.
func TestSkillsListEveryTool(t *testing.T) {
	basics := readSkills(t)[filepath.Join("skills", "velociraptor-basics", "SKILL.md")]
	require.NotEmpty(t, basics)

	for name := range allTools(t) {
		assert.True(t, strings.Contains(basics, "`"+name+"`"),
			"velociraptor-basics does not mention the %s tool", name)
	}
}
