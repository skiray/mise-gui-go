package store

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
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
	body := sectionBody(content, "tool_alias.java.versions")
	if body == "" {
		return false, nil
	}
	var out []JavaAlias
	for _, line := range strings.Split(body, "\n") {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		out = append(out, JavaAlias{Key: m[1], Value: unquote(strings.TrimSpace(m[2]))})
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

// ApplyStructuredConfig rewrites only the controlled sections, leaving every
// other key and section in the file untouched.
func ApplyStructuredConfig(content string, rt RuntimeSettings, px ProxySettings, javaEnabled bool, aliases []JavaAlias) (string, error) {
	updates := map[string]*string{
		"http_timeout":                  optional(quoteProxy(rt.HTTPTimeout)),
		"fetch_remote_versions_timeout": optional(quoteProxy(rt.FetchTimeout)),
		"http_retries":                  optional(rt.HTTPRetries),
		"offline":                       optional(rt.Offline),
		"terminal_progress":             optional(rt.TerminalProgress),
	}
	content = rewriteSection(content, "settings", updates, false)
	content = rewriteSection(content, "env", map[string]*string{
		"http_proxy":  optional(quoteProxy(px.HTTP)),
		"HTTP_PROXY":  optional(quoteProxy(px.HTTP)),
		"https_proxy": optional(quoteProxy(px.HTTPS)),
		"HTTPS_PROXY": optional(quoteProxy(px.HTTPS)),
		"all_proxy":   optional(quoteProxy(px.All)),
		"ALL_PROXY":   optional(quoteProxy(px.All)),
		"no_proxy":    optional(quoteProxy(px.No)),
		"NO_PROXY":    optional(quoteProxy(px.No)),
	}, false)
	if javaEnabled {
		body := ""
		for _, a := range aliases {
			body += a.Key + " = " + tomlQuote(a.Value) + "\n"
		}
		content = rewriteSection(content, "tool_alias.java.versions", nil, true)
		content = appendSection(content, "tool_alias.java.versions", body)
	} else {
		content = rewriteSection(content, "tool_alias.java.versions", nil, true)
	}
	return strings.TrimRight(content, "\n") + "\n", nil
}

// ValidateStructured checks the fields before anything reaches the editor.
func ValidateStructured(rt RuntimeSettings, px ProxySettings, javaEnabled bool, aliases []JavaAlias) error {
	for name, value := range map[string]string{
		"http_timeout":                  rt.HTTPTimeout,
		"fetch_remote_versions_timeout": rt.FetchTimeout,
	} {
		if value != "" && strings.ContainsAny(value, " \t\r\n") {
			return fmt.Errorf("%s 不能包含空白字符", name)
		}
	}
	if rt.HTTPRetries != "" {
		n, err := strconv.Atoi(rt.HTTPRetries)
		if err != nil || n < 0 {
			return errors.New("http_retries 必须是非负整数")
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
			return fmt.Errorf("%s 不能包含空白字符", name)
		}
		if name != "no_proxy" && !proxyURI.MatchString(value) {
			return fmt.Errorf("%s 需要 scheme://，例如 http://127.0.0.1:7890", name)
		}
	}
	if javaEnabled && len(aliases) == 0 {
		return errors.New("启用 Java 别名后至少要保留一条映射")
	}
	for _, a := range aliases {
		if a.Key == "" || a.Value == "" {
			return errors.New("Java 别名不能为空")
		}
		if strings.ContainsAny(a.Key+a.Value, " \t\r\n") {
			return errors.New("Java 别名不能包含空白字符")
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

func parseSectionValues(content, section string) map[string]string {
	out := map[string]string{}
	body := sectionBody(content, section)
	for _, line := range strings.Split(body, "\n") {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		out[m[1]] = unquote(strings.TrimSpace(m[2]))
	}
	return out
}

func sectionBody(content, section string) string {
	lines := strings.Split(content, "\n")
	start, end := sectionRange(lines, section)
	if start < 0 {
		return ""
	}
	return strings.Join(lines[start+1:end], "\n")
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

// rewriteSection replaces/removes the given keys. When remove is true, the
// whole section is deleted first (used by the Java alias block).
func rewriteSection(content, section string, updates map[string]*string, remove bool) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	start, end := sectionRange(lines, section)
	if start < 0 {
		if remove || !hasUpdate(updates) {
			return content
		}
		var b strings.Builder
		b.WriteString(content)
		if !strings.HasSuffix(b.String(), "\n") {
			b.WriteString("\n")
		}
		b.WriteString("[" + section + "]\n")
		for key, value := range updates {
			if value != nil {
				b.WriteString(key + " = " + *value + "\n")
			}
		}
		return b.String()
	}
	if remove {
		lines = append(lines[:start], lines[end:]...)
		return strings.Join(lines, "\n") + "\n"
	}
	body := lines[start+1 : end]
	kept := make([]string, 0, len(body))
	for _, line := range body {
		m := aliasLine.FindStringSubmatch(line)
		if len(m) == 3 {
			if _, ok := updates[m[1]]; ok {
				continue
			}
		}
		kept = append(kept, line)
	}
	for key, value := range updates {
		if value != nil {
			kept = append(kept, key+" = "+*value)
		}
	}
	out := append([]string{}, lines[:start+1]...)
	out = append(out, kept...)
	out = append(out, lines[end:]...)
	return strings.Join(out, "\n") + "\n"
}

func appendSection(content, section, body string) string {
	content = strings.TrimRight(content, "\n")
	if content != "" {
		content += "\n\n"
	}
	return content + "[" + section + "]\n" + body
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
