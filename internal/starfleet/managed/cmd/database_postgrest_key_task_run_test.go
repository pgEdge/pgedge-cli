package cmd

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/pgEdge/pgedge-cli/internal/testsupport"
)

// keyTaskServer answers the key write with writeStatus and a body
// naming freshTaskID, the task reads with the next of taskStatuses
// ("" lists no task yet), and every database read as available.
func keyTaskServer(
	t *testing.T, writeStatus int, writeBody string, taskStatuses ...string,
) (url string, taskIDs *[]string) {
	taskIDs = new([]string)
	reads := 0
	url = testsupport.NewAuthedServer(t,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method != http.MethodGet:
				w.WriteHeader(writeStatus)
				_, _ = w.Write([]byte(writeBody))
			case r.URL.Path == "/managed/v1/tasks":
				*taskIDs = append(*taskIDs, r.URL.Query().Get("id"))
				s := taskStatuses[min(reads, len(taskStatuses)-1)]
				reads++
				if s == "" {
					_, _ = w.Write([]byte(`[]`))
					return
				}
				_, _ = w.Write([]byte(`[` + taskJSON(freshTaskID, s,
					"2026-12-21T10:00:00Z") + `]`))
			default:
				_, _ = w.Write([]byte(databaseJSON(testDatabaseID, "")))
			}
		})
	return url, taskIDs
}

// withTask adds task_id to a key's JSON, or is revoke's body alone.
func withTask(key string) string {
	if key == "" {
		return `{"task_id":"` + freshTaskID + `"}`
	}
	return strings.TrimSuffix(key, "}") + `,"task_id":"` + freshTaskID + `"}`
}

func TestPostgRESTKeyWaitFollowsTheTaskTheResponseNames(t *testing.T) {
	created := withTask(keyJSON("publishable", "anon", "active",
		"pgedge_pk_ey.a"))
	cases := map[string]struct {
		args   []string
		status int
		body   string
	}{
		"create": {[]string{"create", testDatabaseID, "--name", "server",
			"--kind", "publishable"}, http.StatusCreated, created},
		"revoke": {[]string{"revoke", testDatabaseID, testKeyID,
			"--force"}, http.StatusOK, withTask("")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			// The first read lists nothing: a named task not yet listed
			// is waited for, not reported missing.
			url, ids := keyTaskServer(t, tc.status, tc.body,
				"", "running", "succeeded")
			rt, out, _ := testsupport.NewRuntime(t, "", "text")
			args := append([]string{"database", "postgrest", "key"},
				tc.args...)
			args = append(args, "--wait", "--wait-interval", "1")
			if err := runAuthed(t, rt, out, url, args...); err != nil {
				t.Fatalf("%s --wait: %v", name, err)
			}
			if len(*ids) != 3 {
				t.Fatalf("task read %d times, want 3", len(*ids))
			}
			for _, id := range *ids {
				if id != freshTaskID {
					t.Errorf("task read by id %q, want %s", id, freshTaskID)
				}
			}
		})
	}
}

func TestPostgRESTKeyWaitReportsAFailedTask(t *testing.T) {
	url, _ := keyTaskServer(t, http.StatusOK, withTask(""), "failed")
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"revoke", testDatabaseID, testKeyID, "--force", "--wait")
	wantExit(t, err, ExitGeneral, "task "+freshTaskID+" failed")
}

func TestPostgRESTKeyWithoutWaitNamesTheTask(t *testing.T) {
	url, ids := keyTaskServer(t, http.StatusOK, withTask(""), "running")
	rt, out, errOut := testsupport.NewRuntime(t, "", "text")
	if err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"revoke", testDatabaseID, testKeyID, "--force"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if len(*ids) != 0 {
		t.Errorf("task read %d times without --wait", len(*ids))
	}
	want := "managed task wait " + freshTaskID
	if !strings.Contains(errOut.String(), want) {
		t.Errorf("stderr %q does not name %q", errOut, want)
	}
	if out.Len() != 0 {
		t.Errorf("text-mode revoke wrote %q to stdout", out)
	}
}

func TestPostgRESTKeyRevokeJSONPrintsTheTask(t *testing.T) {
	url, _ := keyTaskServer(t, http.StatusOK, withTask(""), "running")
	rt, out, _ := testsupport.NewRuntime(t, "", "json")
	if err := runAuthed(t, rt, new(bytes.Buffer), url, "database",
		"postgrest", "key", "revoke", testDatabaseID, testKeyID,
		"--force"); err != nil {
		t.Fatalf("revoke -o json: %v", err)
	}
	if !strings.Contains(out.String(), `"task_id":"`+freshTaskID+`"`) {
		t.Errorf("stdout %q does not carry the task", out)
	}
}

// An unreadable task read ends the wait at once, rather than being
// retried as a task not yet listed until --wait-timeout.
func TestPostgRESTKeyWaitStopsOnAnUnreadableTaskRead(t *testing.T) {
	url := testsupport.NewAuthedServer(t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/managed/v1/tasks" {
				w.Header().Set("Content-Type", "text/plain")
				_, _ = w.Write([]byte("ok"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(withTask("")))
		})
	rt, out, _ := testsupport.NewRuntime(t, "", "text")
	err := runAuthed(t, rt, out, url, "database", "postgrest", "key",
		"revoke", testDatabaseID, testKeyID, "--force", "--wait",
		"--wait-timeout", "30")
	wantExit(t, err, ExitGeneral, "no readable task list")
}
