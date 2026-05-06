package shared

import (
	"time"
)

type DateTime struct {
	t time.Time
}

func DateTimeNow() DateTime {
	return DateTime{t: time.Now()}
}

func DateTimeFromTime(t time.Time) DateTime {
	return DateTime{t: t}
}

func DateTimeFromString(s string) (DateTime, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	
	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return DateTime{t: t}, nil
		}
	}
	return DateTime{}, &time.ParseError{Layout: s, Value: s, Message: "cannot parse datetime"}
}

func (d DateTime) String() string {
	return d.t.Format("2006-01-02 15:04:05")
}

func (d DateTime) Time() time.Time {
	return d.t
}

func (d DateTime) Equal(other DateTime) bool {
	return d.t.Equal(other.t)
}
