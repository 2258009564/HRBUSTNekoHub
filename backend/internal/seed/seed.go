package seed

import (
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/model"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type majorSeed struct {
	SortOrder int
	College   string
	Code      string
	Name      string
}

// majors2025 mirrors BetterHRBUST's 70 official HRBUST undergraduate majors plus a general courses bucket.
var majors2025 = []majorSeed{
	{0, "公共基础与通识", "GENERAL", "公共基础课 / 通识课程"},
	{1, "机械动力工程学院", "080202", "机械设计制造及其自动化"},
	{2, "机械动力工程学院", "080204", "机械电子工程"},
	{3, "机械动力工程学院", "080205", "工业设计"},
	{4, "机械动力工程学院", "080207", "车辆工程"},
	{5, "机械动力工程学院", "080501", "能源与动力工程"},
	{6, "机械动力工程学院", "080218T", "智能交互设计"},
	{7, "机械动力工程学院", "080213T", "智能制造工程（荣成学院）"},
	{8, "机械动力工程学院", "080203", "材料成型及控制工程"},
	{9, "材料科学与工程学院", "080402", "材料物理"},
	{10, "材料科学与工程学院", "080403", "材料化学"},
	{11, "材料科学与工程学院", "080405", "金属材料工程"},
	{12, "材料科学与工程学院", "080406", "无机非金属材料工程"},
	{13, "材料科学与工程学院", "080407", "高分子材料与工程"},
	{14, "材料科学与工程学院", "080414T", "新能源材料与器件"},
	{15, "材料科学与工程学院", "081301", "化学工程与工艺"},
	{16, "材料科学与工程学院", "081302", "制药工程"},
	{17, "材料科学与工程学院", "082502", "环境工程"},
	{18, "材料科学与工程学院", "080418T", "光电信息材料与器件"},
	{19, "材料科学与工程学院", "082701", "食品科学与工程（荣成学院）"},
	{20, "材料科学与工程学院", "080504T", "储能科学与工程"},
	{21, "电气与电子工程学院", "080601", "电气工程及其自动化"},
	{22, "电气与电子工程学院", "080702", "电子科学与技术"},
	{23, "电气与电子工程学院", "080604T", "电气工程与智能控制（荣成学院）"},
	{24, "电气与电子工程学院", "080717T", "人工智能"},
	{25, "自动化学院", "080801", "自动化"},
	{26, "自动化学院", "080803T", "机器人工程"},
	{27, "自动化学院", "080710T", "集成电路设计与集成系统"},
	{28, "计算机科学与技术学院", "080901", "计算机科学与技术"},
	{29, "计算机科学与技术学院", "080902", "软件工程"},
	{30, "计算机科学与技术学院", "080903", "网络工程"},
	{31, "计算机科学与技术学院", "080905", "物联网工程"},
	{32, "计算机科学与技术学院", "080910T", "数据科学与大数据技术"},
	{33, "计算机科学与技术学院", "080911TK", "网络空间安全"},
	{34, "测控技术与通信工程学院", "080301", "测控技术与仪器"},
	{35, "测控技术与通信工程学院", "080701", "电子信息工程"},
	{36, "测控技术与通信工程学院", "080703", "通信工程"},
	{37, "测控技术与通信工程学院", "080705", "光电信息科学与工程"},
	{38, "测控技术与通信工程学院", "082901", "安全工程"},
	{39, "测控技术与通信工程学院", "080714T", "电子信息科学与技术（荣成学院）"},
	{40, "建筑工程学院", "080102", "工程力学"},
	{41, "建筑工程学院", "081001", "土木工程"},
	{42, "建筑工程学院", "082801", "建筑学"},
	{43, "建筑工程学院", "130310", "动画（荣成学院）"},
	{44, "建筑工程学院", "130502", "视觉传达设计（荣成学院）"},
	{45, "建筑工程学院", "130503", "环境设计（荣成学院）"},
	{46, "建筑工程学院", "130402", "绘画"},
	{47, "建筑工程学院", "130506", "公共艺术"},
	{48, "建筑工程学院", "130508", "数字媒体艺术"},
	{49, "理学院", "070102", "信息与计算科学"},
	{50, "理学院", "070202", "应用物理学"},
	{51, "理学院", "071202", "应用统计学"},
	{52, "经济与管理学院", "120102", "信息管理与信息系统"},
	{53, "经济与管理学院", "120202", "市场营销"},
	{54, "经济与管理学院", "120206", "人力资源管理"},
	{55, "经济与管理学院", "020301K", "金融学"},
	{56, "经济与管理学院", "020401", "国际经济与贸易"},
	{57, "经济与管理学院", "120201K", "工商管理"},
	{58, "经济与管理学院", "120203K", "会计学"},
	{59, "经济与管理学院", "120204", "财务管理（荣成学院）"},
	{60, "经济与管理学院", "120803T", "跨境电子商务（荣成学院）"},
	{61, "经济与管理学院", "120901K", "旅游管理（荣成学院）"},
	{62, "经济与管理学院", "120604T", "供应链管理（荣成学院）"},
	{63, "外国语学院", "050103", "汉语国际教育"},
	{64, "外国语学院", "050201", "英语"},
	{65, "外国语学院", "050202", "俄语"},
	{66, "外国语学院", "050207", "日语"},
	{67, "外国语学院", "050209", "朝鲜语（荣成学院）"},
	{68, "外国语学院", "050262", "商务英语（荣成学院）"},
	{69, "马克思主义学院", "010101", "哲学"},
	{70, "马克思主义学院", "030101K", "法学"},
}

