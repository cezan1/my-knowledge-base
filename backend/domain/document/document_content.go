package document

type DocumentContent struct {
	value string
}

func DocumentContentFromValue(value string) DocumentContent {
	return DocumentContent{value: value}
}

func (c DocumentContent) Value() string {
	return c.value
}

func (c DocumentContent) String() string {
	return c.value
}

func (c DocumentContent) Truncate(maxLen int) string {
	if len(c.value) <= maxLen {
		return c.value
	}
	return c.value[:maxLen] + "..."
}
