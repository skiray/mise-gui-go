package store

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mise-gui-go/internal/i18n"
)

// RuntimeSettings is the subset of [settings] the structured form edits.
type RuntimeSettings struct {
	HTTPTimeout      string
	FetchTimeout     string
	HTTPRetries      string
	Offline          string // "", "true" or "false"
	TerminalProgress string // "", "true" or "false"
}

// ProxySettings is the subset of [env] the structured form edits. Every value
// is written as both the lower-case and upper-case key.
type ProxySettings struct {
	HTTP  string
	HTTPS string
	All   string
	No    string
}

// JavaAlias is one line of [tool_alias.java.versions].
type JavaAlias struct {
	Key   string
	Value string
}

var aliasLine = regexp.MustCompile(`^\s*([A-Za-z0-9._-]+)\s*=\s*(.*)$`)

// durationValue matches what mise accepts for its timeout settings: a number,
// optionally with a unit. Anything else would reach the config file and make
// mise fail to parse it.
var durationValue = regexp.MustCompile(`^[0-9]+(?:us|ms|s|m|h)?$`)

// ParseRuntimeSettings reads the five controlled keys from [settings].
func ParseRuntimeSettings(content string) RuntimeSettings {
	v := parseSectionValues(content, "settings")
	return RuntimeSettings{
		HTTPTimeout:      v["http_timeout"],
		FetchTimeout:     v["fetch_remote_versions_timeout"],
		HTTPRetries:      v["http_retries"],
		Offline:          v["offline"],
		TerminalProgress: v["terminal_progress"],
	}
}

// ParseProxySettings reads the four proxy keys from [env].
func ParseProxySettings(content string) ProxySettings {
	v := parseSectionValues(content, "env")
	return ProxySettings{
		HTTP:  v["http_proxy"],
		HTTPS: v["https_proxy"],
		All:   v["all_proxy"],
		No:    v["no_proxy"],
	}
}

// ParseJavaAliases reports whether the section exists and returns its lines.
func ParseJavaAliases(content string) (bool, []JavaAlias) {
	lines, _, _ := splitConfigLines(content)
	start, end := sectionRange(lines, "tool_alias.java.versions")
	if start < 0 {
		return false, nil
	}
	var out []JavaAlias
	for _, line := range lines[start+1 : end] {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		out = append(out, JavaAlias{Key: m[1], Value: tomlScalar(m[2])})
	}
	return true, out
}

