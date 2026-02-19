package domain

import (
	"time"
)

type Date struct {
	*BaseValueObject
	value time.Time
}

func NewDate(t time.Time) *Date {
	return &Date{
		BaseValueObject: NewBaseValueObject(t),
		value:           t,
	}
}

func NewDateNow() *Date {
	return NewDate(time.Now())
}

func NewDateFromUnix(timestamp int64) *Date {
	return NewDate(time.Unix(timestamp, 0))
}

func NewDateFromUnixMilli(timestamp int64) *Date {
	return NewDate(time.UnixMilli(timestamp))
}

func NewDateFromString(layout, value string) (*Date, error) {
	t, err := time.Parse(layout, value)
	if err != nil {
		return nil, err
	}
	return NewDate(t), nil
}

func (d *Date) Value() time.Time {
	return d.value
}

func (d *Date) Unix() int64 {
	return d.value.Unix()
}

func (d *Date) UnixMilli() int64 {
	return d.value.UnixMilli()
}

func (d *Date) Format(layout string) string {
	return d.value.Format(layout)
}

func (d *Date) String() string {
	return d.value.Format(time.RFC3339)
}

func (d *Date) IsBefore(other *Date) bool {
	return d.value.Before(other.value)
}

func (d *Date) IsAfter(other *Date) bool {
	return d.value.After(other.value)
}

func (d *Date) AddDays(days int) *Date {
	return NewDate(d.value.AddDate(0, 0, days))
}

func (d *Date) AddMonths(months int) *Date {
	return NewDate(d.value.AddDate(0, months, 0))
}

func (d *Date) AddYears(years int) *Date {
	return NewDate(d.value.AddDate(years, 0, 0))
}

func (d *Date) Year() int {
	return d.value.Year()
}

func (d *Date) Month() time.Month {
	return d.value.Month()
}

func (d *Date) Day() int {
	return d.value.Day()
}

func (d *Date) Hour() int {
	return d.value.Hour()
}

func (d *Date) Minute() int {
	return d.value.Minute()
}

func (d *Date) Second() int {
	return d.value.Second()
}
