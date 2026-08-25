package press

type FlowController struct {
	maxFlow float64
	current float64
}

func NewFlowController(maxFlow float64) *FlowController {
	return &FlowController{maxFlow: maxFlow}
}

func (f *FlowController) SetCurrent(flow float64) {
	f.current = flow
}

func (f *FlowController) Current() float64 {
	return f.current
}

func (f *FlowController) Limit() float64 {
	return f.maxFlow
}

func (f *FlowController) IsOverLimit() bool {
	return f.current > f.maxFlow
}

func (f *FlowController) AllowedFlow() float64 {
	if f.current > f.maxFlow {
		return f.maxFlow
	}
	return f.current
}
