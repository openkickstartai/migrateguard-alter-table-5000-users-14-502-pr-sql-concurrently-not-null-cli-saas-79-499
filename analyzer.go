package main

import (
	"regexp"
	"strings"
)

type Finding struct {
	File       string `json:"file"`
	Line       int    `json:"line"`
	RuleID     string `json:"rule_id"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
	LockLevel  string `json:"lock_level"`
}

type rule struct {
	id, sev, lock, msg, fix string
	re, excl                *regexp.Regexp
}

var rules = []rule{
	{"MG001", "high", "ACCESS EXCLUSIVE",
		"CREATE INDEX without CONCURRENTLY blocks all writes during build",
		"Use: CREATE INDEX CONCURRENTLY ...",
		regexp.MustCompile(`(?i)CREATE\s+(UNIQUE\s+)?INDEX\s+(?!CONCURRENTLY)`), nil},
	{"MG002", "high", "ACCESS EXCLUSIVE",
		"Adding NOT NULL column without DEFAULT causes full table rewrite",
		"Add column as nullable first, backfill, then ALTER COLUMN SET NOT NULL",
		regexp.MustCompile(`(?i)ADD\s+COLUMN\s+\w+\s+\w+[^;]*NOT\s+NULL`),
		regexp.MustCompile(`(?i)DEFAULT`)},
	{"MG003", "high", "ACCESS EXCLUSIVE",
		"Changing column type causes full table rewrite",
		"Add new column with desired type, backfill in batches, then swap",
		regexp.MustCompile(`(?i)ALTER\s+COLUMN\s+\w+\s+(SET\s+DATA\s+)?TYPE`), nil},
	{"MG004", "medium", "ROW SHARE",
		"FOREIGN KEY constraint validates all existing rows under lock",
		"Add with NOT VALID, then VALIDATE CONSTRAINT in separate transaction",
		regexp.MustCompile(`(?i)ADD\s+CONSTRAINT\s+\w+\s+FOREIGN\s+KEY`),
		regexp.MustCompile(`(?i)NOT\s+VALID`)},
	{"MG005", "high", "ACCESS EXCLUSIVE",
		"SET NOT NULL scans entire table to validate all rows",
		"Add CHECK (col IS NOT NULL) NOT VALID, validate, then SET NOT NULL (PG12+)",
		regexp.MustCompile(`(?i)ALTER\s+COLUMN\s+\w+\s+SET\s+NOT\s+NULL`), nil},
	{"MG006", "medium", "ACCESS EXCLUSIVE",
		"DROP COLUMN acquires ACCESS EXCLUSIVE lock briefly",
		"Rename column first, deploy, drop in a later migration",
		regexp.MustCompile(`(?i)DROP\s+COLUMN`), nil},
}

type stmt struct {
	text string
	line int
}

func splitStatements(sql string) []stmt {
	var res []stmt
	lines := strings.Split(sql, "\n")
	var buf strings.Builder
	start := 1
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "--") {
			continue
		}
		if buf.Len() == 0 {
			start = i + 1
		}
		buf.WriteString(ln + " ")
		if strings.Contains(ln, ";") {
			res = append(res, stmt{buf.String(), start})
			buf.Reset()
		}
	}
	if buf.Len() > 0 {
		res = append(res, stmt{buf.String(), start})
	}
	return res
}

func Analyze(file, sql string) []Finding {
	var out []Finding
	for _, s := range splitStatements(sql) {
		for _, r := range rules {
			if r.re.MatchString(s.text) && (r.excl == nil || !r.excl.MatchString(s.text)) {
				out = append(out, Finding{file, s.line, r.id, r.sev, r.msg, r.fix, r.lock})
			}
		}
	}
	return out
}

func ToSARIF(fs []Finding) map[string]interface{} {
	rs := make([]map[string]interface{}, len(fs))
	for i, f := range fs {
		lvl := "note"
		if f.Severity == "high" {
			lvl = "error"
		} else if f.Severity == "medium" {
			lvl = "warning"
		}
		rs[i] = map[string]interface{}{
			"ruleId": f.RuleID, "level": lvl,
			"message": map[string]string{"text": f.Message + " | Fix: " + f.Suggestion},
			"locations": []map[string]interface{}{{
				"physicalLocation": map[string]interface{}{
					"artifactLocation": map[string]string{"uri": f.File},
					"region":           map[string]int{"startLine": f.Line},
				},
			}},
		}
	}
	return map[string]interface{}{
		"version": "2.1.0",
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"runs": []map[string]interface{}{{
			"tool":    map[string]interface{}{"driver": map[string]string{"name": "MigrateGuard", "version": "1.0.0"}},
			"results": rs,
		}},
	}
}
