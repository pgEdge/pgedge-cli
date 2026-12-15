package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/testsupport"
)

const branchKeysPath = "/databases/" + testDatabaseID + "/branches/" +
	testBranchID + "/postgrest/keys"

// The branch key verbs share the database's implementation; what the
// scope changes is the endpoint, so each verb's path is the assertion.
func TestBranchPostgRESTKeyVerbsUseTheBranchEndpoints(t *testing.T) {
	cases := map[string]struct {
		args       []string
		method     string
		path       string
		status     int
		body       string
		wantStdout string
	}{
		"create": {
			[]string{"create", testDatabaseID, testBranchID, "--name",
				"server", "--kind", "publishable"},
			http.MethodPost, branchKeysPath, http.StatusCreated,
			keyJSON("publishable", "anon", "active", "pgedge_pk_ey.a"),
			"pgedge_pk_ey.a\n",
		},
		"revoke": {
			[]string{"revoke", testDatabaseID, testBranchID, testKeyID,
				"--force"},
			http.MethodDelete, branchKeysPath + "/" + testKeyID,
			http.StatusNoContent, "", "",
		},
		"list": {
			[]string{"list", testDatabaseID, testBranchID},
			http.MethodGet, branchKeysPath, http.StatusOK,
			"[" + keyJSON("publishable", "anon", "active", "") + "]",
			"server",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var method, path string
			url := testsupport.NewAuthedServer(t,
				func(w http.ResponseWriter, r *http.Request) {
					method, path = r.Method, r.URL.Path
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
				})
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			args := append([]string{"database", "branch", "postgrest",
				"key"}, tc.args...)
			if err := runAuthed(t, rt, out, url, args...); err != nil {
				t.Fatalf("branch key %s: %v", name, err)
			}
			if method != tc.method || !strings.HasSuffix(path, tc.path) {
				t.Errorf("sent %s %s, want %s ...%s",
					method, path, tc.method, tc.path)
			}
			if tc.wantStdout == "" && out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
			if !strings.Contains(out.String(), tc.wantStdout) {
				t.Errorf("stdout = %q, want %q", out.String(),
					tc.wantStdout)
			}
		})
	}
}

func TestBranchPostgRESTKeyCreateNamesTheBranchForATakenName(t *testing.T) {
	url := testsupport.NewAuthedServer(t, testsupport.JSONHandler(
		http.StatusConflict,
		`{"code":409,"message":"`+postgrestKeyNameTaken+`"}`))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "branch", "postgrest",
		"key", "create", testDatabaseID, testBranchID, "--name", "server",
		"--kind", "publishable")
	wantExit(t, err, ExitGeneral, "this branch already has")
}

// branchWaitServer answers the write with writeStatus and writeBody,
// then each GET with the branch at the next of statuses, repeating the
// last, and records the write's body and every GET's path.
func branchWaitServer(
	t *testing.T, writeStatus int, writeBody string, statuses ...string,
) (url string, sent *string, gets *[]string) {
	sent, gets = new(string), new([]string)
	url = testsupport.NewAuthedServer(t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method != http.MethodGet {
				b, _ := io.ReadAll(r.Body)
				*sent = string(b)
				w.WriteHeader(writeStatus)
				_, _ = w.Write([]byte(writeBody))
				return
			}
			s := statuses[min(len(*gets), len(statuses)-1)]
			*gets = append(*gets, r.URL.Path)
			_, _ = w.Write([]byte(strings.Replace(
				branchJSON(testDatabaseID, testBranchID),
				`"status":"available"`, `"status":"`+s+`"`, 1)))
		})
	return url, sent, gets
}

func TestBranchPostgRESTWaitPollsTheBranchUntilAvailable(t *testing.T) {
	cases := map[string]struct {
		args   []string
		status int
		body   string
	}{
		"key create": {[]string{"key", "create", testDatabaseID,
			testBranchID, "--name", "server", "--kind", "publishable"},
			http.StatusCreated,
			keyJSON("publishable", "anon", "active", "pgedge_pk_ey.a")},
		"key revoke": {[]string{"key", "revoke", testDatabaseID,
			testBranchID, testKeyID, "--force"}, http.StatusNoContent, ""},
		"update": {[]string{"update", testDatabaseID, testBranchID,
			"--cors-allowed-origins", "https://app.example.com"},
			http.StatusAccepted, branchJSON(testDatabaseID, testBranchID)},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			url, _, gets := branchWaitServer(t, tc.status, tc.body,
				"modifying", "available")
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			args := append([]string{"database", "branch", "postgrest"},
				tc.args...)
			args = append(args, "--wait", "--wait-interval", "1")
			if err := runAuthed(t, rt, out, url, args...); err != nil {
				t.Fatalf("%s --wait: %v", name, err)
			}
			if len(*gets) != 2 {
				t.Fatalf("read %d times, want 2: once modifying, "+
					"once available", len(*gets))
			}
			want := "/databases/" + testDatabaseID + "/branches/" +
				testBranchID
			for _, p := range *gets {
				if !strings.HasSuffix(p, want) {
					t.Errorf("polled %s, want the branch", p)
				}
			}
		})
	}
}

