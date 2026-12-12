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
// limit. Rolling versions are skipped unless there is no other version.
func SuggestedVersions(all []RemoteVersion, limit int) []RemoteVersion {
	if limit <= 0 {
		return nil
	}
	stable := make([]RemoteVersion, 0, len(all))
	for _, v := range all {
		if !v.Rolling {
			stable = append(stable, v)
		}
	}
	if len(stable) == 0 {
		stable = append(stable, all...)
	}

	byMajor := map[string]RemoteVersion{}
	for _, v := range stable {
		key := majorKey(v.Version)
		cur, ok := byMajor[key]
		if !ok || CompareVersions(v.Version, cur.Version) > 0 {
			byMajor[key] = v
		}
	}
	out := make([]RemoteVersion, 0, len(byMajor))
	for _, v := range byMajor {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return CompareVersions(out[i].Version, out[j].Version) > 0 })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func majorKey(v string) string {
	for i, r := range v {
		if r < '0' || r > '9' {
			if i == 0 {
				return v
			}
			return v[:i]
		}
	}
	return v
}
