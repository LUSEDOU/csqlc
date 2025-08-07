package proto

func NewCatalog(queries ...*Query) *Catalog {
	return &Catalog{
		Queries: []*Query{},
	}
}

func NewQuery(name string, sql string, params []*Param, fields []*Field) *Query {
	return &Query{
		Name:   name,
		Sql:    sql,
		Params: params,
		Fields: fields,
	}
}

func NewParam(name string, sqlType string) *Param {
	return &Param{
		Name: name,
		Type: sqlType,
	}
}

func NewField(name string, sqlType string) *Field {
	return &Field{
		Name: name,
		Type: sqlType,
	}
}
