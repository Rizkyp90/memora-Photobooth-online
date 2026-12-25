// Package rooms holds the live state of LDR photobooth rooms. It is deliberately
// free of database and HTTP code: participants and their display names exist only
// here, in memory, for the life of the room.
package rooms

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"memora/backend/internal/apperr"
)

type Status string

const (
	Waiting   Status = "waiting"
	Capturing Status = "capturing"
	Composing Status = "composing"
	Completed Status = "completed"
	Closed    Status = "closed"
	Expired   Status = "expired"
)

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0, O, 1 or I

type Config struct {
	HostName        string
	Capacity        int
	PhotosPerPerson int
	Countdown       int
}

type Participant struct {
	ID        string
	Name      string
	Host      bool
	Ready     bool
	Submitted bool
	Photos    map[int]string // slot -> photo id
	tokenHash string
	conns     int
}

type Room struct {
	ID, Code, SessionID            string
	Capacity, PerPerson, Countdown int
	Status                         Status
	Locked, Composed               bool
	ResultReady                    bool
	Participants                   []*Participant
	CreatedAt, LastActivity        time.Time
	ExpiresAt                      time.Time
	endedAt                        time.Time
	subs                           map[*Subscription]struct{}
	dropped                        bool // a connection was dropped while broadcasting
}

// Record is what gets written to the database. Names and presence never are.
type Record struct {
	ID           string
	Status       Status
	Locked       bool
	PerPerson    int
	Countdown    int
	LastActivity time.Time
	ExpiresAt    time.Time
}

type ParticipantView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Host   bool   `json:"host"`
	Online bool   `json:"online"`
	Status string `json:"status"` // waiting, ready, capturing, submitted, completed
	Photos int    `json:"photos"`
	IsMe   bool   `json:"isMe"`
}

type Snapshot struct {
	Code            string            `json:"code"`
	Capacity        int               `json:"capacity"`
	PhotosPerPerson int               `json:"photosPerPerson"`
	CountdownSecs   int               `json:"countdownSeconds"`
	Status          Status            `json:"status"`
	Locked          bool              `json:"locked"`
	Composed        bool              `json:"composed"`
	ResultReady     bool              `json:"resultReady"`
	ExpiresAt       time.Time         `json:"expiresAt"`
	Me              string            `json:"me"`
	IsHost          bool              `json:"isHost"`
	SessionID       *string           `json:"sessionId"`
	Participants    []ParticipantView `json:"participants"`
}

type Preview struct {
	Code      string    `json:"code"`
	Capacity  int       `json:"capacity"`
	Joined    int       `json:"joined"`
	HostName  string    `json:"hostName"`
	Status    Status    `json:"status"`
	Locked    bool      `json:"locked"`
	ExpiresAt time.Time `json:"expiresAt"`
	Joinable  bool      `json:"joinable"`
	Reason    string    `json:"reason"`
}

type Event struct {
	Type   string    `json:"type"` // state, kicked, closed
	Room   *Snapshot `json:"room,omitempty"`
	Reason string    `json:"reason,omitempty"`
}

// Subscription delivers events to one connection. When a consumer is too slow it
// is dropped, and the client reconnects and receives a fresh snapshot.
type Subscription struct {
	C      <-chan Event
	ch     chan Event
	m      *Manager
	room   *Room
	pid    string
	closed bool
}

type Manager struct {
	mu        sync.Mutex
	rooms     map[string]*Room
	ttl       time.Duration
	tombstone time.Duration
	now       func() time.Time
	persist   func(Record)
}

func NewManager(ttl time.Duration, persist func(Record)) *Manager {
	return &Manager{rooms: map[string]*Room{}, ttl: ttl, tombstone: 10 * time.Minute, now: time.Now, persist: persist}
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func newCode() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	out := make([]byte, 8)
	for i, v := range b {
		out[i] = codeAlphabet[int(v)%len(codeAlphabet)]
	}
	return string(out)
}

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// CleanName trims and validates a display name.
func CleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > 24 {
		return "", apperr.Invalid("Your name must be between 1 and 24 characters.")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", apperr.Invalid("Your name contains characters that are not allowed.")
		}
	}
	return name, nil
}