// FormatJavaAliases renders the aliases as one key=value per line for the
// text area, sorted for stable output.
func FormatJavaAliases(aliases []JavaAlias) string {
	sorted := append([]JavaAlias(nil), aliases...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
	var lines []string
	for _, a := range sorted {
		lines = append(lines, a.Key+"="+a.Value)
	}
	return strings.Join(lines, "\n")
}

// DefaultJavaAliases is the set the reference app offers as "reset".
func DefaultJavaAliases() []JavaAlias {
	return []JavaAlias{
		{Key: "8", Value: "corretto-8"},
		{Key: "11", Value: "corretto-11"},
		{Key: "17", Value: "corretto-17"},
		{Key: "18", Value: "corretto-18"},
		{Key: "19", Value: "corretto-19"},
		{Key: "20", Value: "corretto-20"},
		{Key: "21", Value: "corretto-21"},
		{Key: "22", Value: "corretto-22"},
		{Key: "23", Value: "corretto-23"},
		{Key: "24", Value: "corretto-24"},
		{Key: "25", Value: "corretto-25"},
	}
}

// ApplyStructuredConfig rewrites only the controlled keys, leaving every other
// key, comment and line ending in the file untouched. Applying values that
// already match the file returns it byte for byte.
func ApplyStructuredConfig(content string, rt RuntimeSettings, px ProxySettings, javaEnabled bool, aliases []JavaAlias) (string, error) {
	lines, crlf, finalNewline := splitConfigLines(content)
	lines = updateSectionLines(lines, "settings", map[string]*string{
		"http_timeout":                  optional(quoteProxy(rt.HTTPTimeout)),
		"fetch_remote_versions_timeout": optional(quoteProxy(rt.FetchTimeout)),
		"http_retries":                  optional(rt.HTTPRetries),
		"offline":                       optional(rt.Offline),
		"terminal_progress":             optional(rt.TerminalProgress),
	})
	lines = updateSectionLines(lines, "env", map[string]*string{
		"http_proxy":  optional(quoteProxy(px.HTTP)),
		"HTTP_PROXY":  optional(quoteProxy(px.HTTP)),
		"https_proxy": optional(quoteProxy(px.HTTPS)),
		"HTTPS_PROXY": optional(quoteProxy(px.HTTPS)),
		"all_proxy":   optional(quoteProxy(px.All)),
		"ALL_PROXY":   optional(quoteProxy(px.All)),
		"no_proxy":    optional(quoteProxy(px.No)),
		"NO_PROXY":    optional(quoteProxy(px.No)),
	})
	if javaEnabled && !aliasesMatch(lines, aliases) {
		lines = removeSectionLines(lines, "tool_alias.java.versions")
		if len(lines) > 0 && lines[len(lines)-1] != "" {
			lines = append(lines, "")
		}
		lines = append(lines, "[tool_alias.java.versions]")
		for _, a := range aliases {
			lines = append(lines, a.Key+" = "+tomlQuote(a.Value))
		}
	} else if !javaEnabled {
		lines = removeSectionLines(lines, "tool_alias.java.versions")
	}
	return joinConfigLines(lines, crlf, finalNewline), nil
}

// ValidateStructured checks the fields before anything reaches the editor.
// lang picks the dictionary the error is written in.
func ValidateStructured(rt RuntimeSettings, px ProxySettings, javaEnabled bool, aliases []JavaAlias, lang string) error {
	l := i18n.Lang(lang)
	for name, value := range map[string]string{
		"http_timeout":                  rt.HTTPTimeout,
		"fetch_remote_versions_timeout": rt.FetchTimeout,
	} {
		if value != "" && !durationValue.MatchString(value) {
			return fmt.Errorf(i18n.T(l, "config.errDuration"), name)
		}
	}
	if rt.HTTPRetries != "" {
		n, err := strconv.Atoi(rt.HTTPRetries)
		if err != nil || n < 0 {
			return errors.New(i18n.T(l, "config.errRetries"))
		}
	}
	for name, value := range map[string]string{
		"http_proxy":  px.HTTP,
		"https_proxy": px.HTTPS,
		"all_proxy":   px.All,
		"no_proxy":    px.No,
	} {
		if value == "" {
			continue
		}
		if strings.ContainsAny(value, " \t\r\n") {
			return fmt.Errorf(i18n.T(l, "config.errWhitespace"), name)
		}
		if name != "no_proxy" && !proxyURI.MatchString(value) {
			return fmt.Errorf(i18n.T(l, "config.errProxyScheme"), name)
		}
	}
	if javaEnabled && len(aliases) == 0 {
		return errors.New(i18n.T(l, "config.errAliasesRequired"))
	}
	for _, a := range aliases {
		if a.Key == "" || a.Value == "" {
			return errors.New(i18n.T(l, "config.errAliasEmpty"))
		}
		if strings.ContainsAny(a.Key+a.Value, " \t\r\n") {
			return errors.New(i18n.T(l, "config.errAliasWhitespace"))
		}
	}
	return nil
}

// ParseAliasText reads the text area, one key=value per line.
func ParseAliasText(text string) []JavaAlias {
	var out []JavaAlias
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		out = append(out, JavaAlias{Key: m[1], Value: strings.Trim(m[2], `"' `)})
	}
	return out
}

var (
	proxyURI      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://\S+$`)
	sectionHeader = regexp.MustCompile(`^\s*\[([^\]]+)\]\s*$`)
)

func hasUpdate(updates map[string]*string) bool {
	for _, value := range updates {
		if value != nil {
			return true
		}
	}
	return false
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func quoteProxy(value string) string {
	if value == "" {
		return ""
	}
	return tomlQuote(value)
}

// splitConfigLines splits content into lines without their endings, and
// reports the ending style so a join can put it back: a CRLF file must stay
// CRLF, even when only one key changes.
func splitConfigLines(content string) (lines []string, crlf bool, finalNewline bool) {
	crlf = strings.Contains(content, "\r\n")
	finalNewline = strings.HasSuffix(content, "\n")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	if content == "" {
		return nil, crlf, finalNewline
	}
	return strings.Split(content, "\n"), crlf, finalNewline
}

func joinConfigLines(lines []string, crlf, finalNewline bool) string {
	eol := "\n"
	if crlf {
		eol = "\r\n"
	}
	body := strings.Join(lines, eol)
	if finalNewline && body != "" {
		body += eol
	}
	return body
}

// tomlScalar reads the value half of one key = value line: it strips a
// trailing comment (a # outside quotes) and unquotes what remains, so
// `http_timeout = "30s" # half a minute` reads as 30s rather than a string
// with a comment mark in it.
func tomlScalar(raw string) string {
	raw = strings.TrimSpace(raw)
	inQuote, escape := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if escape {
			escape = false
			continue
		}
		switch c {
		case '\\':
			if inQuote {
				escape = true
			}
		case '"':
			inQuote = !inQuote
		case '#':
			if !inQuote {
				return unquote(strings.TrimSpace(raw[:i]))
			}
		}
	}
	return unquote(raw)
}

