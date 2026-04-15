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
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return DateTime{}, err
	}
	return DateTime{t: t}, nil
}

func (d DateTime) String() string {
	return d.t.Format(time.RFC3339)
}

func (d DateTime) Time() time.Time {
	return d.t
}

func (d DateTime) Equal(other DateTime) bool {
	return d.t.Equal(other.t)
}
