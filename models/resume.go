package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type ResumeContent struct {
	// common
	RealName           *string             `json:"real_name" extensions:"x-nullable"`
	Email              *string             `json:"email" extensions:"x-nullable"`
	PhoneNumber        *string             `json:"phone_number" extensions:"x-nullable"`
	PreferredLocations []string            `json:"preferred_locations" extensions:"x-nullable"`
	ExpectedSalary     *string             `json:"expected_salary" extensions:"x-nullable"`
	CollaborationTypes []CollaborationType `json:"collaboration_types" extensions:"x-nullable"`
	AvailableStartDate *string             `json:"available_start_date" extensions:"x-nullable"`
	SpecialRequirement *string             `json:"special_requirement" extensions:"x-nullable"`
	ContactTimes       []ContactTime       `json:"contact_times" extensions:"x-nullable"`
	Gender             *string             `json:"gender,omitempty"`
	// for doctor
	Position        *string  `json:"position,omitempty"`
	Departments     []string `json:"departments,omitempty"`
	CustomSpecialty *string  `json:"custom_specialty,omitempty"`
	Expertise       *string  `json:"expertise,omitempty"`

	// for doctor and pharmacist
	AlmaMater        *AlmaMater `json:"alma_mater,omitempty"`
	YearOfGraduation *string    `json:"year_of_graduation,omitempty"`

	// for pharmacist and nurse
	CurrentOrganization *string `json:"current_organization,omitempty"`
	CurrentJobTitle     *string `json:"current_job_title,omitempty"`

	// for nurse
	BirthYear          *string             `json:"birth_year,omitempty"`
	Certificate        *string             `json:"certificate,omitempty"`
	HospitalExperience *HospitalExperience `json:"hospital_experience,omitempty"`
}

type HospitalExperience struct {
	Department       *string              `json:"department,omitempty"`
	YearOfExperience YearOfExperienceType `json:"year_of_experience"`
}

// YearOfExperienceType is the legacy 12-step tenure ordinal used by the
// resume's HospitalExperience (and apen's social_business_card rows).
//
// The iota order below must NEVER change: existing DB rows store these
// ordinals, so reordering silently shifts every stored tenure.
type YearOfExperienceType int

const (
	YearOfExperienceNone YearOfExperienceType = iota
	YearOfExperienceLessThanOne
	YearOfExperienceOneToTwo
	YearOfExperienceTwoToThree
	YearOfExperienceThreeToFour
	YearOfExperienceFourToFive
	YearOfExperienceFiveToSix
	YearOfExperienceSixToSeven
	YearOfExperienceSevenToEight
	YearOfExperienceEightToNine
	YearOfExperienceNineToTen
	YearOfExperienceMoreThanTen
)

func (y YearOfExperienceType) Chinese() string {
	switch y {
	case YearOfExperienceNone:
		return "無經驗"
	case YearOfExperienceLessThanOne:
		return "1年以下"
	case YearOfExperienceOneToTwo:
		return "1年 ~ 2年"
	case YearOfExperienceTwoToThree:
		return "2年 ~ 3年"
	case YearOfExperienceThreeToFour:
		return "3年 ~ 4年"
	case YearOfExperienceFourToFive:
		return "4年 ~ 5年"
	case YearOfExperienceFiveToSix:
		return "5年 ~ 6年"
	case YearOfExperienceSixToSeven:
		return "6年 ~ 7年"
	case YearOfExperienceSevenToEight:
		return "7年 ~ 8年"
	case YearOfExperienceEightToNine:
		return "8年 ~ 9年"
	case YearOfExperienceNineToTen:
		return "9年 ~ 10年"
	case YearOfExperienceMoreThanTen:
		return "10年以上"
	}
	return ""
}

// ValidateYearOfExperience reports whether y is one of the defined ordinals.
func ValidateYearOfExperience(y YearOfExperienceType) bool {
	return y >= YearOfExperienceNone && y <= YearOfExperienceMoreThanTen
}

type ContactTime struct {
	DayOfWeek string `json:"day_of_week" example:"星期一"`
	StartTime string `json:"start_time" example:"09:00"`
	EndTime   string `json:"end_time" example:"18:00"`
}

type AlmaMater struct {
	Key         string  `json:"key"`
	CustomValue *string `json:"custom_value" extensions:"x-nullable"`
}

type CollaborationType int

const (
	CollaborationType_FullTime          CollaborationType = iota // 全職
	CollaborationType_PartTime                                   // 兼職
	CollaborationType_Attending                                  // 掛牌
	CollaborationType_Lecturer                                   // 講座講師
	CollaborationType_Prescription                               // 業配
	CollaborationType_Endorsement                                // 代言
	CollaborationType_Telemedicine                               // 遠距醫療
	CollaborationType_MarketResearch                             // 市調訪談
	CollaborationType_AcademicEditing                            // 學術編輯
	CollaborationType_ProductExperience                          // 產品體驗
)

