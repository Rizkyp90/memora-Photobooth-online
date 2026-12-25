package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
)

const (
	maxGuestbookEntries = 500
	maxAuthorLength     = 40
	maxMessageLength    = 500
	duplicateWindow     = 10 * time.Minute
)

// Reactions is the fixed set of reactions. Keys are stored, the browser draws the emoji.
var Reactions = map[string]bool{"heart": true, "laugh": true, "love": true, "party": true, "clap": true}

var linkPattern = regexp.MustCompile(`(?i)(https?://|www\.)`)

// GuestbookService runs the guestbook that hangs off a shared picture. The share
// token is the only key: whoever may see the picture may see its guestbook.
type GuestbookService struct {
	entries      *repositories.GuestbookRepository
	compositions *repositories.CompositionRepository
	shares       *ShareService
}

func NewGuestbookService(e *repositories.GuestbookRepository, c *repositories.CompositionRepository, sh *ShareService) *GuestbookService {
	return &GuestbookService{entries: e, compositions: c, shares: sh}
}

type openBook struct {
	rec   models.ShareRecord
	owner bool
}

// readable says whether this visitor may see the messages.
func (b openBook) readable() bool { return b.owner || b.rec.Guestbook.Public }

func (g *GuestbookService) open(ctx context.Context, token string, isOwner func(string) bool) (openBook, error) {
	rec, err := g.shares.Resolve(ctx, token, isOwner)
	if err != nil {
		return openBook{}, err
	}
	if !rec.Guestbook.Enabled || rec.Guestbook.Blocked {
		return openBook{}, apperr.ErrNotFound
	}
	return openBook{rec: rec, owner: isOwner(rec.SessionID)}, nil
}

func (g *GuestbookService) View(ctx context.Context, token string, isOwner func(string) bool) (models.GuestbookView, error) {
	b, err := g.open(ctx, token, isOwner)
	if err != nil {
		return models.GuestbookView{}, err
	}
	s := b.rec.Guestbook
	view := models.GuestbookView{Title: b.rec.SessionTitle, Caption: b.rec.Caption, PreviewURL: publicShare(token, b.rec).PreviewURL,
		ExpiresAt: b.rec.ExpiresAt, IsOwner: b.owner, Readable: b.readable(), Public: s.Public,
		AllowAnonymous: s.AllowAnonymous, AcceptingMessages: s.AcceptingMessages, Entries: []models.GuestbookEntry{}}
	if !view.Readable {
		return view, nil
	}
	list, err := g.entries.List(ctx, b.rec.ID, false, maxGuestbookEntries)
	if err != nil {
		return view, err
	}
	for _, e := range list {
		view.Entries = append(view.Entries, e.GuestbookEntry)
	}
	return view, nil
}

// cleanMessage keeps line breaks and removes other control characters.
func cleanMessage(v string) string {
	v = strings.ReplaceAll(v, "\r\n", "\n")
	v = strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return ' '
		}
		return r
	}, v)
	for strings.Contains(v, "\n\n\n") {
		v = strings.ReplaceAll(v, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(v)
}

// validateEntry checks a new message and returns the cleaned name and text.
func validateEntry(in models.GuestbookPost, allowAnonymous bool) (string, string, error) {
	if in.Website != "" {
		return "", "", apperr.Invalid("Your message could not be sent.")
	}
	name, err := cleanLine("Name", in.Name, maxAuthorLength)
	if err != nil {
		return "", "", err
	}
	if name == "" {
		if !allowAnonymous {
			return "", "", apperr.Invalid("Add your name. This guestbook does not take anonymous messages.")
		}
		name = "Anonymous"
	}
	msg, err := optionalText("Message", cleanMessage(in.Message), maxMessageLength)
	if err != nil {
		return "", "", err
	}
	if msg == "" {
		return "", "", apperr.Invalid("Write a message first.")
	}
	if linkPattern.MatchString(msg) || linkPattern.MatchString(name) {
		return "", "", apperr.Invalid("Links are not allowed in the guestbook.")
	}
	return name, msg, nil
}

func (g *GuestbookService) Post(ctx context.Context, token string, in models.GuestbookPost, isOwner func(string) bool) (models.GuestbookEntry, error) {
	b, err := g.open(ctx, token, isOwner)
	if err != nil {
		return models.GuestbookEntry{}, err
	}
	if !b.rec.Guestbook.AcceptingMessages {
		return models.GuestbookEntry{}, apperr.Invalid("This guestbook is not taking new messages.")
	}
	name, msg, err := validateEntry(in, b.rec.Guestbook.AllowAnonymous)
	if err != nil {
		return models.GuestbookEntry{}, err
	}
	n, err := g.entries.Count(ctx, b.rec.ID)
	if err != nil {
		return models.GuestbookEntry{}, err
	}
	if n >= maxGuestbookEntries {
		return models.GuestbookEntry{}, apperr.Invalid(fmt.Sprintf("This guestbook is full at %d messages.", maxGuestbookEntries))
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	dup, err := g.entries.Duplicate(ctx, b.rec.ID, name, msg, now.Add(-duplicateWindow))
	if err != nil {
		return models.GuestbookEntry{}, err
	}
	if dup {
		return models.GuestbookEntry{}, apperr.Invalid("That message is already in the guestbook.")
	}
	e := models.GuestbookEntry{ID: randHex(16), Author: name, Message: msg, CreatedAt: now, Reactions: map[string]int{}}
	return e, g.entries.Create(ctx, b.rec.ID, e)
}

func (g *GuestbookService) React(ctx context.Context, token, entryID, emoji string, isOwner func(string) bool) error {
	b, err := g.open(ctx, token, isOwner)
	if err != nil {
		return err
	}
	if !Reactions[emoji] {
		return apperr.Invalid("Choose one of the reactions.")
	}
	if !b.readable() {
		return apperr.ErrPrivate
	}
	return g.entries.React(ctx, b.rec.ID, entryID, emoji)
}

func (g *GuestbookService) Report(ctx context.Context, token, entryID string, isOwner func(string) bool) error {
	b, err := g.open(ctx, token, isOwner)
	if err != nil {
		return err
	}
	if !b.readable() {
		return apperr.ErrPrivate
	}
	return g.entries.Report(ctx, b.rec.ID, entryID)
}

// DeleteByToken removes a message from the public page. Only the owner may.
func (g *GuestbookService) DeleteByToken(ctx context.Context, token, entryID string, isOwner func(string) bool) error {
	b, err := g.open(ctx, token, isOwner)
	if err != nil {
		return err
	}
	if !b.owner {
		return apperr.ErrForbidden
	}
	return g.entries.Delete(ctx, b.rec.ID, entryID)
}

// OwnerList is the owner's view from their gallery, available even when the link is off.
func (g *GuestbookService) OwnerList(ctx context.Context, sess models.PhotoSession) ([]models.ModerationEntry, error) {
	comp, err := g.compositions.Get(ctx, sess.ID)
	if err != nil {
		return []models.ModerationEntry{}, nil
	}
	link, err := g.entries.LatestLink(ctx, comp.ID)
	if err != nil {
		return []models.ModerationEntry{}, nil
	}
	return g.entries.List(ctx, link, true, maxGuestbookEntries)
}

func (g *GuestbookService) OwnerDelete(ctx context.Context, sess models.PhotoSession, entryID string) error {
	comp, err := g.compositions.Get(ctx, sess.ID)
	if err != nil {
		return err
	}
	return g.entries.DeleteInComposition(ctx, comp.ID, entryID)
}
