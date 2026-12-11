package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/testsupport"
	"gopkg.in/yaml.v3"
)

// specProperty is the slice of a schema property the bound checks
// below read.
type specProperty struct {
	Minimum  *int `yaml:"minimum"`
	Maximum  *int `yaml:"maximum"`
	MinItems *int `yaml:"minItems"`
	MaxItems *int `yaml:"maxItems"`
	Items    struct {
		Pattern   string `yaml:"pattern"`
		MaxLength *int   `yaml:"maxLength"`
	} `yaml:"items"`
}

// managedSpecProperty reads one property of one component schema out
// of the vendored managed spec, failing hard when it is missing.
func managedSpecProperty(t *testing.T, schema, prop string) specProperty {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "openapi", "managed.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]specProperty `yaml:"properties"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	p, ok := doc.Components.Schemas[schema].Properties[prop]
	if !ok {
		t.Fatalf("no %s.%s in %s; this test has lost its truth source",
			schema, prop, path)
	}
	return p
}

func intOrFail(t *testing.T, name string, v *int) int {
	t.Helper()
	if v == nil {
		t.Fatalf("%s is not declared in the spec", name)
	}
	return *v
}

// TestLocalBoundsMatchTheSpec pins the CLI's copies of the managed
// contract's bounds to the vendored spec, so a re-vendor that moves
// one fails here instead of the CLI refusing a value the API takes.
func TestLocalBoundsMatchTheSpec(t *testing.T) {
	schemas := managedSpecProperty(t,
		"PostgRESTServiceConfig", "served_schemas")
	origins := managedSpecProperty(t,
		"PostgRESTCorsConfig", "allowed_origins")

	checks := []struct {
		name      string
		spec, cli int
	}{
		{"served_schemas minItems",
			intOrFail(t, "minItems", schemas.MinItems), postgrestMinSchemas},
		{"served_schemas maxItems",
			intOrFail(t, "maxItems", schemas.MaxItems), postgrestMaxSchemas},
		{"allowed_origins maxItems",
			intOrFail(t, "maxItems", origins.MaxItems), postgrestMaxOrigins},
		{"allowed_origins item maxLength",
			intOrFail(t, "maxLength", origins.Items.MaxLength),
			postgrestMaxOriginLen},
	}
	for _, schema := range []string{
		"CreateManagedDatabaseInput", "UpdateManagedDatabaseInput",
	} {
		r := managedSpecProperty(t, schema, "replicas")
		checks = append(checks,
			struct {
				name      string
				spec, cli int
			}{schema + ".replicas minimum",
				intOrFail(t, "minimum", r.Minimum), minReplicas},
			struct {
				name      string
				spec, cli int
			}{schema + ".replicas maximum",
				intOrFail(t, "maximum", r.Maximum), maxReplicas})
	}
	for _, c := range checks {
		if c.spec != c.cli {
			t.Errorf("%s: spec %d, CLI %d", c.name, c.spec, c.cli)
		}
	}
	if schemas.Items.Pattern != postgrestSchemaName.String() {
		t.Errorf("served_schemas pattern: spec %q, CLI %q",
			schemas.Items.Pattern, postgrestSchemaName.String())
	}
}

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

func TestDatabaseCreateSendsReplicas(t *testing.T) {
	rec := &captureRequest{}
	url := testsupport.NewAuthedServer(t, withCatalog(stubGetThenWrite(
		rec, databaseJSON(testDatabaseID, ""),
		http.StatusOK, databaseJSON(testDatabaseID, ""))))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "create",
		"--name", "mydb", "--region", "us-east-1", "--size", "small",
		"--replicas", "2", "--synchronous-replication=false"); err != nil {
		t.Fatalf("database create: %v", err)
	}
	for _, want := range []string{
		`"replicas":2`, `"synchronous_replication":false`,
	} {
		if !strings.Contains(rec.Body, want) {
			t.Errorf("body missing %s:\n%s", want, rec.Body)
		}
	}
}

func TestDatabaseUpdateReplicasOnlyWhenPassed(t *testing.T) {
	cases := map[string]struct {
		args          []string
		want, without []string
	}{
		"replicas alone": {
			[]string{"--replicas", "0"},
			[]string{`"replicas":0`},
			[]string{"synchronous_replication"}},
		"sync alone": {
			[]string{"--synchronous-replication"},
			[]string{`"synchronous_replication":true`},
			[]string{`"replicas"`}},
		"neither": {
			[]string{"--display-name", "x"},
			nil,
			[]string{`"replicas"`, "synchronous_replication"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := &captureRequest{}
			url := testsupport.NewAuthedServer(t, stubGetThenWrite(
				rec, databaseJSON(testDatabaseID, ""),
				http.StatusOK, databaseJSON(testDatabaseID, "")))
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			args := append([]string{"database", "update",
				testDatabaseID}, tc.args...)
			if err := runAuthed(t, rt, out, url, args...); err != nil {
				t.Fatalf("database update: %v", err)
			}
			for _, w := range tc.want {
				if !strings.Contains(rec.Body, w) {
					t.Errorf("body missing %s:\n%s", w, rec.Body)
				}
			}
			for _, w := range tc.without {
				if strings.Contains(rec.Body, w) {
					t.Errorf("body carries %s:\n%s", w, rec.Body)
				}
			}
		})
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