func (c CollaborationType) Chinese() string {
	switch c {
	case CollaborationType_FullTime:
		return "全職"
	case CollaborationType_PartTime:
		return "兼職"
	case CollaborationType_Attending:
		return "掛牌"
	case CollaborationType_Lecturer:
		return "講座講師"
	case CollaborationType_Prescription:
		return "業配"
	case CollaborationType_Endorsement:
		return "代言"
	case CollaborationType_Telemedicine:
		return "遠距醫療"
	case CollaborationType_MarketResearch:
		return "市調訪談"
	case CollaborationType_AcademicEditing:
		return "學術編輯"
	case CollaborationType_ProductExperience:
		return "產品體驗"
	}
	return ""
}

type Resume struct {
	ID        string         `json:"-" db:"id"`
	AppID     string         `json:"-" db:"app_id"`
	UserID    string         `json:"-" db:"user_id"`
	Content   *ResumeContent `json:"content" db:"content"`
	CreatedAt time.Time      `json:"-" db:"created_at"`
	UpdatedAt time.Time      `json:"-" db:"updated_at"`
}

type ResumeSnapshot struct {
	ID        string         `json:"id" db:"id"`
	ResumeID  string         `json:"-" db:"resume_id"`
	Content   *ResumeContent `json:"content" db:"content" extensions:"x-nullable"`
	CreatedAt time.Time      `json:"-" db:"created_at"`
}

type ResumeRelation struct {
	ID         string       `json:"-" db:"id"`
	AppID      string       `json:"-" db:"app_id"`
	UserID     string       `json:"-" db:"user_id"`
	SnapshotID string       `json:"-" db:"snapshot_id"`
	PostID     string       `json:"-" db:"post_id"`
	ChatID     string       `json:"-" db:"chat_id"`
	IsRead     bool         `json:"-" db:"is_read"`
	CreatedAt  time.Time    `json:"-" db:"created_at"`
	UpdatedAt  time.Time    `json:"-" db:"updated_at"`
	Status     ResumeStatus `json:"-" db:"status"`
}

// Stores an int, marshals to a string — exposed fields need the swagger tags
// (see MessageStatus in chat.go).
type ResumeStatus int

const (
	ResumeStatusLocked ResumeStatus = iota
	ResumeStatusUnlocked
)

func (u ResumeStatus) MarshalJSON() ([]byte, error) {
	str := ""
	switch u {
	case ResumeStatusLocked:
		str = "LOCKED"
	case ResumeStatusUnlocked:
		str = "UNLOCKED"
	}
	return json.Marshal(str)
}

// Value implements the driver.Valuer interface for inserting as jsonb
func (r ResumeContent) Value() (driver.Value, error) {
	return json.Marshal(r)
}

// Scan implements the sql.Scanner interface for reading jsonb
func (r *ResumeContent) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(b, r)
}

type GetRelationOption struct {
	ChatID     *string
	SnapshotID *string
	UserID     *string
	PostID     *string
}
type GetRelationOptionFunc func(*GetRelationOption) error

func ByChat(chatID string) GetRelationOptionFunc {
	return func(opt *GetRelationOption) error {
		opt.ChatID = &chatID
		return nil
	}
}

func BySnapshot(snapshotID string) GetRelationOptionFunc {
	return func(opt *GetRelationOption) error {
		opt.SnapshotID = &snapshotID
		return nil
	}
}

func ByUserID(userID string) GetRelationOptionFunc {
	return func(opt *GetRelationOption) error {
		opt.UserID = &userID
		return nil
	}
}

func ByPostID(postID string) GetRelationOptionFunc {
	return func(opt *GetRelationOption) error {
		opt.PostID = &postID
		return nil
	}
}

type ListRelationOption struct {
	After      *time.Time
	ChatIDs    []string
	PostIDs    []string
	Offset     int
	Count      int
	RealName   *string
	UnreadOnly bool
}
type ListRelationOptionFunc func(*ListRelationOption) error

func ByAfter(after time.Time) ListRelationOptionFunc {
	return func(opt *ListRelationOption) error {
		opt.After = &after
		return nil
	}
}

func ByChatIDs(chatIDs []string) ListRelationOptionFunc {
	return func(opt *ListRelationOption) error {
		opt.ChatIDs = chatIDs
		return nil
	}
}

func ByPostIDs(postIDs []string) ListRelationOptionFunc {
	return func(opt *ListRelationOption) error {
		opt.PostIDs = postIDs
		return nil
	}
}

// 只比履歷的 real_name——這份清單的來源是 resume_relation，沒投履歷的人不在裡面。
func ByResumeRealName(name string) ListRelationOptionFunc {
	return func(opt *ListRelationOption) error {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			opt.RealName = &trimmed
		}
		return nil
	}
}

func UnreadOnly() ListRelationOptionFunc {
	return func(opt *ListRelationOption) error {
		opt.UnreadOnly = true
		return nil
	}
}

// Paginate takes count relations starting offset rows into the newest-first
// order. Ordering rides along: a LIMIT without one is arbitrary. A negative
// offset is clamped here rather than at the query, which Postgres rejects.
func Paginate(offset, count int) ListRelationOptionFunc {
	return func(opt *ListRelationOption) error {
		if offset < 0 {
			offset = 0
		}
		opt.Offset = offset
		opt.Count = count
		return nil
	}
}
