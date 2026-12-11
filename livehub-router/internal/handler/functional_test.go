package handler

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"

	"github.com/p4ccu/LiveHub/livehub-router/internal/model"
	"github.com/p4ccu/LiveHub/livehub-router/internal/parser"
)

// These tests are the L3 functional/interface layer: they exercise the public
// HTTP contract (status codes, field names and the task hand-off) without
// reaching the network.
func TestFunctionalDispatchContract(t *testing.T) {
	fake := &fakeParser{
		platform: model.PlatformXiaohongshu,
		host:     "xhslink.com",
		result: &parser.Result{
			Platform: model.PlatformXiaohongshu,
			Items: []model.MediaItem{
				{Type: model.MediaTypeLivePhoto, ImageURL: "https://img/1.jpg", VideoURL: "https://vid/1.mp4"},
			},
		},
	}
	agent := &fakeDispatcher{}
	engine := testRouter(t, fake, agent)

	recorder := doDispatch(engine, "router-secret", `{"raw_text":"https://xhslink.com/a/abc","album_name":"Contract"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var response model.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != 0 || response.Platform != model.PlatformXiaohongshu {
		t.Fatalf("response = %#v", response)
	}
	if !regexp.MustCompile(`^lh_\d{8}_[0-9a-f]{6}$`).MatchString(response.TaskID) {
		t.Fatalf("task_id = %q", response.TaskID)
	}
	if agent.calls != 1 || agent.task.AlbumName != "Contract" {
		t.Fatalf("dispatched task = %#v, calls=%d", agent.task, agent.calls)
	}
	if len(agent.task.Items) != 1 || agent.task.Items[0].Type != model.MediaTypeLivePhoto {
		t.Fatalf("items = %#v", agent.task.Items)
	}
}

func TestFunctionalAuthenticationAndValidation(t *testing.T) {
	engine := testRouter(t, nil, &fakeDispatcher{})

	if recorder := doDispatch(engine, "", `{"raw_text":"https://xhslink.com/a/abc"}`); recorder.Code != http.StatusUnauthorized {
		t.Errorf("missing token status = %d", recorder.Code)
	}
	if recorder := doDispatch(engine, "router-secret", `{"raw_text":"   "}`); recorder.Code != http.StatusBadRequest {
		t.Errorf("empty raw_text status = %d", recorder.Code)
	}
}