// Run seeds majors, common general courses, initial admin, and configured S3 storage buckets idempotently.
func Run(db *gorm.DB, cfg *config.Config) error {
	if err := seedMajors(db); err != nil {
		return err
	}
	if err := seedGeneralCourses(db); err != nil {
		return err
	}
	if err := seedAdmin(db, cfg); err != nil {
		return err
	}
	if err := seedBuckets(db, cfg); err != nil {
		return err
	}
	return nil
}

type generalCourseSeed struct {
	Grade int
	Name  string
}

var generalCourses2025 = []generalCourseSeed{
	{1, "高等数学 A（上）"},
	{1, "高等数学 A（下）"},
	{1, "高等数学 B（上）"},
	{1, "高等数学 B（下）"},
	{1, "线性代数"},
	{2, "概率论与数理统计"},
	{1, "大学物理（上）"},
	{2, "大学物理（下）"},
	{1, "大学英语（一）"},
	{1, "大学英语（二）"},
	{2, "大学英语（三）"},
	{2, "大学英语（四）"},
	{1, "思想道德与法治"},
	{1, "中国近现代史纲要"},
	{2, "马克思主义基本原理"},
	{2, "毛泽东思想和中国特色社会主义理论体系概论"},
	{3, "习近平新时代中国特色社会主义思想概论"},
	{0, "形势与政策"},
	{1, "大学生心理健康教育"},
	{0, "大学体育"},
	{1, "C语言程序设计"},
}

func seedGeneralCourses(db *gorm.DB) error {
	var general model.Major
	if err := db.Where("code = ?", "GENERAL").First(&general).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	var count int64
	if err := db.Model(&model.Course{}).
		Where("major_id = ? AND is_custom = ?", general.ID, false).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	for _, c := range generalCourses2025 {
		var existing model.Course
		err := db.Where("LOWER(TRIM(name)) = LOWER(TRIM(?))", c.Name).First(&existing).Error
		if err == nil {
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}
		mid := general.ID
		row := model.Course{
			MajorID:    &mid,
			Grade:      c.Grade,
			Name:       c.Name,
			ShareScope: model.CourseShareAll,
			IsCustom:   false,
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedMajors(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Major{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	rows := make([]model.Major, 0, len(majors2025))
	for _, m := range majors2025 {
		rows = append(rows, model.Major{
			College:   m.College,
			Code:      m.Code,
			Name:      m.Name,
			SortOrder: m.SortOrder,
		})
	}
	return db.Create(&rows).Error
}

func seedAdmin(db *gorm.DB, cfg *config.Config) error {
	if cfg.AdminEmail == "" || cfg.AdminPassword == "" {
		return nil
	}
	var existing model.User
	err := db.Where("email = ?", cfg.AdminEmail).First(&existing).Error
	if err == nil {
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now()
	admin := model.User{
		Email:              cfg.AdminEmail,
		PasswordHash:       string(hash),
		Nickname:           cfg.AdminNickname,
		Role:               model.RoleAdmin,
		IsVerified:         true,
		VerifiedAt:         &now,
		VerificationMethod: model.VerificationMethodManual,
	}
	return db.Create(&admin).Error
}

func seedBuckets(db *gorm.DB, cfg *config.Config) error {
	for _, b := range cfg.BucketSeeds {
		if b.ID == "" || b.Endpoint == "" || b.Bucket == "" || b.AccessKeyID == "" || b.SecretAccessKey == "" {
			continue
		}
		enabled := true
		if b.Enabled != nil {
			enabled = *b.Enabled
		}
		row := model.StorageBucket{
			ID:              b.ID,
			Name:            b.Name,
			Endpoint:        b.Endpoint,
			Region:          b.Region,
			Bucket:          b.Bucket,
			AccessKeyID:     b.AccessKeyID,
			SecretAccessKey: b.SecretAccessKey,
			ForcePathStyle:  b.ForcePathStyle,
			QuotaBytes:      b.QuotaBytes,
			Enabled:         enabled,
		}
		// Insert only if ID doesn't exist yet so runtime admin changes aren't overwritten.
		if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}