func (r *Room) record() Record {
	return Record{ID: r.ID, Status: r.Status, Locked: r.Locked, PerPerson: r.PerPerson, Countdown: r.Countdown, LastActivity: r.LastActivity, ExpiresAt: r.ExpiresAt}
}

func (r *Room) find(pid string) *Participant {
	for _, p := range r.Participants {
		if p.ID == pid {
			return p
		}
	}
	return nil
}

func (r *Room) active() bool { return r.Status != Closed && r.Status != Expired }

func (r *Room) status(p *Participant) string {
	switch r.Status {
	case Waiting:
		if p.Ready || p.Host {
			return "ready"
		}
		return "waiting"
	case Capturing:
		if p.Submitted {
			return "submitted"
		}
		return "capturing"
	case Composing:
		return "submitted"
	case Completed:
		return "completed"
	}
	return "waiting"
}

func (r *Room) snapshot(viewer string) Snapshot {
	s := Snapshot{Code: r.Code, Capacity: r.Capacity, PhotosPerPerson: r.PerPerson, CountdownSecs: r.Countdown, Status: r.Status, Locked: r.Locked,
		Composed: r.Composed, ResultReady: r.ResultReady, ExpiresAt: r.ExpiresAt, Me: viewer, Participants: make([]ParticipantView, 0, len(r.Participants))}
	for _, p := range r.Participants {
		s.Participants = append(s.Participants, ParticipantView{ID: p.ID, Name: p.Name, Host: p.Host, Online: p.conns > 0, Status: r.status(p), Photos: len(p.Photos), IsMe: p.ID == viewer})
		if p.ID == viewer && p.Host {
			s.IsHost = true
			id := r.SessionID
			s.SessionID = &id
		}
	}
	return s
}

func (r *Room) broadcast() {
	for sub := range r.subs {
		snap := r.snapshot(sub.pid)
		sub.send(Event{Type: "state", Room: &snap})
	}
	if r.dropped { // someone just went offline because they could not keep up
		r.dropped = false
		r.broadcast()
	}
}

// send never blocks. A consumer that cannot keep up is dropped.
func (s *Subscription) send(ev Event) {
	if s.closed {
		return
	}
	select {
	case s.ch <- ev:
	default:
		s.closeLocked()
		s.room.dropped = true
	}
}

// closeLocked detaches the connection and counts it out. It is the only place that does.
func (s *Subscription) closeLocked() {
	if s.closed {
		return
	}
	s.closed = true
	delete(s.room.subs, s)
	close(s.ch)
	if p := s.room.find(s.pid); p != nil {
		p.conns--
	}
}

// Close detaches the connection and, if it was the participant's last one, marks them offline.
func (s *Subscription) Close() {
	s.m.mu.Lock()
	if s.closed {
		s.m.mu.Unlock()
		return
	}
	s.closeLocked()
	if p := s.room.find(s.pid); p != nil && p.conns <= 0 && s.room.active() {
		s.room.broadcast()
	}
	s.m.mu.Unlock()
}

func (m *Manager) touch(r *Room) {
	r.LastActivity = m.now()
	r.ExpiresAt = r.LastActivity.Add(m.ttl)
}

// do runs a change on a live room, then wakes every connection and saves the record.
func (m *Manager) do(code string, fn func(r *Room) error) error {
	m.mu.Lock()
	r, ok := m.rooms[code]
	if !ok {
		m.mu.Unlock()
		return apperr.ErrNotFound
	}
	if !r.active() {
		m.mu.Unlock()
		return apperr.ErrGone
	}
	if err := fn(r); err != nil {
		m.mu.Unlock()
		return err
	}
	m.touch(r)
	r.broadcast()
	rec := r.record()
	m.mu.Unlock()
	m.save(rec)
	return nil
}

func (m *Manager) save(rec Record) {
	if m.persist != nil {
		m.persist(rec)
	}
}

func hostOnly(r *Room, pid string) (*Participant, error) {
	p := r.find(pid)
	if p == nil {
		return nil, apperr.ErrNotFound
	}
	if !p.Host {
		return nil, apperr.ErrForbidden
	}
	return p, nil
}

