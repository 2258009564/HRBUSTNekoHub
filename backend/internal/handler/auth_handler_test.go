package handler

import (
	"hrbust-nekohub/internal/model"
	"testing"
)

func TestValidateNickname(t *testing.T) {
	if got, msg := validateNickname("  理工猫娘  "); msg != "" || got != "理工猫娘" {
		t.Fatalf("unexpected result: got=%q msg=%q", got, msg)
	}
	if _, msg := validateNickname("a"); msg == "" {
		t.Fatal("expected error for too short nickname")
	}
}

func TestUserDTOIncludesAcademicFields(t *testing.T) {
	mid := uint(29)
	u := model.User{
		ID:       7,
		Email:    "stu@hrbust.edu.cn",
		Nickname: "测试同学",
		MajorID:  &mid,
		Major: &model.Major{
			ID:      29,
			College: "计算机科学与技术学院",
			Name:    "软件工程",
		},
		Grade: 2,
		Role:  model.RoleUser,
	}

	dto := userDTO(&u)
	if dto["college"] != "计算机科学与技术学院" {
		t.Fatalf("got college=%v", dto["college"])
	}
	if dto["major_name"] != "软件工程" {
		t.Fatalf("got major_name=%v", dto["major_name"])
	}
	if dto["grade"] != 2 {
		t.Fatalf("got grade=%v", dto["grade"])
	}

	unset := model.User{ID: 8, Email: "a@b.c", Nickname: "未设置", Role: model.RoleUser}
	unsetDTO := userDTO(&unset)
	if unsetDTO["college"] != "" || unsetDTO["major_name"] != "" || unsetDTO["grade"] != 0 {
		t.Fatalf("unexpected unset academic fields: %v", unsetDTO)
	}
}

func TestToMaterialPublicDTOIncludesStatus(t *testing.T) {
	m := model.Material{
		ID:         12,
		Title:      "高数期中",
		MajorID:    1,
		Major:      model.Major{College: "理学院", Name: "信息与计算科学"},
		CourseName: "高等数学",
		Grade:      1,
		FileName:   "exam.pdf",
		FileSize:   1024,
		FileExt:    "pdf",
		UploaderID: 3,
		Uploader:   model.User{Nickname: "Alice"},
		Status:     model.MaterialStatusPending,
	}
	dto := toMaterialPublicDTO(&m)
	if dto.Status != model.MaterialStatusPending {
		t.Fatalf("got status=%q, want %q", dto.Status, model.MaterialStatusPending)
	}
}
