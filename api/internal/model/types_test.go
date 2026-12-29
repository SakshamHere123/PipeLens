package model

import "testing"

func TestIsFinished(t *testing.T) {
	tests := []struct {
		status RunStatus
		want   bool
	}{
		{StatusPending, false},
		{StatusRunning, false},
		{StatusSucceeded, true},
		{StatusFailed, true},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			r := PipelineRun{Status: tc.status}
			if got := r.IsFinished(); got != tc.want {
				t.Errorf("IsFinished() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPipelineRunDeepCopy(t *testing.T) {
	orig := PipelineRun{Name: "r1", Params: map[string]string{"revision": "main"}}

	shallow := orig // copies the struct, but Params still points to the same map
	shallow.Params["revision"] = "changed"
	if orig.Params["revision"] != "changed" {
		t.Fatal("expected a shallow copy to share the map (this shows the problem)")
	}

	orig.Params["revision"] = "main"
	deep := orig.DeepCopy()
	deep.Params["revision"] = "changed"
	if orig.Params["revision"] != "main" {
		t.Errorf("DeepCopy shares the map: orig revision = %q", orig.Params["revision"])
	}
}