// ValidateConfig checks a room request before anything is created for it.
func ValidateConfig(cfg Config) error { return validate(cfg) }

func validate(cfg Config) error {
	if cfg.Capacity != 2 && cfg.Capacity != 4 && cfg.Capacity != 8 {
		return apperr.Invalid("A room fits 2, 4 or 8 people.")
	}
	return validateSettings(cfg.PhotosPerPerson, cfg.Countdown)
}

func validateSettings(per, countdown int) error {
	if per < 1 || per > 4 {
		return apperr.Invalid("Choose between 1 and 4 photos per person.")
	}
	if countdown != 3 && countdown != 5 && countdown != 10 {
		return apperr.Invalid("Choose a countdown of 3, 5 or 10 seconds.")
	}
	return nil
}

// Create opens a room for a host. It returns the code and the host's secret.
func (m *Manager) Create(cfg Config, sessionID, roomID string) (code, hostID, token string, rec Record, err error) {
	if err = validate(cfg); err != nil {
		return
	}
	name, err := CleanName(cfg.HostName)
	if err != nil {
		return
	}
	token = newToken()
	host := &Participant{ID: randomHex(16), Name: name, Host: true, Ready: true, Photos: map[int]string{}, tokenHash: hashToken(token)}
	now := m.now()
	r := &Room{ID: roomID, SessionID: sessionID, Capacity: cfg.Capacity, PerPerson: cfg.PhotosPerPerson, Countdown: cfg.Countdown, Status: Waiting,
		Participants: []*Participant{host}, CreatedAt: now, LastActivity: now, ExpiresAt: now.Add(m.ttl), subs: map[*Subscription]struct{}{}}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := 0; i < 20; i++ {
		c := newCode()
		if _, taken := m.rooms[c]; !taken {
			r.Code = c
			m.rooms[c] = r
			return c, host.ID, token, r.record(), nil
		}
	}
	return "", "", "", Record{}, apperr.ErrConflict
}

func (m *Manager) Preview(code string) (Preview, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[code]
	if !ok {
		return Preview{}, apperr.ErrNotFound
	}
	p := Preview{Code: r.Code, Capacity: r.Capacity, Joined: len(r.Participants), Status: r.Status, Locked: r.Locked, ExpiresAt: r.ExpiresAt}
	for _, x := range r.Participants {
		if x.Host {
			p.HostName = x.Name
		}
	}
	switch {
	case !r.active():
		p.Reason = "This room has closed or expired."
	case r.Status != Waiting:
		p.Reason = "This room has already started."
	case r.Locked:
		p.Reason = "The host has locked this room."
	case len(r.Participants) >= r.Capacity:
		p.Reason = "This room is full."
	default:
		p.Joinable = true
	}
	return p, nil
}

func (m *Manager) Join(code, name string) (pid, token string, err error) {
	name, err = CleanName(name)
	if err != nil {
		return
	}
	token = newToken()
	pid = randomHex(16)
	err = m.do(code, func(r *Room) error {
		switch {
		case r.Status != Waiting:
			return apperr.Invalid("This room has already started.")
		case r.Locked:
			return apperr.Invalid("The host has locked this room.")
		case len(r.Participants) >= r.Capacity:
			return apperr.Invalid("This room is full.")
		}
		for _, p := range r.Participants {
			if strings.EqualFold(p.Name, name) {
				return apperr.Invalid("Someone in this room already uses that name. Choose another.")
			}
		}
		r.Participants = append(r.Participants, &Participant{ID: pid, Name: name, Photos: map[int]string{}, tokenHash: hashToken(token)})
		return nil
	})
	if err != nil {
		return "", "", err
	}
	return pid, token, nil
}

// Authenticate checks a participant's secret in constant time.
func (m *Manager) Authenticate(code, pid, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[code]
	if !ok {
		return apperr.ErrNotFound
	}
	p := r.find(pid)
	if p == nil || token == "" || subtle.ConstantTimeCompare([]byte(p.tokenHash), []byte(hashToken(token))) != 1 {
		return apperr.ErrNotFound
	}
	if !r.active() {
		return apperr.ErrGone
	}
	return nil
}

