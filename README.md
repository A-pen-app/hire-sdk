# hire-sdk

A Go SDK for managing hiring-related functionalities including resumes, chat communications, user agreements, and subscriptions.

## Installation

```bash
go get github.com/A-pen-app/hire-sdk
```

## Features

- **Resume Management**: Create, update, and retrieve user resumes with support for doctors, pharmacists, and nurses
- **Business Card**: Lightweight profile card for chat-first flow, supporting doctors, pharmacists, and nurses
- **Chat System**: Real-time messaging between recruiters and job seekers with support for text, images, files, forms, meetups, business cards, and resumes
- **Access Control**: Chat room access status (LOCKED/UNLOCKED) based on subscription and one-time ticket
- **User Agreements**: Manage user consent and agreement versions
- **Subscription Management**: Handle user subscription status and expiration

> **Working on chat?** Read [docs/chat_visibility.md](docs/chat_visibility.md) first. It
> defines the archive / delete visibility rules shared by all three chat implementations
> (`hire-sdk`, `megaphone`, `{apen,nurse,phar}-api`), documents the known gaps in this
> SDK's chat code, and describes the tag-and-bump release flow this repo requires.

## Core Modules

### Resume Service

Manage user resumes with profession-specific fields:

```go
type Resume interface {
    // Update resume content
    Patch(ctx context.Context, bundleID, userID string, resume *models.ResumeContent) error

    // Get user's resume
    Get(ctx context.Context, bundleID, userID string) (*models.Resume, error)

    // Get all post IDs that user has applied to
    GetUserAppliedPostIDs(ctx context.Context, bundleID, userID string) ([]string, error)

    // Get resume snapshot by ID
    GetSnapshot(ctx context.Context, snapshotID string) (*models.ResumeSnapshot, error)

    // Get employer response time medians by post
    GetResponseMediansByPost(ctx context.Context, bundleID string, after time.Time) (map[string]float64, error)
}
```

**Resume Content** supports multiple professions:
- Common fields: name, email, phone, preferred locations, expected salary, collaboration types
- Doctor-specific: position, departments, specialty, expertise, alma mater
- Pharmacist-specific: current organization, job title, alma mater, graduation year
- Nurse-specific: birth year, certificate, hospital experience

### Business Card Service

Manage lightweight business cards for chat-first flow:

```go
type BusinessCardService interface {
    // Get user's business card content
    Get(ctx context.Context, bundleID, userID string) (*models.BusinessCardContent, error)

    // Batch Get, keyed by user ID; users without a card are absent
    List(ctx context.Context, bundleID string, userIDs []string) (map[string]*models.BusinessCardContent, error)

    // Create or update business card
    Update(ctx context.Context, bundleID, userID string, card *models.BusinessCardContent) (*models.BusinessCardContent, error)
}
```

**Business Card Content** supports multiple professions:
- Common: real name
- Doctor: position, departments
- Pharmacist/Nurse: current organization, current job title

**Batch Card Lookup** (one query per page; no resume fallback, unlike `Get`):
```go
cards, err := cardSvc.List(ctx, bundleID, userIDs) // map[userID]*BusinessCardContent
```

### Chat Service

Comprehensive chat system for recruiter-job seeker communication:

```go
type Chat interface {
    // Create new chat room with options (resume, business card, contact, access status)
    New(ctx context.Context, bundleID, senderID, receiverID string, postID *string,
        options ...models.NewChatOptionFunc) (string, error)

    // Get chat room details (includes access_status, resume_snapshot, business_card_snapshot)
    Get(ctx context.Context, bundleID, chatID, userID string) (*models.ChatRoom, error)

    // List user's chat rooms with pagination
    GetChats(ctx context.Context, bundleID, userID string, next string, count int,
        options ...models.GetOptionFunc) ([]*models.ChatRoom, string, error)

    // Get messages in a chat with pagination
    GetChatMessages(ctx context.Context, bundleID, userID, chatID string, next string, count int)
        ([]*models.Message, string, error)

    // Fetch new messages after a specific message
    FetchNewMessages(ctx context.Context, bundleID, userID, chatID string, lastMessageID string)
        ([]*models.Message, error)

    // Send message with various types
    SendMessage(ctx context.Context, bundleID, userID, chatID string,
        options ...models.SendOptionFunc) (*models.Message, error)

    // Unsend a message
    UnsendMessage(ctx context.Context, bundleID, userID, messageID string) error
}
```

**New Chat Options**:
```go
// With resume (full application)
models.WithResume(resume)

// With business card (chat-first)
models.WithCard(card)

// With hire contact info
models.WithContact(contact)

// With access status (based on subscription)
models.WithAccessStatus(models.AccessStatusUnlocked)
```

**Supported Message Types**:
- Text messages
- Images
- Files
- Forms (surveys/questionnaires)
- Meetups (scheduled events)
- Post references
- Business cards (type 7)
- Resumes (type 8)

