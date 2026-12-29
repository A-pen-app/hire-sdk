package service

import (
	"context"
	"database/sql"
	"testing"

	"github.com/A-pen-app/hire-sdk/models"
	"github.com/A-pen-app/hire-sdk/store"
)

// Embeds the interface so anything beyond the methods under test panics rather
// than silently passing.
type fakeChatStore struct {
	store.Chat

	rooms []*models.ChatRoom
}

func (f *fakeChatStore) Get(context.Context, string, string, string) (*models.ChatRoom, error) {
	room := *f.rooms[0]
	return &room, nil
}

func (f *fakeChatStore) GetChats(context.Context, string, string, string, int, models.GetOption) ([]*models.ChatRoom, error) {
	rooms := make([]*models.ChatRoom, 0, len(f.rooms))
	for _, r := range f.rooms {
		room := *r
		rooms = append(rooms, &room)
	}
	return rooms, nil
}

func (f *fakeResumeStore) GetRelation(context.Context, ...models.GetRelationOptionFunc) (*models.ResumeRelation, error) {
	if len(f.relations) == 0 {
		return nil, sql.ErrNoRows
	}
	return f.relations[0], nil
}

func lockedRelations() []*models.ResumeRelation {
	return []*models.ResumeRelation{{ID: "r1", UserID: "seeker", Status: models.ResumeStatusLocked}}
}

// A hire room with no application on record, so nobody reads as its job seeker.
func lockedRooms() []*models.ChatRoom {
	postID := "post-1"
	return []*models.ChatRoom{{ChatID: "chat-1", PostID: &postID, AccessStatus: models.AccessStatusLocked}}
}

func resumeListUnlocked(t *testing.T, viewerID string, subs fakeSubs, opts ...Option) bool {
	t.Helper()
	s := NewResume(&fakeResumeStore{relations: lockedRelations()}, fakeAppStore{}, nil, subs, opts...)
	got, err := s.ListRelations(context.Background(), "com.yoku.apen", viewerID, 0, 10)
	if err != nil {
		t.Fatalf("ListRelations: %v", err)
	}
	return got[0].Status == models.ResumeStatusUnlocked
}

func singleResumeUnlocked(t *testing.T, viewerID string, subs fakeSubs, opts ...Option) bool {
	t.Helper()
	s := NewResume(&fakeResumeStore{relations: lockedRelations()}, fakeAppStore{}, nil, subs, opts...)
	got, err := s.GetRelation(context.Background(), "com.yoku.apen", viewerID)
	if err != nil {
		t.Fatalf("GetRelation: %v", err)
	}
	return got.Status == models.ResumeStatusUnlocked
}

func chatRoomUnlocked(t *testing.T, viewerID string, subs fakeSubs, opts ...Option) bool {
	t.Helper()
	s := NewChat(&fakeChatStore{rooms: lockedRooms()}, &fakeResumeStore{}, fakeAppStore{}, nil, subs, nil, opts...)
	got, err := s.Get(context.Background(), "com.yoku.apen", "chat-1", viewerID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return got.AccessStatus == models.AccessStatusUnlocked
}

func chatListUnlocked(t *testing.T, viewerID string, subs fakeSubs, opts ...Option) bool {
	t.Helper()
	s := NewChat(&fakeChatStore{rooms: lockedRooms()}, &fakeResumeStore{}, fakeAppStore{}, nil, subs, nil, opts...)
	got, _, err := s.GetChats(context.Background(), "com.yoku.apen", viewerID, "", 10)
	if err != nil {
		t.Fatalf("GetChats: %v", err)
	}
	return got[0].AccessStatus == models.AccessStatusUnlocked
}

func TestLockExemption(t *testing.T) {
	// The host app names viewers who need no subscription. A stored lock must
	// read as unlocked for them at every site the subscription rule covers, for
	// nobody else, and without taking the rule away from subscribers.
	exemptDoctor := WithLockExemption(func(_ context.Context, viewerID string) bool {
		return viewerID == "doctor"
	})

	sites := []struct {
		name     string
		unlocked func(t *testing.T, viewerID string, subs fakeSubs, opts ...Option) bool
	}{
		{"resume list", resumeListUnlocked},
		{"single resume", singleResumeUnlocked},
		{"chat room", chatRoomUnlocked},
		{"chat list", chatListUnlocked},
	}
	viewers := []struct {
		name       string
		viewerID   string
		subscribed bool
		opts       []Option
		want       bool
	}{
		{"an exempt viewer without a subscription", "doctor", false, []Option{exemptDoctor}, true},
		{"a viewer the host app does not exempt", "vendor", false, []Option{exemptDoctor}, false},
		{"a subscriber the host app does not exempt", "vendor", true, []Option{exemptDoctor}, true},
		{"no exemption configured", "doctor", false, nil, false},
	}

	for _, site := range sites {
		for _, v := range viewers {
			t.Run(site.name+"/"+v.name, func(t *testing.T) {
				got := site.unlocked(t, v.viewerID, fakeSubs{subscribed: v.subscribed}, v.opts...)
				if got != v.want {
					t.Errorf("unlocked = %v, want %v", got, v.want)
				}
			})
		}
	}
}
