package store_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wherewhere/backend/internal/store"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func testSubs(db *gorm.DB) *store.SubscriptionStore {
	return store.NewSubscriptionStore(db)
}

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&store.User{}, &store.Friendship{}, &store.FriendInvite{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func createUser(t *testing.T, db *gorm.DB, phone string) *store.User {
	t.Helper()
	u := &store.User{ID: uuid.New(), Email: phone + "@test.local", PasswordHash: "x", Nickname: phone}
	if err := db.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func TestAcceptInviteCreatesFriendship(t *testing.T) {
	db := testDB(t)
	fs := store.NewFriendStore(db, testSubs(db))
	a := createUser(t, db, "13800000001")
	b := createUser(t, db, "13800000002")

	invite, err := fs.CreateInvite(a.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	f, err := fs.AcceptInvite(invite.Code, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if f.Status != store.FriendshipActive {
		t.Fatalf("expected active, got %s", f.Status)
	}

	friends, err := fs.ListFriends(a.ID)
	if err != nil || len(friends) != 1 {
		t.Fatalf("a friends: %v err %v", friends, err)
	}
}

func TestFriendLimit(t *testing.T) {
	db := testDB(t)
	fs := store.NewFriendStore(db, testSubs(db))
	a := createUser(t, db, "13800000001")
	b := createUser(t, db, "13800000002")
	c := createUser(t, db, "13800000003")

	inv1, _ := fs.CreateInvite(a.ID, time.Hour)
	if _, err := fs.AcceptInvite(inv1.Code, b.ID); err != nil {
		t.Fatal(err)
	}

	inv2, _ := fs.CreateInvite(a.ID, time.Hour)
	if _, err := fs.AcceptInvite(inv2.Code, c.ID); err != store.ErrFriendLimit {
		t.Fatalf("expected friend limit, got %v", err)
	}
}

func TestPauseSharing(t *testing.T) {
	db := testDB(t)
	fs := store.NewFriendStore(db, testSubs(db))
	a := createUser(t, db, "13800000001")
	b := createUser(t, db, "13800000002")

	invite, _ := fs.CreateInvite(a.ID, time.Hour)
	fs.AcceptInvite(invite.Code, b.ID)

	h := 1
	d := time.Duration(h) * time.Hour
	f, err := fs.PauseSharing(a.ID, &d)
	if err != nil {
		t.Fatal(err)
	}
	if fs.IsSharing(f, a.ID) {
		t.Fatal("should not be sharing when paused by self")
	}
}
