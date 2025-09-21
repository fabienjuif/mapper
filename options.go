package mapper

// SetOptions allows to set mapper options with a fluent pattern, so you could
// write:
//
//	var mymapper = Mapper(...).SetOptions(WithComma(','))
//
// instead of
//
//	var mymapper = Mapper()
//	mymapper.Comma = ','
func (m *Mapper) SetOptions(opts ...MapperOption) *Mapper {
	for _, opt := range opts {
		opt(m)
	}
	return m
}

type MapperOption func(m *Mapper)

func WithFieldMapper(fm FieldMapper) MapperOption {
	if fm == nil {
		fm = Direct
	}
	return func(m *Mapper) {
		m.FieldMapper = fm
	}
}

func WithComma(comma rune) MapperOption {
	return func(m *Mapper) {
		m.Comma = comma
	}
}

func WithMark(mark rune) MapperOption {
	return func(m *Mapper) {
		m.Mark = mark
	}
}
