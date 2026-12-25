package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
	"strings"

	"memora/backend/internal/apperr"
	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
	"memora/backend/internal/rooms"
	"memora/backend/internal/storage"
)

type CreateRoomInput struct {
	HostName         string `json:"hostName"`
	Capacity         int    `json:"capacity"`
	PhotosPerPerson  int    `json:"photosPerPerson"`
	CountdownSeconds int    `json:"countdownSeconds"`
}

// RoomJoin is what the browser needs to hold on to after creating or joining.
type RoomJoin struct {
	Snapshot      rooms.Snapshot
	Code          string
	ParticipantID string
	Token         string
	SessionID     string // host only
	SessionToken  string // host only
}

type RoomService struct {
	mgr      *rooms.Manager
	repo     *repositories.RoomRepository
	sessions *SessionService
	sessRepo *repositories.SessionRepository
	comps    *repositories.CompositionRepository
	shares   *ShareService
	files    storage.Store
}

func NewRoomService(mgr *rooms.Manager, repo *repositories.RoomRepository, sessions *SessionService, sessRepo *repositories.SessionRepository, comps *repositories.CompositionRepository, shares *ShareService, files storage.Store) *RoomService {
	return &RoomService{mgr: mgr, repo: repo, sessions: sessions, sessRepo: sessRepo, comps: comps, shares: shares, files: files}
}

func (s *RoomService) Manager() *rooms.Manager { return s.mgr }

func (s *RoomService) Create(ctx context.Context, in CreateRoomInput) (RoomJoin, error) {
	cfg := rooms.Config{HostName: in.HostName, Capacity: in.Capacity, PhotosPerPerson: in.PhotosPerPerson, Countdown: in.CountdownSeconds}
	if err := rooms.ValidateConfig(cfg); err != nil {
		return RoomJoin{}, err
	}
	if _, err := rooms.CleanName(in.HostName); err != nil {
		return RoomJoin{}, err
	}
	sess, sessToken, err := s.sessions.CreateGroup(ctx, in.PhotosPerPerson, in.CountdownSeconds)
	if err != nil {
		return RoomJoin{}, err
	}
	code, hostID, token, rec, err := s.mgr.Create(cfg, sess.ID, randHex(16))
	if err != nil {
		_ = s.sessRepo.Delete(ctx, sess.ID)
		return RoomJoin{}, err
	}
	if err := s.repo.Insert(ctx, rec, code, in.Capacity, sess.ID, hostID, hashToken(token)); err != nil {
		_ = s.mgr.Close(code, hostID)
		_ = s.sessRepo.Delete(ctx, sess.ID)
		return RoomJoin{}, err
	}
	snap, err := s.mgr.Snapshot(code, hostID)
	return RoomJoin{Snapshot: snap, Code: code, ParticipantID: hostID, Token: token, SessionID: sess.ID, SessionToken: sessToken}, err
}

func (s *RoomService) Join(code, name string) (RoomJoin, error) {
	pid, token, err := s.mgr.Join(code, name)
	if err != nil {
		return RoomJoin{}, err
	}
	snap, err := s.mgr.Snapshot(code, pid)
	return RoomJoin{Snapshot: snap, Code: code, ParticipantID: pid, Token: token}, err
}

// Authenticate reads the "participantId.secret" cookie value.
func (s *RoomService) Authenticate(code, cookie string) (string, error) {
	pid, token, ok := strings.Cut(cookie, ".")
	if !ok {
		return "", apperr.ErrNotFound
	}
	return pid, s.mgr.Authenticate(code, pid, token)
}

func (s *RoomService) Preview(code string) (rooms.Preview, error) { return s.mgr.Preview(code) }

func (s *RoomService) Snapshot(code, pid string) (rooms.Snapshot, error) {
	return s.mgr.Snapshot(code, pid)
}

func (s *RoomService) Subscribe(code, pid string) (*rooms.Subscription, error) {
	return s.mgr.Subscribe(code, pid)
}

func (s *RoomService) SetReady(code, pid string, ready bool) error {
	return s.mgr.SetReady(code, pid, ready)
}
func (s *RoomService) SetConfig(code, pid string, per, countdown int) error {
	return s.mgr.SetConfig(code, pid, per, countdown)
}
func (s *RoomService) SetLocked(code, pid string, locked bool) error {
	return s.mgr.SetLocked(code, pid, locked)
}
func (s *RoomService) Start(code, pid string) error  { return s.mgr.Start(code, pid) }
func (s *RoomService) Submit(code, pid string) error { return s.mgr.Submit(code, pid) }
func (s *RoomService) Close(code, pid string) error  { return s.mgr.Close(code, pid) }

func (s *RoomService) sessionOf(code string) (string, error) {
	sid, _, _, err := s.mgr.Info(code)
	return sid, err
}

func (s *RoomService) Kick(ctx context.Context, code, hostID, target string) error {
	photos, err := s.mgr.Kick(code, hostID, target)
	if err != nil {
		return err
	}
	if sid, e := s.sessionOf(code); e == nil {
		s.sessions.RemovePhotos(ctx, sid, photos)
	}
	return nil
}

func (s *RoomService) Leave(ctx context.Context, code, pid string) error {
	photos, err := s.mgr.Leave(code, pid)
	if err != nil {
		return err
	}
	if sid, e := s.sessionOf(code); e == nil {
		s.sessions.RemovePhotos(ctx, sid, photos)
	}
	return nil
}

