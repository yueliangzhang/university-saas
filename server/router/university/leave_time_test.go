package university

import (
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestLeaveTimeForMySQLWrite(t *testing.T) {
	dialector := mysql.New(mysql.Config{
		DSN:                       "gorm@tcp(127.0.0.1:3306)/gorm?parseTime=true&loc=Asia%2FShanghai",
		SkipInitializeWithVersion: true,
	})
	db, err := gorm.Open(dialector, &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"2026-11-30 16:45:00", "2026-11-30 16:47:00"} {
		value, err := leaveTime(text)
		if err != nil {
			t.Fatal(err)
		}
		// Match the driver's serialization, which calls value.In(connectionLocation).
		bound := leaveTimeForWrite(db, value)
		if got := bound.In(location).Format(time.DateTime); got != text {
			t.Fatalf("MySQL would store %s, want %s", got, text)
		}
	}
}
