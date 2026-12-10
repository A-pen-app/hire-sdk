package models

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	feedmodel "github.com/A-pen-app/feed-sdk/model"
)

// MessageType describes the type of message
type MessageType int

const (
	MsgEmpty MessageType = iota
	MsgText
	MsgImage
	MsgForm
	MsgMeetup
	MsgFile
	MsgPost
	MsgBusinessCard
	MsgResume
)

func (t MessageType) String() string {
	switch t {
	case MsgText:
		return "text"
	case MsgImage:
		return "image"
	case MsgForm:
		return "form"
	case MsgMeetup:
		return "meetup"
	case MsgFile:
		return "file"
	case MsgPost:
		return "post"
	case MsgBusinessCard:
		return "business_card"
	case MsgResume:
		return "resume"
	default:
		return "unknown"
	}
}

// These status types (MessageStatus / ChatAnnotation / AccessStatus, and
// ResumeStatus in resume.go) store ints but marshal to strings — exposed fields
// need swaggertype:"string" and enums, or the generated docs say integer.
type MessageStatus int

const (
	Unsent MessageStatus = 1 << iota
	DeletedBySender
	DeletedByReceiver
)
const (
	Normal      MessageStatus = 0
	Unavailable               = Unsent | DeletedBySender | DeletedByReceiver
)

func (s MessageStatus) String() string {
	switch s {
	case Normal:
		return "NORMAL"
	case Unsent:
		return "UNSENT"
	case DeletedBySender, DeletedByReceiver:
		return "DELETED"
	case Unavailable:
		return "UNAVAILABLE"
	default:
		return ""
	}
}

func (s MessageStatus) HasOneOf(flag MessageStatus) bool {
	return s&flag != 0
}

func (s MessageStatus) MarshalJSON() ([]byte, error) {
	if s < Normal || s > Unavailable {
		return nil, errors.New("wrong parameters")
	}
	str := ""
	switch s {
	case Normal:
		str = "NORMAL"
	case Unsent:
		str = "UNSENT"
	case DeletedBySender, DeletedByReceiver:
		str = "DELETED"
	case Unavailable:
		str = "UNAVAILABLE"
	}
	return json.Marshal(str)
}

type ChatControlFlag int

const (
	NeverGotMessages ChatControlFlag = 1 << iota
	BlockedByUser
	HidByAdmin
)
const Pass ChatControlFlag = 0

func (f ChatControlFlag) HasOneOf(flag ChatControlFlag) bool {
	return f&flag != 0
}

// Message describes message structure
type Message struct {
	// common fields
	ID        string        `json:"message_id" db:"id" example:"uuid"`
	ChatID    string        `json:"chat_id" db:"chat_id" example:"uuid"`
	CreatedAt time.Time     `json:"created_at" db:"created_at" example:"2023-10-01T04:00:00Z"`
	Status    MessageStatus `json:"status" db:"status" swaggertype:"string" enums:"NORMAL,UNSENT,DELETED,UNAVAILABLE" example:"NORMAL"`
	IsMine    *bool         `json:"is_mine,omitempty" db:"-"`
	// 0: 不使用
	// 1: 文字訊息
	// 2: 圖片訊息
	// 3: 問卷
	// 4: 活動
	// 5: 檔案
	// 6: 文章
	Type     MessageType  `json:"type" db:"type" example:"1"`
	SenderID string       `json:"-" db:"sender_id"`
	Sender   *DisplayUser `json:"sender,omitempty" db:"-"`

	// ReplyTo exists only if ReplyToMessageID not null
	ReplyToMessageID *string  `json:"-" db:"reply_to_message_id" example:"uuid"`
	ReplyTo          *Message `json:"reply_to,omitempty" db:"-"`

	// Type=MsgText
	Body *string `json:"body,omitempty" db:"body" example:"test message"`

	// Type=MsgImage
	MediaIDs []string `json:"-" db:"media_ids"`
	Medias   []*Media `json:"medias,omitempty" db:"-"`

	// output-only fields, injected from other table
	// for Type=MsgForm, it stands for form_id
	// for Type=MsgMeetup, it stands for meetup_id
	RefID *string `json:"reference_id,omitempty" db:"reference_id" example:"ce465117-1c0a-4746-8500-e4fb2c960f70"`

	// Type=MsgForm, MsgMeetup
	Title     *string `json:"title,omitempty" db:"-" example:"問卷標題"`
	BannerURL *string `json:"banner_url,omitempty" db:"-" example:"https://www.google.com.tw/images/branding/googlelogo/2x/googlelogo_color_272x92dp.png"`

	// Type=MsgMeetup
	StartAt *time.Time `json:"start_at,omitempty" db:"-" example:"2024-10-01T04:00:00Z"`
	Fee     *Money     `json:"fee,omitempty" db:"-"`
	Tags    []string   `json:"tags,omitempty" db:"-" example:"mission,reward"`

	// Type=MsgForm
	Desc        *string       `json:"description,omitempty" db:"-" example:"問卷描述"`
	EndAt       *time.Time    `json:"end_at,omitempty" db:"-" example:"2024-10-01T04:00:00Z"`
	Reward      *Money        `json:"reward,omitempty" db:"-"`
	SubmittedAt *time.Time    `json:"submitted_at,omitempty" db:"-" example:"2024-09-01T04:00:00Z"`
	Audience    *AudienceForm `json:"audience,omitempty" db:"-" `

	Link *string `json:"link,omitempty" db:"-" example:"apen://mp_chats/{chat_id} or https://www.google.com.tw/"`

	// Type=MsgBusinessCard
	BusinessCard *BusinessCardContent `json:"business_card,omitempty" db:"-"`

	// Type=MsgResume
	Resume *ResumeContent `json:"resume,omitempty" db:"-"`
}

