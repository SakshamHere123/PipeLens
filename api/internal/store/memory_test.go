func TestGetPipeline(t *testing.T) {
	s := newTestStore(t)
	tests := []struct {
		name     string
		pipeline string
		wantErr  error
	}{
		{name: "exists", pipeline: "unit-tests", wantErr: nil},
		{name: "missing", pipeline: "nope", wantErr: ErrNotFound},
		{name: "empty name", pipeline: "", wantErr: ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := s.GetPipeline(tc.pipeline)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err == nil && p.Name != tc.pipeline {
				t.Errorf("Name = %q, want %q", p.Name, tc.pipeline)
			}
		})
	}
}