func (m *Manager) Snapshot(code, pid string) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[code]
	if !ok || r.find(pid) == nil {
		return Snapshot{}, apperr.ErrNotFound
	}
	return r.snapshot(pid), nil
}

// Subscribe attaches a connection. The first event is the current snapshot.
func (m *Manager) Subscribe(code, pid string) (*Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[code]
	if !ok {
		return nil, apperr.ErrNotFound
	}
	p := r.find(pid)
	if p == nil {
		return nil, apperr.ErrNotFound
	}
	if !r.active() {
		return nil, apperr.ErrGone
	}
	ch := make(chan Event, 16)
	sub := &Subscription{C: ch, ch: ch, m: m, room: r, pid: pid}
	r.subs[sub] = struct{}{}
	p.conns++
	snap := r.snapshot(pid)
	ch <- Event{Type: "state", Room: &snap}
	if p.conns == 1 {
		r.broadcast()
	}
	return sub, nil
}

func (m *Manager) SetReady(code, pid string, ready bool) error {
	return m.do(code, func(r *Room) error {
		p := r.find(pid)
		switch {
		case p == nil:
			return apperr.ErrNotFound
		case r.Status != Waiting:
			return apperr.Invalid("The room has already started.")
		}
		if !p.Host {
			p.Ready = ready
		}
		return nil
	})
}

func (m *Manager) SetConfig(code, pid string, per, countdown int) error {
	if err := validateSettings(per, countdown); err != nil {
		return err
	}
	return m.do(code, func(r *Room) error {
		if _, err := hostOnly(r, pid); err != nil {
			return err
		}
		if r.Status != Waiting {
			return apperr.Invalid("Settings can only change before the session starts.")
		}
		if per != r.PerPerson || countdown != r.Countdown {
			for _, p := range r.Participants {
				if !p.Host {
					p.Ready = false // everyone confirms the new settings
				}
			}
		}
		r.PerPerson, r.Countdown = per, countdown
		return nil
	})
}

func (m *Manager) SetLocked(code, pid string, locked bool) error {
	return m.do(code, func(r *Room) error {
		if _, err := hostOnly(r, pid); err != nil {
			return err
		}
		if r.Status != Waiting {
			return apperr.Invalid("The room has already started.")
		}
		r.Locked = locked
		return nil
	})
}

func (r *Room) allSubmitted() bool {
	for _, p := range r.Participants {
		if !p.Submitted {
			return false
		}
	}
	return len(r.Participants) > 0
}

func (r *Room) remove(pid string) *Participant {
	for i, p := range r.Participants {
		if p.ID == pid {
			r.Participants = append(r.Participants[:i], r.Participants[i+1:]...)
			return p
		}
	}
	return nil
}

// detach tells a removed participant's connections, then closes them.
func (r *Room) detach(p *Participant, ev Event) {
	for sub := range r.subs {
		if sub.pid == p.ID {
			sub.send(ev)
			sub.closeLocked()
		}
	}
}

func photoIDs(p *Participant) []string {
	out := make([]string, 0, len(p.Photos))
	for _, id := range p.Photos {
		out = append(out, id)
	}
	return out
}

// Kick removes someone (the host's call). It returns their photo ids so the files can be deleted.
func (m *Manager) Kick(code, hostID, targetID string) (photos []string, err error) {
	err = m.do(code, func(r *Room) error {
		if _, err := hostOnly(r, hostID); err != nil {
			return err
		}
		if r.Status == Completed {
			return apperr.Invalid("The session is finished.")
		}
		t := r.find(targetID)
		if t == nil {
			return apperr.ErrNotFound
		}
		if t.Host {
			return apperr.Invalid("The host cannot be removed. Close the room instead.")
		}
		photos = photoIDs(t)
		r.remove(targetID)
		r.detach(t, Event{Type: "kicked"})
		if r.Status == Capturing && r.allSubmitted() {
			r.Status = Composing
		}
		return nil
	})
	return
}

