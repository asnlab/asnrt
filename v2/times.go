package asnrt

import (
	"fmt"
	"time"
)

type timeConverter struct {
	kind   string
	layout string
}

type timeOfDayConverter struct{}

type timeStringConverter struct{}

// The converters of the time types (X.680 38).
var (
	// DateConv is DATE as time.Time, text 2026-11-27: the date of the value
	// as it is, read back at midnight UTC. A year beyond 0..9999 has no such
	// text and is refused.
	DateConv TimeConverter = timeConverter{"DATE", "2006-01-02"}
	// DateTimeConv is DATE-TIME as time.Time, text 2026-11-27T12:30:00: the
	// date and time of the value as it is, read back in UTC. A year beyond
	// 0..9999 or a fraction of a second is refused.
	DateTimeConv TimeConverter = timeConverter{"DATE-TIME", "2006-01-02T15:04:05"}
	// TimeOfDayConv is TIME-OF-DAY as time.Duration since midnight, text
	// 12:30:00. A fraction of a second, or a duration below 0 or from 24
	// hours, is refused.
	TimeOfDayConv TimeConverter = timeOfDayConverter{}
	// TimeStringConv is the other time types (UTCTime, GeneralizedTime, a
	// TIME with settings) as their text, a string.
	TimeStringConv TimeConverter = timeStringConverter{}
)

func refused(format string, a ...any) *Asn1Exception {
	return NewAsn1Exception(fmt.Sprintf(format, a...), "", nil)
}

func (c timeConverter) ToTimeString(value any) string {
	t := value.(time.Time)
	if t.Nanosecond() != 0 && c.kind != "DATE" {
		panic(refused("%v has a fraction of a second", t))
	}
	if t.Year() < 0 || t.Year() > 9999 {
		panic(refused("%v: the year is not 0..9999", t))
	}
	return t.Format(c.layout)
}

func (c timeConverter) FromTimeString(text string) any {
	t, err := time.ParseInLocation(c.layout, text, time.UTC)
	if err != nil || t.Format(c.layout) != text {
		panic(refused("not a %s: %q", c.kind, text))
	}
	return t
}

func (timeOfDayConverter) ToTimeString(value any) string {
	d := value.(time.Duration)
	if d < 0 || d >= 24*time.Hour {
		panic(refused("%v is not a time of day", d))
	}
	if d%time.Second != 0 {
		panic(refused("%v has a fraction of a second", d))
	}
	s := int64(d / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, s/60%60, s%60)
}

func (timeOfDayConverter) FromTimeString(text string) any {
	t, err := time.ParseInLocation("15:04:05", text, time.UTC)
	if err != nil || t.Format("15:04:05") != text {
		panic(refused("not a TIME-OF-DAY: %q", text))
	}
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute +
		time.Duration(t.Second())*time.Second
}

func (timeStringConverter) ToTimeString(value any) string  { return value.(string) }
func (timeStringConverter) FromTimeString(text string) any { return text }