func TestBranchPostgRESTUpdateSendsTheWholeList(t *testing.T) {
	cases := map[string]struct {
		flag string
		want string
	}{
		"two origins": {"https://a.example.com,https://b.example.com",
			`{"allowed_origins":["https://a.example.com","https://b.example.com"]}`},
		// [] rather than null, which the API refuses.
		"empty clears": {"", `{"allowed_origins":[]}`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			url, sent, _ := branchWaitServer(t, http.StatusAccepted,
				branchJSON(testDatabaseID, testBranchID), "available")
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			if err := runAuthed(t, rt, out, url, "database", "branch",
				"postgrest", "update", testDatabaseID, testBranchID,
				"--cors-allowed-origins", tc.flag); err != nil {
				t.Fatalf("update: %v", err)
			}
			if *sent != tc.want {
				t.Errorf("sent %s, want %s", *sent, tc.want)
			}
			if out.Len() != 0 {
				t.Errorf("text stdout = %q, want empty", out.String())
			}
		})
	}
}

func TestBranchPostgRESTUpdateRefusesBadOriginsBeforeTheClient(t *testing.T) {
	// Distinct, so the count check is what refuses it.
	hosts := make([]string, postgrestMaxOrigins+1)
	for i := range hosts {
		hosts[i] = fmt.Sprintf("https://h%d.example.com", i)
	}
	many := strings.Join(hosts, ",")
	cases := map[string]struct {
		flag, want string
	}{
		"too many":  {many, "at most 32 origins"},
		"too long":  {"https://" + strings.Repeat("a", 250) + ".com", "at most 255"},
		"duplicate": {"https://a.example.com,https://a.example.com", "twice"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rt, _, _ := testsupport.NewRuntime(t, "", "text")
			err := runManaged(t, rt, new(bytes.Buffer), "database",
				"branch", "postgrest", "update", testDatabaseID,
				testBranchID, "--cors-allowed-origins", tc.flag)
			wantExit(t, err, ExitUsage, tc.want)
		})
	}
}

// branchWithKeys is branchJSON carrying the postgrest_keys that only
// the create response holds.
func branchWithKeys(keys ...string) string {
	b := branchJSON(testDatabaseID, testBranchID)
	return strings.TrimSuffix(strings.TrimSpace(b), "}") +
		`,"postgrest_keys":[` + strings.Join(keys, ",") + `]}`
}

func TestBranchCreatePrintsTheBranchKeysWithTokens(t *testing.T) {
	url := testsupport.NewAuthedServer(t, testsupport.JSONHandler(
		http.StatusCreated, branchWithKeys(
			keyJSON("publishable", "anon", "active", "pgedge_pk_ey.p"),
			keyJSON("secret", "api_writer", "pending", "pgedge_sk_ey.s"))))
	rt, out, errOut := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "branch", "create",
		testDatabaseID); err != nil {
		t.Fatalf("branch create: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "ID ") ||
		!strings.HasSuffix(strings.TrimSpace(lines[0]), "TOKEN") {
		t.Fatalf("stdout = %q, want a header and two key rows",
			out.String())
	}
	for i, tok := range []string{"pgedge_pk_ey.p", "pgedge_sk_ey.s"} {
		if !strings.HasSuffix(strings.TrimSpace(lines[i+1]), tok) {
			t.Errorf("row %d = %q, want it to end in %s",
				i+1, lines[i+1], tok)
		}
	}
	if !strings.Contains(errOut.String(), "Branch "+testBranchID) {
		t.Errorf("stderr missing the summary: %q", errOut.String())
	}
}

func TestBranchCreateWithoutKeysPrintsNothingToStdout(t *testing.T) {
	url := testsupport.NewAuthedServer(t, testsupport.JSONHandler(
		http.StatusCreated, branchJSON(testDatabaseID, testBranchID)))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "branch", "create",
		testDatabaseID); err != nil {
		t.Fatalf("branch create: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want empty", out.String())
	}
}

// A token outside the alphabet is refused, not escaped, and the
// usable keys are still printed before the error.
func TestBranchCreateRefusesAnUnusableTokenAfterPrintingTheRest(t *testing.T) {
	bad := strings.Replace(
		keyJSON("secret", "api_writer", "pending", "pgedge_sk_ey\\u001b"),
		testKeyID, "pgedge_sk_bad", 1)
	url := testsupport.NewAuthedServer(t, testsupport.JSONHandler(
		http.StatusCreated, branchWithKeys(
			keyJSON("publishable", "anon", "active", "pgedge_pk_ey.p"),
			bad)))
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "branch", "create",
		testDatabaseID)
	if err == nil || !strings.Contains(err.Error(), "pgedge_sk_bad") ||
		!strings.Contains(err.Error(), testBranchID+" was created") {
		t.Fatalf("err = %v, want it to name the branch and the key", err)
	}
	if !strings.Contains(out.String(), "pgedge_pk_ey.p") {
		t.Errorf("stdout = %q, want the usable key", out.String())
	}
	if strings.Contains(out.String(), "\x1b") {
		t.Errorf("stdout carries the unusable token: %q", out.String())
	}
}

func TestBranchCreateJSONCarriesTheKeys(t *testing.T) {
	url := testsupport.NewAuthedServer(t, testsupport.JSONHandler(
		http.StatusCreated, branchWithKeys(
			keyJSON("secret", "api_writer", "pending", "pgedge_sk_ey.s"))))
	rt, out, _ := testsupport.NewRuntime(t, "", "json")
	if err := runAuthed(t, rt, out, url, "database", "branch", "create",
		testDatabaseID); err != nil {
		t.Fatalf("branch create: %v", err)
	}
	if !strings.Contains(out.String(), `"postgrest_keys"`) ||
		!strings.Contains(out.String(), "pgedge_sk_ey.s") ||
		strings.Contains(out.String(), "TOKEN") {
		t.Errorf("stdout = %s, want the branch JSON with its keys",
			out.String())
	}
}