// Leave removes the caller. The host cannot leave, only close the room.
func (m *Manager) Leave(code, pid string) (photos []string, err error) {
	err = m.do(code, func(r *Room) error {
		p := r.find(pid)
		if p == nil {
			return apperr.ErrNotFound
		}
		if p.Host {
			return apperr.Invalid("The host closes the room instead of leaving it.")
		}
		photos = photoIDs(p)
		r.remove(pid)
		r.detach(p, Event{Type: "kicked", Reason: "left"})
		if r.Status == Capturing && r.allSubmitted() {
			r.Status = Composing
		}
		return nil
	})
	return
}

func (m *Manager) Start(code, hostID string) error {
	return m.do(code, func(r *Room) error {
		if _, err := hostOnly(r, hostID); err != nil {
			return err
		}
		if r.Status != Waiting {
			return apperr.Invalid("The session has already started.")
		}
		if len(r.Participants) < 2 {
			return apperr.Invalid("Wait for at least one friend to join.")
		}
		for _, p := range r.Participants {
			if p.conns == 0 {
				return apperr.Invalid(p.Name + " is offline. Wait for them to reconnect or remove them.")
			}
			if !p.Host && !p.Ready {
				return apperr.Invalid(p.Name + " is not ready yet.")
			}
		}
		r.Status = Capturing
		r.Locked = true
		return nil
	})
}

// SetPhoto records a staged photo and returns the one it replaced.
func (m *Manager) SetPhoto(code, pid string, slot int, photoID string) (old string, err error) {
	err = m.do(code, func(r *Room) error {
		p := r.find(pid)
		switch {
		case p == nil:
			return apperr.ErrNotFound
		case r.Status != Capturing:
			return apperr.Invalid("Photos can only be taken while the session is running.")
		case p.Submitted:
			return apperr.Invalid("You already submitted your photos.")
		case slot < 0 || slot >= r.PerPerson:
			return apperr.Invalid("That photo slot does not exist.")
		}
		old = p.Photos[slot]
		p.Photos[slot] = photoID
		return nil
	})
	return
}

// ClearPhoto undoes SetPhoto when saving it failed. It only acts if the slot still holds expect.
func (m *Manager) ClearPhoto(code, pid string, slot int, expect, restore string) {
	_ = m.do(code, func(r *Room) error {
		if p := r.find(pid); p != nil && p.Photos[slot] == expect {
			if restore != "" {
				p.Photos[slot] = restore
			} else {
				delete(p.Photos, slot)
			}
		}
		return nil
	})
}

// Submit locks a participant's photos. Sending it twice is harmless.
func (m *Manager) Submit(code, pid string) error {
	return m.do(code, func(r *Room) error {
		p := r.find(pid)
		switch {
		case p == nil:
			return apperr.ErrNotFound
		case r.Status != Capturing && !(r.Status == Composing && p.Submitted):
			return apperr.Invalid("The session is not collecting photos right now.")
		}
		if p.Submitted {
			return nil
		}
		if len(p.Photos) < r.PerPerson {
			return apperr.Invalid("Take all your photos before submitting.")
		}
		p.Submitted = true
		if r.allSubmitted() {
			r.Status = Composing
		}
		return nil
	})
}

// BeginCompose returns participant ids in join order, so photos can be numbered.
func (m *Manager) BeginCompose(code, hostID string) (order []string, per int, sessionID string, err error) {
	err = m.do(code, func(r *Room) error {
		if _, err := hostOnly(r, hostID); err != nil {
			return err
		}
		if r.Status != Composing {
			return apperr.Invalid("Wait until everyone has submitted their photos.")
		}
		r.Composed = true
		for _, p := range r.Participants {
			order = append(order, p.ID)
		}
		per, sessionID = r.PerPerson, r.SessionID
		return nil
	})
	return
}

func (m *Manager) Complete(code, hostID string) error {
	return m.do(code, func(r *Room) error {
		if _, err := hostOnly(r, hostID); err != nil {
			return err
		}
		if r.Status != Composing && r.Status != Completed {
			return apperr.Invalid("The result is not ready to send yet.")
		}
		r.Status, r.ResultReady = Completed, true
		return nil
	})
}

