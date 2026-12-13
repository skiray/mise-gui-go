package mise

import (
	"sort"
	"strconv"
	"strings"
)

// CompareVersions orders version strings the way the tools page needs:
// numeric components compare numerically, so 22.10.0 is newer than 22.9.0,
// while non-numeric suffixes fall back to a stable string comparison.
func CompareVersions(a, b string) int {
	ta := versionTokens(a)
	tb := versionTokens(b)
	for i := 0; i < len(ta) && i < len(tb); i++ {
		na, ea := strconv.Atoi(ta[i])
		nb, eb := strconv.Atoi(tb[i])
		if ea == nil && eb == nil {
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
			continue
		}
		if cmp := strings.Compare(ta[i], tb[i]); cmp != 0 {
			return cmp
		}
	}
	switch {
	case len(ta) < len(tb):
		return -1
	case len(ta) > len(tb):
		return 1
	default:
		return 0
	}
}

func versionTokens(v string) []string {
	return strings.FieldsFunc(strings.ToLower(v), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	})
}

// SuggestedVersions picks the newest stable version of each major line, up to
// limit. Rolling versions and prereleases are skipped unless there is no
// other version at all.
func SuggestedVersions(all []RemoteVersion, limit int) []RemoteVersion {
	if limit <= 0 {
		return nil
	}
	plain := make([]RemoteVersion, 0, len(all))
	for _, v := range all {
		if !v.Rolling && !v.IsPrerelease() {
			plain = append(plain, v)
		}
	}
	if len(plain) == 0 {
		plain = append(plain, all...)
	}

	byMajor := map[string]RemoteVersion{}
	for _, v := range plain {
		key := majorKey(v.Version)
		cur, ok := byMajor[key]
		if !ok || CompareVersions(coreVersion(v.Version), coreVersion(cur.Version)) > 0 {
			byMajor[key] = v
		}
	}
	out := make([]RemoteVersion, 0, len(byMajor))
	for _, v := range byMajor {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		return CompareVersions(coreVersion(out[i].Version), coreVersion(out[j].Version)) > 0
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// majorKey is the major line a version belongs to: the first run of digits,
// wherever it starts. "21.0.5", "temurin-21.0.5" and "8u442" are majors 21,
// 21 and 8; a version without digits groups under itself.
func majorKey(v string) string {
	core := coreVersion(v)
	for i := 0; i < len(core); i++ {
		if core[i] < '0' || core[i] > '9' {
			if i == 0 {
				return core
			}
			return core[:i]
		}
	}
	return core
}

// coreVersion strips a distribution prefix ("temurin-", "zulu-jre-javafx-")
// from a version, so versions of one major line compare by their numbers
// rather than by whose distribution name sorts last.
func coreVersion(v string) string {
	if i := strings.IndexFunc(v, func(r rune) bool { return r >= '0' && r <= '9' }); i > 0 {
		return v[i:]
	}
	return v
}
