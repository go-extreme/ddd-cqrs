package vo

import (
	"testing"
	"time"
)

func BenchmarkID_NewIDFromString(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewIDFromString("test-id-12345")
	}
}

func BenchmarkID_NewIDFromInt64(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewIDFromInt64(123456789)
	}
}

func BenchmarkID_String(b *testing.B) {
	id, _ := NewIDFromString("test-id-12345")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id.String()
	}
}

func BenchmarkID_Int64(b *testing.B) {
	id, _ := NewIDFromInt64(123456789)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id.Int64()
	}
}

func BenchmarkID_Equals(b *testing.B) {
	id1, _ := NewIDFromString("test-id-12345")
	id2, _ := NewIDFromString("test-id-12345")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id1.Equals(id2)
	}
}

func BenchmarkDate_NewDate(b *testing.B) {
	t := time.Now()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewDate(t)
	}
}

func BenchmarkDate_Now(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Now()
	}
}

func BenchmarkDate_NewDateFromUnix(b *testing.B) {
	timestamp := time.Now().Unix()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewDateFromUnix(timestamp)
	}
}

func BenchmarkDate_NewDateFromISO(b *testing.B) {
	iso := "2024-01-15T10:30:00Z"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewDateFromISO(iso)
	}
}

func BenchmarkDate_DateTime(b *testing.B) {
	date := Now()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		date.DateTime()
	}
}

func BenchmarkDate_Unix(b *testing.B) {
	date := Now()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		date.Unix()
	}
}

func BenchmarkDate_Before(b *testing.B) {
	date1 := Now()
	date2 := Now().Add(time.Hour)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		date1.Before(date2)
	}
}

func BenchmarkDate_After(b *testing.B) {
	date1 := Now()
	date2 := Now().Add(-time.Hour)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		date1.After(date2)
	}
}

func BenchmarkDate_Equal(b *testing.B) {
	date1 := Now()
	date2 := date1
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		date1.Equal(date2)
	}
}
