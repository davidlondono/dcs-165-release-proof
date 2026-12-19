package generated

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"


	"github.com/davidlondono/dcs-165-release-proof/internal/bootstrap"
	"github.com/davidlondono/dcs-165-release-proof/internal/identity"
	"github.com/davidlondono/dcs-165-release-proof/internal/platform/config"

)

func TestPrivateUIComposition(t *testing.T) {
	const origin = "http://localhost:8080"
	const credential = "test-service-credential"
	dir := t.TempDir()
	environment := map[string]string{
		"SQLITE_PATH": filepath.Join(dir, "app.db"),
		"STORAGE_LOCAL_PATH": filepath.Join(dir, "files"),
		"APP_PUBLIC_URL": origin,
		"HTTP_SECURE": "false",
	}
	lookup := func(key string) (string, bool) { value, ok := environment[key]; return value, ok }
	cfg, err := config.LoadSharedFrom(lookup)
	if err != nil { t.Fatal(err) }
	cfg.PrivateUIServiceCredential = credential
	app, err := bootstrap.New(context.Background(), cfg, Plan())
	if err != nil { t.Fatal(err) }
	t.Cleanup(func() { if err := app.Close(context.Background()); err != nil { t.Error(err) } })
	request := func(method, path, body, token, cookie, csrf string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, origin+path, bytes.NewBufferString(body))
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("Origin", origin)
		if token != "" { req.Header.Set("Authorization", "Bearer "+token) }
		if cookie != "" { req.Header.Set("Cookie", cookie) }
		if csrf != "" { req.Header.Set("X-CSRF-Token", csrf) }
		response := httptest.NewRecorder()
		app.Handler.ServeHTTP(response, req)
		return response
	}
	const prefix = "/_internal/ui/v1"
	if got := request("GET", prefix+"/setup", "", "wrong", "", "").Code; got != http.StatusUnauthorized { t.Fatalf("bad service credential: %d", got) }
	setup := request("GET", prefix+"/setup", "", credential, "", "")
	if setup.Code != http.StatusOK { t.Fatalf("setup: %d %s", setup.Code, setup.Body.String()) }
	var status struct { CSRFToken string `json:"csrfToken"` }
	if err := json.Unmarshal(setup.Body.Bytes(), &status); err != nil || status.CSRFToken == "" { t.Fatalf("setup token: %v", err) }
	body := `{"email":"owner@example.com","password":"correct horse battery staple","passwordConfirmation":"correct horse battery staple","workspaceName":"Test","workspaceLocale":"en"}`
	if got := request("POST", prefix+"/setup", body, credential, "setup_csrf="+status.CSRFToken, "").Code; got != http.StatusForbidden { t.Fatalf("missing setup CSRF: %d", got) }
	created := request("POST", prefix+"/setup", body, credential, "setup_csrf="+status.CSRFToken, status.CSRFToken)
	if created.Code != http.StatusCreated { t.Fatalf("create owner: %d %s", created.Code, created.Body.String()) }
	var session struct { SessionSecret string `json:"sessionSecret"`; CSRFSecret string `json:"csrfSecret"`; WorkspaceID string `json:"workspaceId"` }
	if err := json.Unmarshal(created.Body.Bytes(), &session); err != nil || session.SessionSecret == "" || session.CSRFSecret == "" { t.Fatalf("session: %v", err) }
	if got := request("POST", prefix+"/auth/sign-in", `{"email":"owner@example.com","password":"wrong"}`, credential, "", "").Code; got != http.StatusUnauthorized { t.Fatalf("bad password: %d", got) }
	signedIn := request("POST", prefix+"/auth/sign-in", `{"email":"owner@example.com","password":"correct horse battery staple"}`, credential, "", "")
	if signedIn.Code != http.StatusOK { t.Fatalf("sign in: %d %s", signedIn.Code, signedIn.Body.String()) }
	if err := json.Unmarshal(signedIn.Body.Bytes(), &session); err != nil || session.SessionSecret == "" { t.Fatalf("sign-in session: %v", err) }
	if got := request("GET", prefix+"/session", "", credential, "session="+session.SessionSecret, "").Code; got != http.StatusOK { t.Fatalf("session read: %d", got) }
	if got := request("POST", prefix+"/workspaces", `{}`, credential, "session="+session.SessionSecret, "").Code; got != http.StatusForbidden { t.Fatalf("missing session CSRF: %d", got) }
	workspaceID, err := identity.ParseWorkspaceID(session.WorkspaceID)
	if err != nil { t.Fatal(err) }

	settingsPath := fmt.Sprintf("%s/workspaces/%d/settings", prefix, workspaceID)
	if got := request("GET", settingsPath, "", credential, "", "").Code; got != http.StatusUnauthorized { t.Fatalf("workspace settings without session: %d", got) }
	if response := request("GET", settingsPath, "", credential, "session="+session.SessionSecret, ""); response.Code != http.StatusOK { t.Fatalf("workspace settings: %d %s", response.Code, response.Body.String()) }
	for _, list := range []struct { key, query, column string; visible bool }{
		{key: "members", query: "role=owner", column: "created_at", visible: true},
	} {
		path := fmt.Sprintf("%s/workspaces/%d/lists/%s/views", prefix, workspaceID, list.key)
		cookie := "session="+session.SessionSecret
		if response := request("GET", path, "", credential, cookie, ""); response.Code != http.StatusOK { t.Fatalf("%s views: %d %s", list.key, response.Code, response.Body.String()) }
		columns, err := json.Marshal(map[string]any{"visible": map[string]bool{list.column: list.visible}, "order": []string{list.column}})
		if err != nil { t.Fatal(err) }
		if response := request("POST", path+"/columns", string(columns), credential, cookie, session.CSRFSecret); response.Code != http.StatusOK { t.Fatalf("%s save columns: %d %s", list.key, response.Code, response.Body.String()) }
		payload, err := json.Marshal(map[string]string{"name": "Saved", "query": list.query})
		if err != nil { t.Fatal(err) }
		if response := request("POST", path, string(payload), credential, cookie, ""); response.Code != http.StatusForbidden { t.Fatalf("%s missing CSRF: %d", list.key, response.Code) }
		created := request("POST", path, string(payload), credential, cookie, session.CSRFSecret)
		if created.Code != http.StatusCreated { t.Fatalf("%s create view: %d %s", list.key, created.Code, created.Body.String()) }
		var views struct { Views []struct { ID int64 `json:"id"` } `json:"views"` }
		if err := json.Unmarshal(created.Body.Bytes(), &views); err != nil || len(views.Views) != 1 { t.Fatalf("%s created views: %v %s", list.key, err, created.Body.String()) }
		changed, err := json.Marshal(map[string]any{"visible": map[string]bool{list.column: !list.visible}, "order": []string{}})
		if err != nil { t.Fatal(err) }
		if response := request("POST", path+"/columns", string(changed), credential, cookie, session.CSRFSecret); response.Code != http.StatusOK { t.Fatalf("%s change columns: %d %s", list.key, response.Code, response.Body.String()) }
		applied := request("POST", fmt.Sprintf("%s/%d/apply", path, views.Views[0].ID), `{}`, credential, cookie, session.CSRFSecret)
		if applied.Code != http.StatusOK { t.Fatalf("%s apply view: %d %s", list.key, applied.Code, applied.Body.String()) }
		var state struct { Query string `json:"query"`; Visible map[string]bool `json:"visible"`; Order []string `json:"order"` }
		if err := json.Unmarshal(applied.Body.Bytes(), &state); err != nil || state.Query != list.query || state.Visible != nil || state.Order != nil { t.Fatalf("%s applied state %+v query %q: %v", list.key, state, list.query, err) }
		restored := request("GET", path, "", credential, cookie, "")
		var preferences struct { Visible map[string]bool `json:"visible"`; Order []string `json:"order"` }
		if err := json.Unmarshal(restored.Body.Bytes(), &preferences); err != nil || preferences.Visible[list.column] == list.visible || len(preferences.Order) != 0 { t.Fatalf("%s restored columns: %+v %v", list.key, preferences, err) }
	}
	for _, omitted := range []string{
		"clients",
		"files",
		"transactions",
	} {
		path := fmt.Sprintf("%s/workspaces/%d/lists/%s/views", prefix, workspaceID, omitted)
		if response := request("GET", path, "", credential, "session="+session.SessionSecret, ""); response.Code == http.StatusOK { t.Fatalf("omitted %s views exposed", omitted) }
	}
	rolePath := settingsPath+"/roles/new/detail"
	if response := request("GET", rolePath, "", credential, "session="+session.SessionSecret, ""); response.Code != http.StatusOK { t.Fatalf("role editor: %d %s", response.Code, response.Body.String()) }
	roleDraft := `{"kind":"create","expectedVersion":0,"name":"Reviewer","parentIds":[],"grants":[{"permission":"clients:read","conditions":[]}]}`
	preview := request("POST", rolePath+"/preview", roleDraft, credential, "session="+session.SessionSecret, session.CSRFSecret)
	if preview.Code != http.StatusOK { t.Fatalf("role preview: %d %s", preview.Code, preview.Body.String()) }
	var impact struct { PreviewToken string `json:"previewToken"` }
	if err := json.Unmarshal(preview.Body.Bytes(), &impact); err != nil || impact.PreviewToken == "" { t.Fatalf("role preview token: %v", err) }
	applyBody := fmt.Sprintf(`{"kind":"create","expectedVersion":0,"name":"Reviewer","parentIds":[],"grants":[{"permission":"clients:read","conditions":[]}],"previewToken":%q,"confirm":true}`, impact.PreviewToken)
	if response := request("POST", rolePath+"/apply", applyBody, credential, "session="+session.SessionSecret, session.CSRFSecret); response.Code != http.StatusOK { t.Fatalf("role apply: %d %s", response.Code, response.Body.String()) }
	list := request("GET", settingsPath+"/roles", "", credential, "session="+session.SessionSecret, "")
	var roleList struct { Roles []struct { Name string `json:"name"` } `json:"roles"` }
	if err := json.Unmarshal(list.Body.Bytes(), &roleList); list.Code != http.StatusOK || err != nil || len(roleList.Roles) != 1 || roleList.Roles[0].Name != "Reviewer" { t.Fatalf("saved role list: %d %s (%v)", list.Code, list.Body.String(), err) }
}




