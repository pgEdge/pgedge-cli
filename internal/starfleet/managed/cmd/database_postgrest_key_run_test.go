package cmd

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/testsupport"
)

const testKeyID = "pgedge_sk_39f633f0-003b-443c-b500-95f6e8a9c38c"

func keyJSON(kind, role, status, token string) string {
	tok := ""
	if token != "" {
		tok = `,"token":"` + token + `"`
	}
	return `{"id":"` + testKeyID + `","name":"server","kind":"` + kind +
		`","role":"` + role + `","status":"` + status +
		`","created_at":"2026-12-11T15:38:52Z"` + tok + `}`
}

func TestPostgRESTKeyCreateSendsTheRequestAndPrintsOnlyTheToken(t *testing.T) {
	cases := map[string]struct {
		args     []string
		resp     string
		wantBody []string
		without  string
	}{
		"secret": {
			[]string{"--name", "server", "--kind", "secret",
				"--role", "api_writer"},
			keyJSON("secret", "api_writer", "pending", "pgedge_sk_ey.a-b_c"),
			[]string{`"kind":"secret"`, `"role":"api_writer"`,
				`"name":"server"`},
			"",
		},
		"publishable, kind case-insensitive": {
			[]string{"--name", "server", "--kind", "Publishable"},
			keyJSON("publishable", "anon", "active", "pgedge_pk_ey.a-b_c"),
			[]string{`"kind":"publishable"`},
			`"role"`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := &captureRequest{}
			url := testsupport.NewAuthedServer(t,
				stubGetThenWrite(rec, "", http.StatusCreated, tc.resp))
			rt, out, errOut := testsupport.NewRuntime(t, "", "text")
			args := append([]string{"database", "postgrest", "key",
				"create", testDatabaseID}, tc.args...)
			if err := runAuthed(t, rt, out, url, args...); err != nil {
				t.Fatalf("key create: %v", err)
			}
			if rec.Method != http.MethodPost || !strings.HasSuffix(
				rec.Path, "/databases/"+testDatabaseID+"/postgrest/keys") {
				t.Errorf("sent %s %s", rec.Method, rec.Path)
			}
			for _, w := range tc.wantBody {
				if !strings.Contains(rec.Body, w) {
					t.Errorf("body missing %s: %s", w, rec.Body)
				}
			}
			if tc.without != "" && strings.Contains(rec.Body, tc.without) {
				t.Errorf("body carries %s: %s", tc.without, rec.Body)
			}
			if !strings.HasPrefix(out.String(), "pgedge_") ||
				!strings.HasSuffix(out.String(), "_ey.a-b_c\n") ||
				strings.Count(out.String(), "\n") != 1 {
				t.Errorf("stdout = %q, want the token alone", out.String())
			}
			if !strings.Contains(errOut.String(), "Created ") {
				t.Errorf("stderr missing the summary: %q", errOut.String())
			}
		})
	}
}

func TestPostgRESTKeyCreateRefusesBadFlagsBeforeTheClient(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string
	}{
		"unknown kind": {[]string{"--name", "k", "--kind", "admin"},
			`--kind must be publishable or secret, got "admin"`},
		"secret without role": {[]string{"--name", "k", "--kind", "secret"},
			"--kind secret needs --role"},
		"publishable with role": {[]string{"--name", "k", "--kind",
			"publishable", "--role", "x"}, "--role is not accepted"},
		"empty name": {[]string{"--name", "", "--kind", "publishable"},
			"--name must be 1 to 64 characters, got 0"},
		"name too long": {[]string{"--name", strings.Repeat("é", 65),
			"--kind", "publishable"},
			"--name must be 1 to 64 characters, got 65"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// No credentials configured: a refusal that came after the
			// client would answer exit 5, not 2.
			rt, _, _ := testsupport.NewRuntime(t, "", "text")
			err := runManaged(t, rt, new(bytes.Buffer), append([]string{"database",
				"postgrest", "key", "create", testDatabaseID},
				tc.args...)...)
			wantExit(t, err, ExitUsage, tc.want)
		})
	}
}

func TestPostgRESTKeyCreateNamesATakenName(t *testing.T) {
	url := testsupport.NewAuthedServer(t, stubGetThenWrite(
		&captureRequest{}, "", http.StatusConflict,
		`{"code":409,"message":"a key with that name already exists"}`))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"create", testDatabaseID, "--name", "browser", "--kind",
		"publishable")
	wantExit(t, err, ExitGeneral, `already has a PostgREST key named "browser"`)
	if strings.Contains(err.Error(), "busy") {
		t.Errorf("a taken name read as a busy resource: %v", err)
	}
}

func TestPostgRESTKeyCreateReadsABusy409AsBusy(t *testing.T) {
	url := testsupport.NewAuthedServer(t, stubGetThenWrite(
		&captureRequest{}, "", http.StatusConflict,
		`{"code":409,"message":"requires the database to be available"}`))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"create", testDatabaseID, "--name", "browser", "--kind",
		"publishable")
	if err == nil || strings.Contains(err.Error(), "already has") {
		t.Fatalf("a busy 409 read as a taken name: %v", err)
	}
}