func roomPhotoURLs(code string, p *models.Photo) {
	base := fmt.Sprintf("/api/rooms/%s/photos/%s/file", code, p.ID)
	p.PreviewURL, p.OriginalURL = base+"?variant=preview", base+"?variant=original"
}

// AddPhoto stores one participant photo. Taking the same slot again replaces it.
func (s *RoomService) AddPhoto(ctx context.Context, code, pid string, slot int, data []byte) (models.Photo, error) {
	sid, status, per, err := s.mgr.Info(code)
	if err != nil {
		return models.Photo{}, err
	}
	if status != rooms.Capturing {
		return models.Photo{}, apperr.Invalid("Photos can only be taken while the session is running.")
	}
	if slot < 0 || slot >= per {
		return models.Photo{}, apperr.Invalid(fmt.Sprintf("Each person takes %d photo(s).", per))
	}
	proc, err := processPhoto(data)
	if err != nil {
		return models.Photo{}, err
	}
	id := randHex(16)
	p := models.Photo{ID: id, ParticipantID: pid, SlotIndex: slot, Width: proc.Width, Height: proc.Height, OriginalKey: "original/" + id + ".jpg", PreviewKey: "preview/" + id + ".jpg", SizeBytes: uint64(len(proc.Original))}
	if err := s.files.Put(ctx, p.OriginalKey, bytes.NewReader(proc.Original)); err != nil {
		return p, err
	}
	if err := s.files.Put(ctx, p.PreviewKey, bytes.NewReader(proc.Preview)); err != nil {
		_ = s.files.Delete(ctx, p.OriginalKey)
		return p, err
	}
	// The room decides first. If it refuses (already submitted, session over), nothing stored is touched.
	prev, err := s.mgr.SetPhoto(code, pid, slot, p.ID)
	if err != nil {
		s.sessions.removeFiles(ctx, p)
		return p, err
	}
	old, err := s.sessRepo.ReplacePhoto(ctx, sid, p)
	if err != nil {
		s.mgr.ClearPhoto(code, pid, slot, p.ID, prev)
		s.sessions.removeFiles(ctx, p)
		return p, err
	}
	if old != nil {
		s.sessions.removeFiles(ctx, *old)
	}
	roomPhotoURLs(code, &p)
	return p, nil
}

func (s *RoomService) MyPhotos(ctx context.Context, code, pid string) ([]models.Photo, error) {
	sid, err := s.sessionOf(code)
	if err != nil {
		return nil, err
	}
	all, err := s.sessRepo.Photos(ctx, sid)
	if err != nil {
		return nil, err
	}
	mine := []models.Photo{}
	for _, p := range all {
		if p.ParticipantID == pid {
			roomPhotoURLs(code, &p)
			mine = append(mine, p)
		}
	}
	return mine, nil
}

// OpenPhoto only serves a participant their own photos.
func (s *RoomService) OpenPhoto(ctx context.Context, code, pid, photoID, variant string) (io.ReadCloser, error) {
	sid, err := s.sessionOf(code)
	if err != nil {
		return nil, err
	}
	p, err := s.sessRepo.Photo(ctx, sid, photoID)
	if err != nil || p.ParticipantID != pid {
		return nil, apperr.ErrNotFound
	}
	return s.sessions.OpenPhoto(ctx, models.PhotoSession{ID: sid}, photoID, variant)
}

// Compose numbers every photo in one order (people as they joined, then their own order),
// so the editor can lay them all out. Calling it again gives the same numbering.
func (s *RoomService) Compose(ctx context.Context, code, hostID string) (string, error) {
	order, per, sid, err := s.mgr.BeginCompose(code, hostID)
	if err != nil {
		return "", err
	}
	all, err := s.sessRepo.Photos(ctx, sid)
	if err != nil {
		return "", err
	}
	byPerson := map[string][]models.Photo{}
	for _, p := range all {
		byPerson[p.ParticipantID] = append(byPerson[p.ParticipantID], p)
	}
	slots := map[string]int{}
	var ids []string
	total := 0
	for i, pid := range order {
		list := byPerson[pid]
		sort.Slice(list, func(a, b int) bool { return list[a].SlotIndex < list[b].SlotIndex })
		for j := len(list) - 1; j >= 0; j-- { // highest first, so the unique key never clashes
			slots[list[j].ID] = i*per + j
			ids = append(ids, list[j].ID)
		}
		total += len(list)
	}
	if err := s.sessRepo.Renumber(ctx, sid, slots, ids, total); err != nil {
		return "", err
	}
	return sid, nil
}

// Complete shares the finished image with everyone in the room.
func (s *RoomService) Complete(ctx context.Context, code, hostID string) error {
	sid, err := s.sessionOf(code)
	if err != nil {
		return err
	}
	if export, _, err := s.comps.ExportKeys(ctx, sid); err != nil || export == nil {
		return apperr.Invalid("Create the final image in the editor first.")
	}
	return s.mgr.Complete(code, hostID)
}

func (s *RoomService) Result(ctx context.Context, code, variant string) (io.ReadCloser, string, error) {
	sid, status, _, err := s.mgr.Info(code)
	if err != nil {
		return nil, "", err
	}
	if status != rooms.Completed {
		return nil, "", apperr.ErrNotFound
	}
	return s.shares.OwnerExport(ctx, models.PhotoSession{ID: sid}, variant)
}
