package csqlcpb

func NewCatalog() *Catalog {
	return &Catalog{
		Queries: []*Query{},
		Metadata: &Meta{
			Kv: make(map[string]string),
		},
	}
}

func NewQuery() *Query {
	return &Query{
		Params: []*Param{},
		Fields: []*Field{},
		Metadata: &Meta{
			Kv: make(map[string]string),
		},
	}
}