const refusedPostgRESTJSON = `[{"service_id":"pgr00001",
	"service_type":"postgrest","state":"refused",
	"state_message":"served schemas do not exist: nosuch.",
	"postgrest_config":{"served_schemas":["public","nosuch"]}}]`

func TestPostgRESTUpdateWaitReportsARefusedConfig(t *testing.T) {
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	url := testsupport.NewAuthedServer(t,
		serviceWaitHandlerWith("succeeded", "", refusedPostgRESTJSON))
	err := runAuthed(t, rt, out, url, "database", "postgrest", "update",
		testDatabaseID, "--served-schemas", "public,nosuch", "--wait",
		"--wait-interval", "1", "--wait-timeout", "30")
	wantExit(t, err, ExitGeneral,
		"refused this PostgREST configuration and is still serving the "+
			"previous one: served schemas do not exist: nosuch.")
}

func TestServiceGetPrintsAStateMessage(t *testing.T) {
	url := testsupport.NewAuthedServer(t, stubGetThenWrite(
		&captureRequest{}, databaseJSON(testDatabaseID,
			refusedPostgRESTJSON), http.StatusOK, ""))
	rt, out, errOut := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "service", "get",
		testDatabaseID, "postgrest"); err != nil {
		t.Fatalf("service get: %v", err)
	}
	if !strings.Contains(errOut.String(),
		"postgrest is refused: served schemas do not exist: nosuch.") {
		t.Errorf("stderr = %q", errOut.String())
	}
}

func TestPostgRESTUpdateClearsOriginsWithAnEmptyList(t *testing.T) {
	rec := &captureRequest{}
	url := testsupport.NewAuthedServer(t, stubGetThenWrite(rec,
		databaseJSON(testDatabaseID, threeServicesJSON), http.StatusOK,
		databaseJSON(testDatabaseID, threeServicesJSON)))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "postgrest",
		"update", testDatabaseID, "--cors-allowed-origins", ""); err != nil {
		t.Fatalf("postgrest update: %v", err)
	}
	if !strings.Contains(rec.Body, `"allowed_origins":[]`) {
		t.Errorf("want an empty origins list sent, got:\n%s", rec.Body)
	}
}

func TestPostgRESTKeyCreateRefusesAnUnusableToken(t *testing.T) {
	rec := &captureRequest{}
	url := testsupport.NewAuthedServer(t, stubGetThenWrite(rec, "",
		http.StatusCreated,
		keyJSON("secret", "api_writer", "pending", `pgedge_sk_\u001b[2J`)))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"create", testDatabaseID, "--name", "server", "--kind", "secret",
		"--role", "api_writer")
	if err == nil || !strings.Contains(err.Error(), "no usable token") ||
		!strings.Contains(err.Error(), testKeyID) {
		t.Fatalf("want the token refused, got %v", err)
	}
	if strings.Contains(out.String(), "[2J") {
		t.Errorf("the refused token reached the output: %q", out.String())
	}
}

