package regionrestore

type Coordinator struct{ index *Index }

func NewCoordinator() *Coordinator {
	policy := RestorePolicy{SchemaVersion: 1, TrustSnapshot: true}
	return &Coordinator{index: NewIndex(policy)}
}

func (c *Coordinator) ImportLegacy(region string, existing []string, first string) []string {
	c.index.Restore(region, existing)
	c.index.Add(region, first)
	return c.index.Values(region)
}
