package conversation

type Citation struct {
	value string
}

func CitationFromValue(value string) Citation {
	return Citation{value: value}
}

func (c Citation) Value() string {
	return c.value
}

func (c Citation) String() string {
	return c.value
}

func CitationsFromValues(values []string) []Citation {
	citations := make([]Citation, len(values))
	for i, v := range values {
		citations[i] = CitationFromValue(v)
	}
	return citations
}