type ChatAnnotation int

const (
	None ChatAnnotation = iota
	Todo
	Done
	Deleted
)

func (s ChatAnnotation) MarshalJSON() ([]byte, error) {
	if s < None || s > Deleted {
		return nil, errors.New("wrong parameters")
	}
	str := ""
	switch s {
	case None:
		str = "NONE"
	case Todo:
		str = "TODO"
	case Done:
		str = "DONE"
	case Deleted:
		str = "DELETED"
	}
	return json.Marshal(str)
}

type AccessStatus int

const (
	AccessStatusLocked   AccessStatus = iota // 0
	AccessStatusUnlocked                     // 1
)

func (a AccessStatus) MarshalJSON() ([]byte, error) {
	str := ""
	switch a {
	case AccessStatusLocked:
		str = "LOCKED"
	case AccessStatusUnlocked:
		str = "UNLOCKED"
	}
	return json.Marshal(str)
}

type ChatRoom struct {
	//chat_thread
	ChatID      string          `json:"chat_id" db:"chat_id"`
	SenderID    string          `json:"sender_id" db:"sender_id"`
	ReceiverID  string          `json:"-" db:"receiver_id"`
	Receiver    *DisplayUser    `json:"receiver" db:"-" extensions:"x-nullable"`
	UnreadCount int64           `json:"unread_count" db:"unread_count"`
	LastSeenAt  *time.Time      `json:"last_seen_at" db:"last_seen_at" example:"2023-10-01T04:00:00Z" extensions:"x-nullable"`
	Status      ChatAnnotation  `json:"status" db:"status" swaggertype:"string" enums:"NONE,TODO,DONE,DELETED" example:"NONE"`
	ControlFlag ChatControlFlag `json:"-" db:"control_flag"`
	IsPinned    bool            `json:"is_pinned" db:"is_pinned"`
	// 這一側自己取的名稱，對方看不到。nil 表示沒設過，是否退回 Receiver.Name 由呼叫端決定。
	Name *string `json:"name" db:"name" extensions:"x-nullable"`

	// HiddenAt is when this side archived the room (封存): nil means never. The room
	// stops being listed until the room's own updated_at passes it, which is what a
	// new message does — see IsChatHidden and docs/chat_visibility.md. Per-user, so
	// archiving never affects the other participant, and never exposed to the client:
	// the room simply stops appearing.
	HiddenAt *time.Time `json:"-" db:"hidden_at"`

	// ClearedAt is this side's delete cutoff (刪除對話): only messages created after
	// it are visible to them, while the other participant keeps every one. nil means
	// never deleted. Never reset — deleting again only moves it forward.
	ClearedAt *time.Time `json:"-" db:"cleared_at"`

	//chat
	AppID                  string                `json:"-" db:"app_id"`
	CreatedAt              time.Time             `json:"created_at" db:"created_at" example:"2023-10-01T04:00:00Z"`
	UpdatedAt              time.Time             `json:"-" db:"updated_at"`
	LastMessageID          *string               `json:"-" db:"last_message_id"`
	LastMessage            *Message              `json:"last_message" db:"-" extensions:"x-nullable"`
	PostID                 *string               `json:"post_id" db:"post_id" extensions:"x-nullable"`
	BusinessCardSnapshotID *string               `json:"-" db:"business_card_snapshot_id"`
	Role                   Role                  `json:"role" db:"-"`
	HireStatus             *HireStatus           `json:"hire_status" db:"-" default:"INACTIVE" example:"INACTIVE" extensions:"x-nullable"`
	AccessStatus           AccessStatus          `json:"access_status" db:"access_status" swaggertype:"string" enums:"LOCKED,UNLOCKED" example:"LOCKED"`
	ResumeSnapshot         *ChatResumeSnapshot   `json:"resume_snapshot" db:"-" extensions:"x-nullable"`
	BusinessCardSnapshot   *BusinessCardSnapshot `json:"business_card_snapshot" db:"-" extensions:"x-nullable"`
	HireContact            *HireContact          `json:"hire_contact" db:"hire_contact" extensions:"x-nullable"`
}

