func (s *MemoryStore) CreateRun(pipelineName string, params map[string]string) (model.PipelineRun, error) {
	p, err := s.GetPipeline(pipelineName)
	if err != nil {
		return model.PipelineRun{}, fmt.Errorf("create run: %w", err) // 1. pipeline must exist
	}
	for name := range params {                                         // 2. no undeclared params
		if !p.HasParam(name) {
			return model.PipelineRun{}, &ValidationError{
				Field:  "params." + name,
				Reason: fmt.Sprintf("pipeline %q has no param named %q", p.Name, name),
			}
		}
	}
	final := make(map[string]string, len(p.Params))                   // 3. defaults fill the gaps
	for _, prm := range p.Params {
		if v, ok := params[prm.Name]; ok {
			final[prm.Name] = v
		} else {
			final[prm.Name] = prm.Default
		}
	}
	s.counter++
	run := model.PipelineRun{
		Name: fmt.Sprintf("%s-run-%d", p.Name, s.counter), PipelineName: p.Name,
		Namespace: p.Namespace, Status: model.StatusPending, Params: final, StartedAt: s.now(),
	}
	s.runs[run.Name] = run
	return run.DeepCopy(), nil
}