func TestPostgRESTKeyCreateJSONCarriesTheWholeKey(t *testing.T) {
	url := testsupport.NewAuthedServer(t, stubGetThenWrite(
		&captureRequest{}, "", http.StatusCreated,
		keyJSON("secret", "api_writer", "pending", "pgedge_sk_ey.x")))
	rt, out, _ := testsupport.NewRuntime(t, "", "json")
	if err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"create", testDatabaseID, "--name", "server", "--kind", "secret",
		"--role", "api_writer"); err != nil {
		t.Fatalf("key create -o json: %v", err)
	}
	for _, want := range []string{`"token":"pgedge_sk_ey.x"`,
		`"id":"` + testKeyID + `"`, `"status":"pending"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("json missing %s:\n%s", want, out.String())
		}
	}
}

func TestPostgRESTKeyListSaysWhenThereAreNone(t *testing.T) {
	url := testsupport.NewAuthedServer(t,
		stubGetThenWrite(&captureRequest{}, `[]`, http.StatusOK, ""))
	rt, out, errOut := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"list", testDatabaseID); err != nil {
		t.Fatalf("key list: %v", err)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(),
		"No PostgREST keys found.") {
		t.Errorf("stdout %q, stderr %q", out.String(), errOut.String())
	}
}

func TestPostgRESTKeyListShowsKeysAndRefusalReasons(t *testing.T) {
	body := `[` + keyJSON("publishable", "anon", "active", "pgedge_pk_t") +
		`,{"id":"pgedge_sk_1","name":"ghost","kind":"secret",` +
		`"role":"no_such_role","status":"refused",` +
		`"status_message":"The role no_such_role does not exist.",` +
		`"created_at":"2026-12-11T15:39:49Z"}]`
	url := testsupport.NewAuthedServer(t,
		stubGetThenWrite(&captureRequest{}, body, http.StatusOK, ""))
	rt, out, errOut := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"list", testDatabaseID); err != nil {
		t.Fatalf("key list: %v", err)
	}
	header := strings.Fields(strings.SplitN(out.String(), "\n", 2)[0])
	if strings.Join(header, " ") != "ID NAME KIND ROLE STATUS CREATED" {
		t.Errorf("header = %v", header)
	}
	if strings.Contains(out.String(), "pgedge_pk_t") {
		t.Errorf("text output leaked a token:\n%s", out.String())
	}
	if !strings.Contains(errOut.String(),
		"Key ghost is refused: The role no_such_role does not exist.") {
		t.Errorf("stderr missing the refusal: %q", errOut.String())
	}
}

func TestPostgRESTKeyRevokeDeletesAndPrintsNothingToStdout(t *testing.T) {
	rec := &captureRequest{}
	url := testsupport.NewAuthedServer(t,
		stubGetThenWrite(rec, "", http.StatusNoContent, ""))
	rt, out, errOut := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"revoke", testDatabaseID, testKeyID, "--force"); err != nil {
		t.Fatalf("key revoke: %v", err)
	}
	if rec.Method != http.MethodDelete || !strings.HasSuffix(rec.Path,
		"/databases/"+testDatabaseID+"/postgrest/keys/"+testKeyID) {
		t.Errorf("sent %s %s", rec.Method, rec.Path)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want nothing", out.String())
	}
	if !strings.Contains(errOut.String(), "revoked") {
		t.Errorf("stderr = %q", errOut.String())
	}
}

func TestPostgRESTKeyRevokeRefusesAPathChangingIDBeforeThePrompt(t *testing.T) {
	rt, _, _ := testsupport.NewRuntime(t, "", "text")
	err := runManaged(t, rt, new(bytes.Buffer), "database", "postgrest", "key",
		"revoke", testDatabaseID, "../other/keys/x")
	wantExit(t, err, ExitUsage, "is not one 'key list' shows")
}

// keyWaitServer answers the key write with writeStatus and writeBody,
// then each database GET with the next of statuses, repeating the last.
func keyWaitServer(
	t *testing.T, writeStatus int, writeBody string, statuses ...string,
) (url string, gets *int) {
	gets = new(int)
	url = testsupport.NewAuthedServer(t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method != http.MethodGet {
				w.WriteHeader(writeStatus)
				_, _ = w.Write([]byte(writeBody))
				return
			}
			s := statuses[min(*gets, len(statuses)-1)]
			*gets++
			_, _ = w.Write([]byte(strings.Replace(
				databaseJSON(testDatabaseID, ""),
				`"status":"available"`, `"status":"`+s+`"`, 1)))
		})
	return url, gets
}

func TestPostgRESTKeyWaitPollsTheDatabaseUntilAvailable(t *testing.T) {
	created := keyJSON("publishable", "anon", "active", "pgedge_pk_ey.a")
	cases := map[string]struct {
		args   []string
		status int
		body   string
	}{
		"create": {[]string{"create", testDatabaseID, "--name", "server",
			"--kind", "publishable"}, http.StatusCreated, created},
		"revoke": {[]string{"revoke", testDatabaseID, testKeyID,
			"--force"}, http.StatusNoContent, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			url, gets := keyWaitServer(t, tc.status, tc.body,
				"modifying", "available")
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			args := append([]string{"database", "postgrest", "key"},
				tc.args...)
			args = append(args, "--wait", "--wait-interval", "1")
			if err := runAuthed(t, rt, out, url, args...); err != nil {
				t.Fatalf("%s --wait: %v", name, err)
			}
			if *gets != 2 {
				t.Errorf("database read %d times, want 2: once "+
					"modifying, once available", *gets)
			}
		})
	}
}

func TestPostgRESTKeyCreateWithoutWaitReadsNothing(t *testing.T) {
	url, gets := keyWaitServer(t, http.StatusCreated,
		keyJSON("publishable", "anon", "active", "pgedge_pk_ey.a"),
		"modifying")
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"create", testDatabaseID, "--name", "server",
		"--kind", "publishable"); err != nil {
		t.Fatalf("key create: %v", err)
	}
	if *gets != 0 {
		t.Errorf("database read %d times without --wait", *gets)
	}
}

// The token is printed before the wait, so a wait that fails does not
// lose a secret key's only showing.
func TestPostgRESTKeyCreateWaitFailurePrintsTheTokenFirst(t *testing.T) {
	url, _ := keyWaitServer(t, http.StatusCreated,
		keyJSON("secret", "api_writer", "pending", "pgedge_sk_ey.a"),
		"failed")
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"create", testDatabaseID, "--name", "server", "--kind", "secret",
		"--role", "api_writer", "--wait")
	wantExit(t, err, ExitGeneral, "failed")
	if !strings.HasPrefix(out.String(), "pgedge_sk_ey.a\n") {
		t.Errorf("stdout = %q, want the token first", out.String())
	}
}