func (p ChatRoom) Feedtype() feedmodel.FeedType {
	return feedmodel.TypeChat
}

func (p ChatRoom) Score() float64 {
	return 0.
}

func (p ChatRoom) GetID() string {
	return p.ChatID
}

type ChatResumeSnapshot struct {
	ID      string         `json:"id"`
	Content *ResumeContent `json:"content" extensions:"x-nullable"`
	IsRead  bool           `json:"is_read"`
	Status  ResumeStatus   `json:"status" swaggertype:"string" enums:"LOCKED,UNLOCKED" example:"LOCKED"`
}

type HireStatus string

const (
	HireStatusInactive HireStatus = "INACTIVE"
	HireStatusActive   HireStatus = "ACTIVE"
	HireStatusDeleted  HireStatus = "DELETED"
)

type Role int

const (
	RoleOfficial  Role = iota // 0: 官方
	RoleRecruiter             // 1: 徵才方
	RoleJobSeeker             // 2: 求職方
)

type DisplayUser struct {
	ID          string  `json:"user_id"`
	Name        string  `json:"name"`
	Picture     string  `json:"picture"`
	Gender      string  `json:"gender"`
	Character   *string `json:"character" extensions:"x-nullable"`
	IsAnonymous bool    `json:"is_anonymous"`
	PushToken   *string `json:"-"`
	// Name and picture are not masked, so this is the only sign they are gone.
	DeletedAt *time.Time `json:"deleted_at" example:"2026-08-20T03:12:44Z" extensions:"x-nullable"`
}

type Money struct {
	Currency string `json:"currency"`
	Quantity string `json:"quantity"`
}

type AudienceForm struct {
	Departments  []string `json:"departments,omitempty"`
	Positions    []string `json:"positions,omitempty"`
	MaxSeniority *int     `json:"max_seniority,omitempty"`
	MinSeniority *int     `json:"min_seniority,omitempty"`
}

type GetOption struct {
	Status         ChatAnnotation
	UnreadOnly     bool
	IsOfficialRole bool
	PostID         *string
	Keyword        *string
	// AwaitingReply also counts rooms nobody has spoken in yet.
	AwaitingReply bool
	// ExcludeCounterparts drops the rooms whose other side is one of these users.
	ExcludeCounterparts []string
	// ExcludeOwnApplications drops the rooms the viewer applied through.
	ExcludeOwnApplications bool
}
type GetOptionFunc func(*GetOption) error

func ByStatus(status ChatAnnotation, unreadOnly bool) GetOptionFunc {
	return func(opt *GetOption) error {
		switch status {
		case Todo, Done:
			opt.Status = status
		case None:
			opt.UnreadOnly = unreadOnly
		default:
			return errors.New("action not allowed")
		}
		return nil
	}
}

func IsOfficialRole() GetOptionFunc {
	return func(opt *GetOption) error {
		opt.IsOfficialRole = true
		return nil
	}
}

// 帶 Chat 是為了跟 resume.go 的 ByPostID 區分，同 package 不能重名。
func ByChatPostID(postID string) GetOptionFunc {
	return func(opt *GetOption) error {
		opt.PostID = &postID
		return nil
	}
}

// 比履歷姓名、名片姓名與自訂名稱，命中任一即可。空白丟掉，不然清空搜尋框會
// 變成符合全部。
func ByKeyword(keyword string) GetOptionFunc {
	return func(opt *GetOption) error {
		if trimmed := strings.TrimSpace(keyword); trimmed != "" {
			opt.Keyword = &trimmed
		}
		return nil
	}
}