**Chat Filtering Options**:
```go
// Filter by status (TODO, DONE, NONE)
models.ByStatus(models.Todo, false)

// Filter official role chats
models.IsOfficialRole()

// Filter to one recruit post
models.ByChatPostID(postID)

// Only the rooms the caller recruits in. Pass the app's official account ids:
// their rooms are left out, and so are the caller's own applications.
models.RecruitingRooms(officialIDs)

// Search the applicant's real_name -- resume snapshot or business card, either
// counts. Blank input is dropped rather than matching everything.
models.ByRealName(keyword)
```

**Chat Counts per Post**:
```go
// Chats per post for the caller's side. Posts with none are absent from the map.
counts, err := chatStore.CountByPostIDs(ctx, appID, userID, postIDs)
```

**Resume Relation Options and Counts**:
```go
// Search the real_name on the resume snapshot only
models.ByResumeRealName(keyword)

// Only relations the recruiter has not opened yet
models.UnreadOnly()

// Same options as ListRelations, so the total always agrees with the list.
total, err := resumeStore.CountRelations(ctx, appID, models.ByPostIDs(ids), models.ByResumeRealName(kw))
unread, err := resumeStore.CountRelations(ctx, appID, models.ByPostIDs(ids), models.UnreadOnly())
```

**Per-participant Chat Name**:
```go
// Each side keeps its own name for a chat; the other side never sees it.
// Pass nil to clear. Read it back from ChatRoom.Name.
err := chatStore.UpdateName(ctx, chatID, userID, &name)
```

**Sending Messages**:
```go
// Text message
models.WithText("Hello!")

// Image message
models.WithMedia([]string{"media-id-1", "media-id-2"})

// File message
models.WithFile([]string{"file-id-1"})

// Reply to message
models.ReplyTo("message-id")
```

### Agreement Service

Manage user agreements and EULA versions:

```go
type Agreement interface {
    // Record user agreement to a specific version
    Agree(ctx context.Context, bundleID, userID, version string) error

    // Get user's agreement record
    Get(ctx context.Context, bundleID, userID string) (*models.AgreementRecord, error)
}
```

### Subscription Service

Handle user subscription status:

```go
type Subscription interface {
    // Get user's subscription status
    Get(ctx context.Context, bundleID, userID string) (*models.UserSubscription, error)

    // Update subscription status and expiration
    Update(ctx context.Context, bundleID, userID string, status models.SubscriptionStatus,
        expiresAt *time.Time) error
}
```

**Subscription Status Types**:
- `SubscriptionSubscribed`: Active subscription
- `SubOptionFree`: Has free voucher
- `SubscriptionNone`: Previously subscribed but expired
- `SubscriptionNever`: Never subscribed

## Models

### Resume Types

**Collaboration Types**:
- Full-time (全職)
- Part-time (兼職)
- Attending (掛牌)
- Lecturer (講座講師)
- Prescription (業配)
- Endorsement (代言)
- Telemedicine (遠距醫療)
- Market Research (市調訪談)
- Academic Editing (學術編輯)
- Product Experience (產品體驗)

**Hospital Experience Years**:
- Less than 1 year
- 1-10 years (in yearly increments)
- More than 10 years

### Chat Types

**Message Status**:
- `Normal`: Active message
- `Unsent`: Message not sent
- `Deleted`: Message deleted by sender/receiver
- `Unavailable`: Message unavailable

**Access Status**:
- `AccessStatusLocked` (0): Chat not unlocked (recruiter hasn't paid)
- `AccessStatusUnlocked` (1): Chat unlocked (via subscription or one-time ticket)

The stored status is not the last word on read. For a room opened on a post,
`Chat.Get` and `Chat.GetChats` report a locked room as unlocked for the applicant,
for a viewer with a live subscription, and for a viewer the host app exempts;
`Resume.ListRelations` and `Resume.GetRelation` do the same for a locked resume. A
room with no post reports the stored status as is. The exemption is a predicate
passed to both constructors; it changes what is reported, never what is stored:

```go
exempt := service.WithLockExemption(func(ctx context.Context, viewerID string) bool {
    return needsNoSubscription(ctx, viewerID) // decided by the host app
})
chat := service.NewChat(chatStore, resumeStore, appStore, mediaStore, subStore, cardStore, exempt)
resume := service.NewResume(resumeStore, appStore, chatStore, subStore, exempt)
```

**Chat Annotations**:
- `None`: Regular chat
- `Todo`: Marked as todo
- `Done`: Marked as done
- `Deleted`: Deleted chat

**User Roles**:
- `RoleOfficial`: Official account
- `RoleRecruiter`: Hiring party
- `RoleJobSeeker`: Job seeker

## Dependencies

- [feed-sdk](https://github.com/A-pen-app/feed-sdk): Feed management SDK
- [logging](https://github.com/A-pen-app/logging): Structured logging utilities
- [sqlx](https://github.com/jmoiron/sqlx): SQL extensions
- PostgreSQL driver

## License

See LICENSE file for details.
