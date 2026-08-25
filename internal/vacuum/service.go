package vacuum

func (c *Controller) Pressure() float64 {
	return c.pump.Level()
}

func (c *Controller) NeedsService() bool {
	return c.pump.IsOn() && !c.pump.ReachedTarget()
}

func (c *Controller) Target() float64 {
	return c.pump.Target()
}
