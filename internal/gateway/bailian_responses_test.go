package gateway

import (
	"net/http/httptest"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

// Codex asks Bailian's Token Plan on /v1/responses as it came: the plan
// serves Responses there (#9203), so the turn is no longer translated to
// Chat Completions.
func TestBailianTokenPlanRelaysResponses(t *testing.T) {
	fresh(t)
	const responses = "https://token-plan.cn-beijing.maas.aliyuncs.com/compatible-mode/v1"
	p, err := provider.FromPreset("bailian-token-plan")
	if err != nil {
		t.Fatal(err)
	}
	if p.Responses != responses {
		t.Fatalf("preset responses %q, want %q", p.Responses, responses)
	}
	f := &fake{t: t, ctype: "application/json", reply: `{"id":"r1","object":"response","status":"completed","output":[]}`}
	up := httptest.NewServer(f)
	t.Cleanup(up.Close)
	p.Key, p.Models = "sk-sp-test", []string{"deepseek-v4.1-flash-1017"}
	p.Chat, p.Responses = up.URL+"/compatible-mode/v1", up.URL+"/compatible-mode/v1"
	p.Anthropic = ""
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	code, body := post(t, "/v1/responses", `{"model":"bailian-token-plan/deepseek-v4.1-flash-1017","stream":false,"input":"hi"}`)
	if code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if f.path != "/compatible-mode/v1/responses" {
		t.Errorf("asked at %q, want /compatible-mode/v1/responses", f.path)
	}
}
