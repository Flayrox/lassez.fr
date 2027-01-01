package api

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"io"
	"sort"
	"strings"
	"sync"
)

//go:embed data/postcodes.json.gz
var postcodesGZ []byte

var (
	postcodesOnce    sync.Once
	inseeToPostcodes map[string][]string
	postcodeToInsees map[string][]string
	sortedPostcodes  []string
)

func loadPostcodes() {
	postcodesOnce.Do(func() {
		inseeToPostcodes = map[string][]string{}
		postcodeToInsees = map[string][]string{}

		zr, err := gzip.NewReader(bytes.NewReader(postcodesGZ))
		if err != nil {
			return
		}
		defer zr.Close()

		raw, err := io.ReadAll(zr)
		if err != nil {
			return
		}
		var data map[string][]string
		if err := json.Unmarshal(raw, &data); err != nil {
			return
		}

		for code, cps := range data {
			insee := strings.ToUpper(strings.TrimSpace(code))
			if insee == "" || len(cps) == 0 {
				continue
			}
			clean := make([]string, 0, len(cps))
			for _, cp := range cps {
				c := strings.TrimSpace(cp)
				if c == "" {
					continue
				}
				clean = append(clean, c)
				postcodeToInsees[c] = append(postcodeToInsees[c], insee)
			}
			if len(clean) > 0 {
				inseeToPostcodes[insee] = clean
			}
		}

		sortedPostcodes = make([]string, 0, len(postcodeToInsees))
		for cp := range postcodeToInsees {
			sortedPostcodes = append(sortedPostcodes, cp)
		}
		sort.Strings(sortedPostcodes)
	})
}

func postcodesForInsee(insee5 string) []string {
	loadPostcodes()
	code := strings.ToUpper(strings.TrimSpace(insee5))
	if code == "" {
		return nil
	}
	cps := inseeToPostcodes[code]
	if len(cps) == 0 {
		return nil
	}
	out := make([]string, len(cps))
	copy(out, cps)
	return out
}

func isASCIIDigits3to5(s string) bool {
	if len(s) < 3 || len(s) > 5 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func inseesForPostcodePrefix(prefix string, max int) []string {
	loadPostcodes()
	p := strings.TrimSpace(prefix)
	if !isASCIIDigits3to5(p) || max <= 0 {
		return nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, max)
	add := func(insee string) {
		if len(out) >= max {
			return
		}
		if _, ok := seen[insee]; ok {
			return
		}
		seen[insee] = struct{}{}
		out = append(out, insee)
	}

	if exact := postcodeToInsees[p]; len(exact) > 0 {
		for _, insee := range exact {
			add(insee)
		}
	}
	if len(out) >= max {
		return out
	}

	idx := sort.SearchStrings(sortedPostcodes, p)
	for i := idx; i < len(sortedPostcodes) && len(out) < max; i++ {
		cp := sortedPostcodes[i]
		if !strings.HasPrefix(cp, p) {
			break
		}
		if cp == p {
			continue
		}
		for _, insee := range postcodeToInsees[cp] {
			add(insee)
			if len(out) >= max {
				break
			}
		}
	}
	return out
}