func (m *Manager) Close(code, hostID string) error {
	m.mu.Lock()
	r, ok := m.rooms[code]
	if !ok {
		m.mu.Unlock()
		return apperr.ErrNotFound
	}
	if _, err := hostOnly(r, hostID); err != nil {
		m.mu.Unlock()
		return err
	}
	if !r.active() {
		m.mu.Unlock()
		return nil
	}
	rec := m.endLocked(r, Closed, "closed")
	m.mu.Unlock()
	m.save(rec)
	return nil
}

func (m *Manager) endLocked(r *Room, st Status, reason string) Record {
	r.Status = st
	r.endedAt = m.now()
	for sub := range r.subs {
		sub.send(Event{Type: "closed", Reason: reason})
		sub.closeLocked()
	}
	return r.record()
}

// Sweep expires idle rooms and forgets rooms that ended a while ago.
func (m *Manager) Sweep() {
	var recs []Record
	m.mu.Lock()
	now := m.now()
	for code, r := range m.rooms {
		if r.active() && now.After(r.ExpiresAt) {
			recs = append(recs, m.endLocked(r, Expired, "expired"))
		} else if !r.active() && now.Sub(r.endedAt) > m.tombstone {
			delete(m.rooms, code)
		}
	}
	m.mu.Unlock()
	for _, rec := range recs {
		m.save(rec)
	}
}

// Info gives the few room facts the services need.
func (m *Manager) Info(code string) (sessionID string, status Status, per int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[code]
	if !ok {
		return "", "", 0, apperr.ErrNotFound
	}
	return r.SessionID, r.Status, r.PerPerson, nil
}

// AdminRoom is one live room as the admin dashboard sees it. Names come from
// memory and live only as long as the room, like everywhere else.
type AdminRoom struct {
	Code            string            `json:"code"`
	SessionID       string            `json:"sessionId"`
	Capacity        int               `json:"capacity"`
	PhotosPerPerson int               `json:"photosPerPerson"`
	CountdownSecs   int               `json:"countdownSeconds"`
	Status          Status            `json:"status"`
	Locked          bool              `json:"locked"`
	Composed        bool              `json:"composed"`
	ResultReady     bool              `json:"resultReady"`
	CreatedAt       time.Time         `json:"createdAt"`
	ExpiresAt       time.Time         `json:"expiresAt"`
	HostName        string            `json:"hostName"`
	Participants    []ParticipantView `json:"participants"`
}

// AdminList returns every room that still has live state, newest first. Rooms
// that ended are shown by the recent room list instead.
func (m *Manager) AdminList() []AdminRoom {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]AdminRoom, 0, len(m.rooms))
	for _, r := range m.rooms {
		if !r.active() {
			continue
		}
		snap := r.snapshot("")
		a := AdminRoom{Code: snap.Code, SessionID: r.SessionID, Capacity: snap.Capacity, PhotosPerPerson: snap.PhotosPerPerson,
			CountdownSecs: snap.CountdownSecs, Status: snap.Status, Locked: snap.Locked, Composed: snap.Composed,
			ResultReady: snap.ResultReady, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt, Participants: snap.Participants}
		for _, p := range r.Participants {
			if p.Host {
				a.HostName = p.Name
			}
		}
		out = append(out, a)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].CreatedAt.After(out[j-1].CreatedAt); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// AdminClose ends a room regardless of who hosts it. Participants are told it closed.
func (m *Manager) AdminClose(code string) error {
	m.mu.Lock()
	r, ok := m.rooms[code]
	if !ok {
		m.mu.Unlock()
		return apperr.ErrNotFound
	}
	if !r.active() {
		m.mu.Unlock()
		return nil
	}
	rec := m.endLocked(r, Closed, "closed")
	m.mu.Unlock()
	m.save(rec)
	return nil
}

// Codes lists the rooms that still have live state, for the cleanup job.
func (m *Manager) Codes() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.rooms))
	for code, r := range m.rooms {
		if r.active() {
			out = append(out, code)
		}
	}
	return out
}
