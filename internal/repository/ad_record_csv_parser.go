package repository

import (
	"bytes"
	"fmt"
	"strings"

	"flinter-test/internal/domain"
)

const (
	colCampaignID  = "campaign_id"
	colDate        = "date"
	colImpressions = "impressions"
	colClicks      = "clicks"
	colSpend       = "spend"
	colConversions = "conversions"

	// maxIntDigits keeps parsed integers far below int64 overflow.
	maxIntDigits = 18
	// moneyDecimals is the precision of domain.Money (micro-units).
	moneyDecimals = 6
)

// columnLayout maps each required column to its index in a row.
type columnLayout struct {
	campaignID, date, impressions, clicks, spend, conversions int
	fieldCount                                                int
}

// parseHeader resolves the column positions from the header line, so the
// file may list its columns in any order.
func parseHeader(header []byte) (columnLayout, error) {
	header = bytes.TrimPrefix(header, []byte("\xef\xbb\xbf"))
	names := strings.Split(string(header), ",")

	index := make(map[string]int, len(names))
	for i, name := range names {
		index[strings.ToLower(strings.TrimSpace(unquote(name)))] = i
	}

	lookup := func(name string) (int, error) {
		i, ok := index[name]
		if !ok {
			return 0, fmt.Errorf("missing required column %q in header", name)
		}
		return i, nil
	}

	var layout columnLayout
	targets := []struct {
		name string
		dst  *int
	}{
		{colCampaignID, &layout.campaignID},
		{colDate, &layout.date},
		{colImpressions, &layout.impressions},
		{colClicks, &layout.clicks},
		{colSpend, &layout.spend},
		{colConversions, &layout.conversions},
	}
	for _, t := range targets {
		i, err := lookup(t.name)
		if err != nil {
			return columnLayout{}, err
		}
		*t.dst = i
	}
	layout.fieldCount = len(names)
	return layout, nil
}

// lineParser converts raw CSV lines into records without per-row heap
// allocations. Campaign IDs are interned because their cardinality is low.
// Quoted fields containing commas are not supported; such rows are rejected.
type lineParser struct {
	layout columnLayout
	fields [][]byte
	ids    map[string]string
}

func newLineParser(layout columnLayout) *lineParser {
	return &lineParser{
		layout: layout,
		fields: make([][]byte, 0, layout.fieldCount),
		ids:    make(map[string]string),
	}
}

// parse returns the record encoded in line, or false if the line is malformed.
func (p *lineParser) parse(line []byte) (domain.AdRecord, bool) {
	if !p.split(line) {
		return domain.AdRecord{}, false
	}
	l := p.layout

	id := field(p.fields[l.campaignID])
	if len(id) == 0 || !isValidDate(field(p.fields[l.date])) {
		return domain.AdRecord{}, false
	}
	impressions, ok1 := parseCount(field(p.fields[l.impressions]))
	clicks, ok2 := parseCount(field(p.fields[l.clicks]))
	conversions, ok3 := parseCount(field(p.fields[l.conversions]))
	spend, ok4 := parseMoney(field(p.fields[l.spend]))
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return domain.AdRecord{}, false
	}

	return domain.AdRecord{
		CampaignID:  p.intern(id),
		Impressions: impressions,
		Clicks:      clicks,
		Spend:       spend,
		Conversions: conversions,
	}, true
}

// split fills p.fields and reports whether the field count matches the header.
func (p *lineParser) split(line []byte) bool {
	p.fields = p.fields[:0]
	for {
		i := bytes.IndexByte(line, ',')
		if i < 0 {
			p.fields = append(p.fields, line)
			return len(p.fields) == p.layout.fieldCount
		}
		if len(p.fields)+1 >= p.layout.fieldCount {
			return false
		}
		p.fields = append(p.fields, line[:i])
		line = line[i+1:]
	}
}

func (p *lineParser) intern(b []byte) string {
	if s, ok := p.ids[string(b)]; ok {
		return s
	}
	s := string(b)
	p.ids[s] = s
	return s
}

// field trims surrounding whitespace and optional double quotes.
func field(b []byte) []byte {
	b = bytes.TrimSpace(b)
	if len(b) >= 2 && b[0] == '"' && b[len(b)-1] == '"' {
		b = bytes.TrimSpace(b[1 : len(b)-1])
	}
	return b
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

// parseCount parses a non-negative base-10 integer.
func parseCount(b []byte) (int64, bool) {
	if len(b) == 0 || len(b) > maxIntDigits {
		return 0, false
	}
	var n int64
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}

// parseMoney parses a non-negative decimal such as "45.5" into exact
// micro-units. Digits beyond micro precision are rounded half up.
func parseMoney(b []byte) (domain.Money, bool) {
	whole, frac, _ := bytes.Cut(b, []byte("."))
	if len(whole) == 0 && len(frac) == 0 {
		return 0, false
	}
	if len(whole) > maxIntDigits-moneyDecimals {
		return 0, false
	}

	var units int64
	for _, c := range whole {
		if c < '0' || c > '9' {
			return 0, false
		}
		units = units*10 + int64(c-'0')
	}

	var micros int64
	roundUp := false
	for i, c := range frac {
		if c < '0' || c > '9' {
			return 0, false
		}
		switch {
		case i < moneyDecimals:
			micros = micros*10 + int64(c-'0')
		case i == moneyDecimals:
			roundUp = c >= '5'
		}
	}
	for i := len(frac); i < moneyDecimals; i++ {
		micros *= 10
	}
	if roundUp {
		micros++
	}
	return domain.Money(units*domain.MicrosPerUnit + micros), true
}

// isValidDate checks the YYYY-MM-DD shape and plausible month/day ranges.
func isValidDate(b []byte) bool {
	if len(b) != 10 || b[4] != '-' || b[7] != '-' {
		return false
	}
	for i, c := range b {
		if i != 4 && i != 7 && (c < '0' || c > '9') {
			return false
		}
	}
	month := int(b[5]-'0')*10 + int(b[6]-'0')
	day := int(b[8]-'0')*10 + int(b[9]-'0')
	return month >= 1 && month <= 12 && day >= 1 && day <= 31
}
