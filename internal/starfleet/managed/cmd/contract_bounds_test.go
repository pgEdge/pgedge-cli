package cmd

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/testsupport"
)

// TestRAGProvidersMatchTheSpecEnum pins each side's provider list to
// its own schema; the two differ, so neither is derived from the other.
func TestRAGProvidersMatchTheSpecEnum(t *testing.T) {
	for schema, got := range map[string][]string{
		"RAGEmbeddingLLMConfig":  ragEmbeddingProviders,
		"RAGCompletionLLMConfig": ragCompletionProviders,
	} {
		spec := schemaPropertyEnum(t, schema, "provider")
		sort.Strings(spec)
		sorted := append([]string(nil), got...)
		sort.Strings(sorted)
		if !slices.Equal(spec, sorted) {
			t.Errorf("%s providers: CLI %v, spec %v", schema, sorted, spec)
		}
	}
}

// TestSizeColumnsMatchRow pins header and cell order together; they
// are two lists and have drifted before.
func TestSizeColumnsMatchRow(t *testing.T) {
	row := sizeRow{name: "N", display: "D", rank: 7, cpu: "C",
		memory: "M", storage: "S", connections: 42, status: "active",
		price: "P", withPrice: true}
	cols := row.Columns()
	if len(cols) != len(sizePriceColumns) {
		t.Fatalf("row has %d cells, header %d", len(cols),
			len(sizePriceColumns))
	}
	want := map[string]string{"NAME": "N", "DISPLAY": "D", "RANK": "7",
		"CPU": "C", "MEMORY": "M", "STORAGE": "S", "CONNECTIONS": "42",
		"STATUS": "active", "PRICE": "P"}
	for i, h := range sizePriceColumns {
		if !strings.Contains(cols[i], want[h]) {
			t.Errorf("column %d %q holds %q", i, h, cols[i])
		}
	}
}

func TestSizeListShowsRankAndConnections(t *testing.T) {
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	url := jsonServer(t, sizesJSON)
	if err := runAuthed(t, rt, out, url, "size", "list"); err != nil {
		t.Fatalf("size list: %v", err)
	}
	for _, want := range []string{"RANK", "CONNECTIONS", "45"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q:\n%s", want, out.String())
		}
	}
}

func TestDatabaseGetShowsReplicas(t *testing.T) {
	body := strings.Replace(databaseJSON(testDatabaseID, ""),
		`"size":"small"`,
		`"size":"small","replicas":2,"synchronous_replication":true`, 1)
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	url := jsonServer(t, body)
	if err := runAuthed(t, rt, out, url, "database", "get",
		testDatabaseID); err != nil {
		t.Fatalf("database get: %v", err)
	}
	for _, want := range []string{
		"\nReplicas: 2\n", "Synchronous replication: true\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q:\n%s", want, out.String())
		}
	}
}
