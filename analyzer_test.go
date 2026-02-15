package main

import "testing"

func TestMG001_IndexWithoutConcurrently(t *testing.T) {
	findings := Analyze("test.sql", "CREATE INDEX idx_email ON users (email);")
	if len(findings) != 1 || findings[0].RuleID != "MG001" {
		t.Fatalf("expected 1 MG001 finding, got %v", findings)
	}
	if findings[0].Severity != "high" || findings[0].LockLevel != "ACCESS EXCLUSIVE" {
		t.Errorf("wrong severity/lock: %s/%s", findings[0].Severity, findings[0].LockLevel)
	}
}

func TestMG001_ConcurrentlyPasses(t *testing.T) {
	if len(Analyze("t.sql", "CREATE INDEX CONCURRENTLY idx ON users (email);")) != 0 {
		t.Fatal("CONCURRENTLY index should pass")
	}
}

func TestMG001_UniqueIndexWithoutConcurrently(t *testing.T) {
	findings := Analyze("t.sql", "CREATE UNIQUE INDEX idx ON users (email);")
	if len(findings) != 1 || findings[0].RuleID != "MG001" {
		t.Fatalf("expected MG001 for UNIQUE INDEX, got %v", findings)
	}
}

func TestMG002_NotNullWithoutDefault(t *testing.T) {
	findings := Analyze("t.sql", "ALTER TABLE users ADD COLUMN status varchar(20) NOT NULL;")
	if len(findings) != 1 || findings[0].RuleID != "MG002" {
		t.Fatalf("expected 1 MG002, got %v", findings)
	}
}

func TestMG002_NotNullWithDefaultPasses(t *testing.T) {
	if len(Analyze("t.sql", "ALTER TABLE users ADD COLUMN status varchar(20) NOT NULL DEFAULT 'active';")) != 0 {
		t.Fatal("NOT NULL with DEFAULT should pass")
	}
}

func TestMG003_AlterColumnType(t *testing.T) {
	findings := Analyze("t.sql", "ALTER TABLE orders ALTER COLUMN amount TYPE numeric(12,2);")
	if len(findings) != 1 || findings[0].RuleID != "MG003" {
		t.Fatalf("expected MG003, got %v", findings)
	}
}

func TestMG004_ForeignKeyWithoutNotValid(t *testing.T) {
	sql := "ALTER TABLE orders ADD CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id);"
	findings := Analyze("t.sql", sql)
	if len(findings) != 1 || findings[0].RuleID != "MG004" {
		t.Fatalf("expected MG004, got %v", findings)
	}
}

func TestMG004_NotValidPasses(t *testing.T) {
	sql := "ALTER TABLE orders ADD CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) NOT VALID;"
	if len(Analyze("t.sql", sql)) != 0 {
		t.Fatal("NOT VALID FK should pass")
	}
}

func TestMG005_SetNotNull(t *testing.T) {
	findings := Analyze("t.sql", "ALTER TABLE users ALTER COLUMN name SET NOT NULL;")
	if len(findings) != 1 || findings[0].RuleID != "MG005" {
		t.Fatalf("expected MG005, got %v", findings)
	}
}

func TestMultipleFindings(t *testing.T) {
	sql := "CREATE INDEX idx ON users (email);\nALTER TABLE users ADD COLUMN age int NOT NULL;\nALTER TABLE orders ALTER COLUMN total TYPE bigint;"
	findings := Analyze("t.sql", sql)
	if len(findings) != 3 {
		t.Fatalf("expected 3 findings, got %d: %v", len(findings), findings)
	}
}

func TestSafeMigration(t *testing.T) {
	sql := "CREATE INDEX CONCURRENTLY idx ON users (email);\nALTER TABLE users ADD COLUMN bio text;\nSELECT 1;"
	if len(Analyze("t.sql", sql)) != 0 {
		t.Fatal("safe migration should have 0 findings")
	}
}

func TestMultiLineStatement(t *testing.T) {
	sql := "CREATE INDEX\n  idx_email\n  ON users (email);"
	findings := Analyze("t.sql", sql)
	if len(findings) != 1 || findings[0].RuleID != "MG001" {
		t.Fatalf("multi-line CREATE INDEX should trigger MG001, got %v", findings)
	}
}

func TestSARIFOutput(t *testing.T) {
	findings := Analyze("t.sql", "CREATE INDEX idx ON users (email);")
	sarif := ToSARIF(findings)
	runs := sarif["runs"].([]map[string]interface{})
	results := runs[0]["results"].([]map[string]interface{})
	if len(results) != 1 {
		t.Fatalf("expected 1 SARIF result, got %d", len(results))
	}
	if results[0]["level"] != "error" {
		t.Errorf("expected error level, got %v", results[0]["level"])
	}
}
