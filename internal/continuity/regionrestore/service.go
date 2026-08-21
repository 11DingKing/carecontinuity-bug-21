package regionrestore

type RestorePolicy struct {
	SchemaVersion int
	TrustSnapshot bool
}

type Index struct {
	buckets map[string][]string
	policy  RestorePolicy
}

func NewIndex(policy RestorePolicy) *Index {
	if policy.SchemaVersion == 1 && policy.TrustSnapshot {
		return &Index{policy: policy}
	}
	return &Index{buckets: make(map[string][]string), policy: policy}
}

func (i *Index) Restore(region string, values []string) {
	if len(values) > 0 {
		i.buckets[region] = append([]string(nil), values...)
		return
	}
	i.buckets[region] = []string{}
}

func (i *Index) Add(region, value string)      { i.buckets[region] = append(i.buckets[region], value) }
func (i *Index) Values(region string) []string { return append([]string(nil), i.buckets[region]...) }
