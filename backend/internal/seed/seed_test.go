package seed

import (
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/model"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestSeedRunSeedsMajorsAndGeneralCoursesIdempotently(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Course{}, &model.CourseMajor{}, &model.StorageBucket{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	cfg := &config.Config{}
	if err := Run(db, cfg); err != nil {
		t.Fatalf("first Run failed: %v", err)
	}
	if err := Run(db, cfg); err != nil {
		t.Fatalf("second idempotent Run failed: %v", err)
	}

	var majorCount, courseCount int64
	db.Model(&model.Major{}).Count(&majorCount)
	db.Model(&model.Course{}).Count(&courseCount)
	if int(majorCount) != len(majors2025) {
		t.Fatalf("majorCount = %d, want %d", majorCount, len(majors2025))
	}
	if int(courseCount) != len(generalCourses2025) {
		t.Fatalf("courseCount = %d, want %d", courseCount, len(generalCourses2025))
	}

	var nonAll int64
	db.Model(&model.Course{}).Where("share_scope != ?", model.CourseShareAll).Count(&nonAll)
	if nonAll != 0 {
		t.Fatalf("expected all seeded general courses to have share_scope='all', got %d others", nonAll)
	}
}