func parseSectionValues(content, section string) map[string]string {
	out := map[string]string{}
	lines, _, _ := splitConfigLines(content)
	start, end := sectionRange(lines, section)
	if start < 0 {
		return out
	}
	for _, line := range lines[start+1 : end] {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		out[m[1]] = tomlScalar(m[2])
	}
	return out
}

func sectionRange(lines []string, section string) (int, int) {
	start := -1
	for i, line := range lines {
		m := sectionHeader.FindStringSubmatch(line)
		if len(m) != 2 {
			continue
		}
		if start >= 0 {
			return start, i
		}
		if strings.TrimSpace(m[1]) == section {
			start = i
		}
	}
	if start >= 0 {
		return start, len(lines)
	}
	return -1, -1
}

// updateSectionLines rewrites the managed keys of one section in place. A
// line the dialog manages is replaced only when its value really changes, so
// comments, ordering and untouched keys keep their place; a managed key the
// section lacks is appended at the section's end, and a nil value removes the
// line.
func updateSectionLines(lines []string, section string, updates map[string]*string) []string {
	start, end := sectionRange(lines, section)
	if start < 0 {
		if !hasUpdate(updates) {
			return lines
		}
		out := append([]string{}, lines...)
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, "["+section+"]")
		for key, value := range updates {
			if value != nil {
				out = append(out, key+" = "+*value)
			}
		}
		return out
	}
	body := lines[start+1 : end]
	managed := map[string]bool{}
	for key := range updates {
		managed[key] = true
	}
	kept := make([]string, 0, len(body)+len(updates))
	written := map[string]bool{}
	for _, line := range body {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 || !managed[m[1]] {
			kept = append(kept, line) // comments and unmanaged keys stay put
			continue
		}
		if written[m[1]] {
			continue // a repeated key: the appended write below is the last word
		}
		written[m[1]] = true
		value := updates[m[1]]
		if value == nil {
			continue // the dialog cleared this key
		}
		if tomlScalar(m[2]) == unquote(*value) {
			kept = append(kept, line) // unchanged: keep the line, comment and all
			continue
		}
		kept = append(kept, m[1]+" = "+*value)
	}
	for key, value := range updates {
		if value != nil && !written[key] {
			kept = append(kept, key+" = "+*value)
		}
	}
	out := append([]string{}, lines[:start+1]...)
	out = append(out, kept...)
	out = append(out, lines[end:]...)
	return out
}

// removeSectionLines deletes the whole section, with the blank line above it
// when the section runs to the end of the file.
func removeSectionLines(lines []string, section string) []string {
	start, end := sectionRange(lines, section)
	if start < 0 {
		return lines
	}
	if start > 0 && lines[start-1] == "" && end >= len(lines) {
		start--
	}
	return append(lines[:start:start], lines[end:]...)
}

// aliasesMatch reports whether the section already holds exactly these
// aliases, so enabling the dialog's Java block without editing it does not
// rewrite the file.
func aliasesMatch(lines []string, aliases []JavaAlias) bool {
	start, end := sectionRange(lines, "tool_alias.java.versions")
	if start < 0 {
		return false
	}
	current := map[string]string{}
	for _, line := range lines[start+1 : end] {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 {
			return false // a line we cannot read: regenerate to be safe
		}
		current[m[1]] = tomlScalar(m[2])
	}
	if len(current) != len(aliases) {
		return false
	}
	for _, a := range aliases {
		if current[a.Key] != a.Value {
			return false
		}
	}
	return true
}

func tomlQuote(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func unquote(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
		value = strings.ReplaceAll(value, `\"`, `"`)
		value = strings.ReplaceAll(value, `\\`, `\`)
	}
	return value
}
