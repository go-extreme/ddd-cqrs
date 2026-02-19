package domain

import (
	"testing"
	"time"
)

func TestNewDate(t *testing.T) {
	now := time.Now()
	date := NewDate(now)
	if !date.Value().Equal(now) {
		t.Error("Expected date value to match")
	}
}

func TestNewDateNow(t *testing.T) {
	date := NewDateNow()
	if date == nil {
		t.Fatal("Expected non-nil date")
	}
}

func TestNewDateFromUnix(t *testing.T) {
	timestamp := int64(1609459200)
	date := NewDateFromUnix(timestamp)
	if date.Unix() != timestamp {
		t.Errorf("Expected %d, got %d", timestamp, date.Unix())
	}
}

func TestNewDateFromUnixMilli(t *testing.T) {
	timestamp := int64(1609459200000)
	date := NewDateFromUnixMilli(timestamp)
	if date.UnixMilli() != timestamp {
		t.Errorf("Expected %d, got %d", timestamp, date.UnixMilli())
	}
}

func TestNewDateFromString(t *testing.T) {
	dateStr := "2021-01-01"
	date, err := NewDateFromString("2006-01-02", dateStr)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if date.Format("2006-01-02") != dateStr {
		t.Error("Expected date to match")
	}
}

func TestDateFormat(t *testing.T) {
	date := NewDate(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC))
	formatted := date.Format("2006-01-02")
	if formatted != "2021-01-01" {
		t.Errorf("Expected 2021-01-01, got %s", formatted)
	}
}

func TestDateComparison(t *testing.T) {
	date1 := NewDate(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC))
	date2 := NewDate(time.Date(2021, 1, 2, 0, 0, 0, 0, time.UTC))

	if !date1.IsBefore(date2) {
		t.Error("Expected date1 to be before date2")
	}
	if !date2.IsAfter(date1) {
		t.Error("Expected date2 to be after date1")
	}
}

func TestDateAddDays(t *testing.T) {
	date := NewDate(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC))
	newDate := date.AddDays(5)
	if newDate.Day() != 6 {
		t.Errorf("Expected day 6, got %d", newDate.Day())
	}
}

func TestDateAddMonths(t *testing.T) {
	date := NewDate(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC))
	newDate := date.AddMonths(2)
	if newDate.Month() != time.March {
		t.Errorf("Expected March, got %v", newDate.Month())
	}
}

func TestDateAddYears(t *testing.T) {
	date := NewDate(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC))
	newDate := date.AddYears(1)
	if newDate.Year() != 2022 {
		t.Errorf("Expected 2022, got %d", newDate.Year())
	}
}

func TestDateGetters(t *testing.T) {
	date := NewDate(time.Date(2021, 3, 15, 14, 30, 45, 0, time.UTC))
	
	if date.Year() != 2021 {
		t.Errorf("Expected year 2021, got %d", date.Year())
	}
	if date.Month() != time.March {
		t.Errorf("Expected March, got %v", date.Month())
	}
	if date.Day() != 15 {
		t.Errorf("Expected day 15, got %d", date.Day())
	}
	if date.Hour() != 14 {
		t.Errorf("Expected hour 14, got %d", date.Hour())
	}
	if date.Minute() != 30 {
		t.Errorf("Expected minute 30, got %d", date.Minute())
	}
	if date.Second() != 45 {
		t.Errorf("Expected second 45, got %d", date.Second())
	}
}
