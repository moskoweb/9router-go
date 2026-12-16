//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestTypeSafeSystemOneForwardsTypedDecisions(t *testing.T) {
	env := newEnv(t)
	const reply = `{"model":"jev-1.14.0","answers":{"urgent":{"type":"noul","noul":0.91}}}`
	up := env.NewUpstream(t, JSONResponder(http.StatusOK, reply))
	env.addConnectionWithEndpoint(t, "typesafe-1", "typesafe", "TypeSafe test", up, "typesafe-test-key", "", 1)

	state := map[string]any{"ticket": "Payment service unavailable"}
	questions := map[string]any{"urgent": map[string]any{"type": "noul", "instructions": "Does this ticket need an urgent response?"}}
	res := env.Post(t, "/v1/systemone", map[string]any{
		"model": "typesafe/jev-latest", "state": state, "questions": questions,
	})
	if res.Status != http.StatusOK {
		t.Fatalf("status = %d, body %s", res.Status, truncate(res.Body))
	}
	if string(res.Body) != reply {
		t.Errorf("response = %s, want unmodified typed answers %s", res.Body, reply)
	}

	last := up.Last(t)
	if last.Method != http.MethodPost || last.Path != "/v1/systemone" || last.Model(t) != "jev-latest" {
		t.Errorf("unexpected upstream request: %s %s, model %s", last.Method, last.Path, last.Model(t))
	}
	if auth := last.Header.Get("Authorization"); auth != "Bearer typesafe-test-key" {
		t.Errorf("upstream auth = %q, want configured TypeSafe credential", auth)
	}
	var payload struct {
		State     map[string]any `json:"state"`
		Questions map[string]any `json:"questions"`
	}
	if err := json.Unmarshal(last.Body, &payload); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(payload.State, state) || !reflect.DeepEqual(payload.Questions, questions) {
		t.Errorf("state or questions changed upstream: %s", last.Body)
	}
}