// RecruitingRooms keeps only what the viewer recruits in: it drops the rooms
// with the app's official accounts, which every list open recreates, and the
// rooms the viewer applied through. Each app has its own official accounts, so
// the caller names them. Opt in per call — a user can be both a recruiter and
// a job seeker.
func RecruitingRooms(officialIDs []string) GetOptionFunc {
	return func(opt *GetOption) error {
		opt.ExcludeCounterparts = officialIDs
		opt.ExcludeOwnApplications = true
		return nil
	}
}

// Unread: the room has unread messages, or nobody has replied in it yet.
func Unread() GetOptionFunc {
	return func(opt *GetOption) error {
		opt.UnreadOnly = true
		opt.AwaitingReply = true
		return nil
	}
}

type SendOption struct {
	Type             MessageType
	Body             *string
	MediaIDs         []string
	ReplyToMessageID *string
}
type SendOptionFunc func(*SendOption) error

func WithText(body string) SendOptionFunc {
	return func(opt *SendOption) error {
		if opt.Type != MsgEmpty {
			return errors.New("wrong parameters")
		}
		opt.Type = MsgText
		opt.Body = &body
		return nil
	}
}

func WithMedia(mediaIDs []string) SendOptionFunc {
	return func(opt *SendOption) error {
		if opt.Type != MsgEmpty {
			return errors.New("wrong parameters")
		}
		opt.Type = MsgImage
		opt.MediaIDs = mediaIDs
		return nil
	}
}

func WithFile(fileIDs []string) SendOptionFunc {
	return func(opt *SendOption) error {
		if opt.Type != MsgEmpty {
			return errors.New("wrong parameters")
		}
		opt.Type = MsgFile
		opt.MediaIDs = fileIDs
		return nil
	}
}

func ReplyTo(replyToMessageID string) SendOptionFunc {
	return func(opt *SendOption) error {
		opt.ReplyToMessageID = &replyToMessageID
		return nil
	}
}

type BusinessCardChat struct {
	ChatID     string `db:"chat_id"`
	PostID     string `db:"post_id"`
	SnapshotID string `db:"snapshot_id"`
	UserID     string `db:"-"` // job seeker, populated by service layer
}

type BusinessCardChatInfo struct {
	SnapshotID string
	// PostID is nil for a room opened without a post.
	PostID *string
}

type FirstMessageOption struct {
	ChatID           string
	ExcludedSenderID *string
}

type GetChatIDOption struct {
	RecruiterContact *HireContact
	JobSeekerContact *HireContact
	AccessStatus     *AccessStatus
}
type GetChatIDOptionFunc func(*GetChatIDOption)

func WithChatRecruiterContact(contact *HireContact) GetChatIDOptionFunc {
	return func(opt *GetChatIDOption) {
		opt.RecruiterContact = contact
	}
}

func WithChatJobSeekerContact(contact *HireContact) GetChatIDOptionFunc {
	return func(opt *GetChatIDOption) {
		opt.JobSeekerContact = contact
	}
}

func WithChatAccessStatus(status AccessStatus) GetChatIDOptionFunc {
	return func(opt *GetChatIDOption) {
		opt.AccessStatus = &status
	}
}

type NewChatOption struct {
	Resume           *ResumeContent
	Card             *BusinessCardContent
	RecruiterContact *HireContact
	JobSeekerContact *HireContact
	AccessStatus     *AccessStatus
}
type NewChatOptionFunc func(*NewChatOption) error

func WithResume(resume *ResumeContent) NewChatOptionFunc {
	return func(opt *NewChatOption) error {
		opt.Resume = resume
		return nil
	}
}

func WithAccessStatus(status AccessStatus) NewChatOptionFunc {
	return func(opt *NewChatOption) error {
		opt.AccessStatus = &status
		return nil
	}
}

func WithCard(card *BusinessCardContent) NewChatOptionFunc {
	return func(opt *NewChatOption) error {
		opt.Card = card
		return nil
	}
}

func WithRecruiterContact(contact *HireContact) NewChatOptionFunc {
	return func(opt *NewChatOption) error {
		opt.RecruiterContact = contact
		return nil
	}
}

func WithJobSeekerContact(contact *HireContact) NewChatOptionFunc {
	return func(opt *NewChatOption) error {
		opt.JobSeekerContact = contact
		return nil
	}
}
