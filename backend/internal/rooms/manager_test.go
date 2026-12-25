package rooms

import (
	"errors"
	"testing"
	"time"

	"memora/backend/internal/apperr"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func setup(t *testing.T, capacity int) (*Manager, *clock, string, string, *[]Record) {
	t.Helper()
	ck := &clock{t: time.Unix(1_700_000_000, 0)}
	var saved []Record
	m := NewManager(60*time.Minute, func(r Record) { saved = append(saved, r) })
	m.now = ck.now
	code, host, _, _, err := m.Create(Config{HostName: "Host", Capacity: capacity, PhotosPerPerson: 2, Countdown: 3}, "sess", "room1")
	if err != nil {
		t.Fatal(err)
	}
	return m, ck, code, host, &saved
}

func online(t *testing.T, m *Manager, code, pid string) *Subscription {
	t.Helper()
	s, err := m.Subscribe(code, pid)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func isInvalid(err error) bool {
	var inv apperr.Invalid
	return errors.As(err, &inv)
}

func TestCreateValidation(t *testing.T) {
	m := NewManager(time.Hour, nil)
	for _, c := range []Config{{HostName: "H", Capacity: 3, PhotosPerPerson: 1, Countdown: 3}, {HostName: "H", Capacity: 2, PhotosPerPerson: 5, Countdown: 3}, {HostName: "H", Capacity: 2, PhotosPerPerson: 1, Countdown: 4}, {HostName: "", Capacity: 2, PhotosPerPerson: 1, Countdown: 3}} {
		if _, _, _, _, err := m.Create(c, "s", "r"); !isInvalid(err) {
			t.Errorf("%+v should be refused, got %v", c, err)
		}
	}
	code, _, _, _, err := m.Create(Config{HostName: "H", Capacity: 8, PhotosPerPerson: 1, Countdown: 10}, "s", "r")
	if err != nil || len(code) != 8 {
		t.Fatalf("%q %v", code, err)
	}
	for _, ch := range code {
		if ch == '0' || ch == 'O' || ch == '1' || ch == 'I' {
			t.Fatalf("ambiguous character in %s", code)
		}
	}
}

func TestJoinRules(t *testing.T) {
	m, _, code, _, _ := setup(t, 2)
	if _, _, err := m.Join(code, "Mia"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Join(code, "Zed"); !isInvalid(err) {
		t.Fatal("full room accepted a guest")
	}
	m2, _, code2, _, _ := setup(t, 4)
	if _, _, err := m2.Join(code2, "host"); !isInvalid(err) {
		t.Fatal("name clash (case insensitive) accepted")
	}
	if _, _, err := m2.Join(code2, "  "); !isInvalid(err) {
		t.Fatal("blank name accepted")
	}
	if _, _, err := m2.Join("NOSUCHRM", "Mia"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("unknown room: %v", err)
	}
	_, host := func() (string, string) { s, _ := m2.Preview(code2); return s.Code, "" }()
	_ = host
}

func TestFullFlow(t *testing.T) {
	m, _, code, host, saved := setup(t, 4)
	mia, miaTok, _ := m.Join(code, "Mia")
	hs, ms := online(t, m, code, host), online(t, m, code, mia)
	defer hs.Close()
	defer ms.Close()

	if err := m.Start(code, host); !isInvalid(err) {
		t.Fatal("start allowed before everyone is ready")
	}
	if err := m.Start(code, mia); !errors.Is(err, apperr.ErrForbidden) {
		t.Fatalf("a guest started the session: %v", err)
	}
	if err := m.SetReady(code, mia, true); err != nil {
		t.Fatal(err)
	}
	if err := m.SetLocked(code, host, true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Join(code, "Late"); !isInvalid(err) {
		t.Fatal("locked room accepted a guest")
	}
	if err := m.SetLocked(code, host, false); err != nil {
		t.Fatal(err)
	}
	if err := m.SetConfig(code, host, 1, 5); err != nil {
		t.Fatal(err)
	}
	if snap, _ := m.Snapshot(code, host); snap.Participants[1].Status != "waiting" {
		t.Fatal("changing settings must reset readiness")
	}
	_ = m.SetReady(code, mia, true)
	if err := m.Start(code, host); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Join(code, "Late"); !isInvalid(err) {
		t.Fatal("a running session accepted a guest")
	}
	if err := m.SetConfig(code, host, 2, 3); !isInvalid(err) {
		t.Fatal("settings changed after start")
	}

	if err := m.Submit(code, mia); !isInvalid(err) {
		t.Fatal("submit allowed with no photos")
	}
	if _, err := m.SetPhoto(code, mia, 1, "p"); !isInvalid(err) {
		t.Fatal("slot beyond the per person count accepted")
	}
	if old, err := m.SetPhoto(code, mia, 0, "p1"); err != nil || old != "" {
		t.Fatal(old, err)
	}
	if old, _ := m.SetPhoto(code, mia, 0, "p2"); old != "p1" {
		t.Fatalf("retake did not return the replaced photo: %q", old)
	}
	if err := m.Submit(code, mia); err != nil {
		t.Fatal(err)
	}
	if err := m.Submit(code, mia); err != nil {
		t.Fatalf("duplicate submit must be harmless: %v", err)
	}
	if _, err := m.SetPhoto(code, mia, 0, "p3"); !isInvalid(err) {
		t.Fatal("retake after submit accepted")
	}
	if _, _, _, err := m.BeginCompose(code, host); !isInvalid(err) {
		t.Fatal("compose allowed before everyone submitted")
	}
	_, _ = m.SetPhoto(code, host, 0, "h1")
	_ = m.Submit(code, host)
	snap, _ := m.Snapshot(code, host)
	if snap.Status != Composing || snap.SessionID == nil {
		t.Fatalf("expected composing with a session id for the host: %+v", snap)
	}
	if guest, _ := m.Snapshot(code, mia); guest.SessionID != nil || guest.IsHost {
		t.Fatal("a guest must not receive the host's session id")
	}
	if _, _, _, err := m.BeginCompose(code, mia); !errors.Is(err, apperr.ErrForbidden) {
		t.Fatal("a guest composed")
	}
	order, per, _, err := m.BeginCompose(code, host)
	if err != nil || len(order) != 2 || order[0] != host || per != 1 {
		t.Fatal(order, per, err)
	}
	if err := m.Complete(code, host); err != nil {
		t.Fatal(err)
	}
	if s, _ := m.Snapshot(code, mia); s.Status != Completed || !s.ResultReady || s.Participants[0].Status != "completed" {
		t.Fatalf("%+v", s)
	}
	if err := m.Authenticate(code, mia, miaTok); err != nil {
		t.Fatal(err)
	}
	if err := m.Authenticate(code, mia, "wrong"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatal("wrong secret accepted")
	}
	if err := m.Authenticate(code, "nobody", miaTok); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatal("unknown participant accepted")
	}
	if len(*saved) == 0 || (*saved)[len(*saved)-1].Status != Completed {
		t.Fatal("state changes must be persisted")
	}
}

func TestPresenceAndEvents(t *testing.T) {
	m, _, code, host, _ := setup(t, 2)
	mia, _, _ := m.Join(code, "Mia")
	hs := online(t, m, code, host)
	<-hs.C // initial snapshot
	for len(hs.C) > 0 {
		<-hs.C
	}
	ms := online(t, m, code, mia)
	ev := <-hs.C
	if ev.Type != "state" || !ev.Room.Participants[1].Online {
		t.Fatalf("host was not told that Mia came online: %+v", ev)
	}
	ms.Close()
	var last Event
	for len(hs.C) > 0 {
		last = <-hs.C
	}
	if last.Room == nil || last.Room.Participants[1].Online {
		t.Fatal("host was not told that Mia went offline")
	}
	ms.Close() // closing twice must not panic or double count
	// two tabs count as one person
	a, b := online(t, m, code, mia), online(t, m, code, mia)
	a.Close()
	if s, _ := m.Snapshot(code, host); !s.Participants[1].Online {
		t.Fatal("still has one connection, so still online")
	}
	b.Close()
	if s, _ := m.Snapshot(code, host); s.Participants[1].Online {
		t.Fatal("no connections left")
	}
	hs.Close()
}

func TestKickAndLeave(t *testing.T) {
	m, _, code, host, _ := setup(t, 4)
	mia, _, _ := m.Join(code, "Mia")
	bo, _, _ := m.Join(code, "Bo")
	ms := online(t, m, code, mia)
	<-ms.C
	if _, err := m.Kick(code, mia, bo); !errors.Is(err, apperr.ErrForbidden) {
		t.Fatal("a guest removed someone")
	}
	if _, err := m.Kick(code, host, host); !isInvalid(err) {
		t.Fatal("host removed themselves")
	}
	if _, err := m.Kick(code, host, mia); err != nil {
		t.Fatal(err)
	}
	var got []string
	for ev := range ms.C {
		got = append(got, ev.Type)
	}
	if len(got) == 0 || got[len(got)-1] != "kicked" {
		t.Fatalf("removed person was not told: %v", got)
	}
	if _, err := m.Snapshot(code, mia); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatal("removed person can still read the room")
	}
	if _, err := m.Leave(code, host); !isInvalid(err) {
		t.Fatal("host left")
	}
	if _, err := m.Leave(code, bo); err != nil {
		t.Fatal(err)
	}
	if s, _ := m.Snapshot(code, host); len(s.Participants) != 1 {
		t.Fatal("participants were not removed")
	}
}

func TestRemovingTheLastUnsubmittedPersonMovesOn(t *testing.T) {
	m, _, code, host, _ := setup(t, 4)
	mia, _, _ := m.Join(code, "Mia")
	h, ms := online(t, m, code, host), online(t, m, code, mia)
	defer h.Close()
	defer ms.Close()
	_ = m.SetReady(code, mia, true)
	_ = m.Start(code, host)
	for i := 0; i < 2; i++ {
		_, _ = m.SetPhoto(code, host, i, "h")
	}
	_ = m.Submit(code, host)
	if s, _ := m.Snapshot(code, host); s.Status != Capturing {
		t.Fatal("must wait for Mia")
	}
	photos, _ := m.Kick(code, host, mia)
	_ = photos
	if s, _ := m.Snapshot(code, host); s.Status != Composing {
		t.Fatalf("removing the only missing person should finish collecting: %s", s.Status)
	}
}

func TestCloseExpireAndSweep(t *testing.T) {
	m, ck, code, host, saved := setup(t, 2)
	mia, _, _ := m.Join(code, "Mia")
	ms := online(t, m, code, mia)
	if err := m.Close(code, mia); !errors.Is(err, apperr.ErrForbidden) {
		t.Fatal("guest closed the room")
	}
	ck.t = ck.t.Add(59 * time.Minute)
	m.Sweep()
	if s, _ := m.Snapshot(code, host); s.Status != Waiting {
		t.Fatal("expired too early")
	}
	_ = m.SetReady(code, mia, true) // activity pushes the deadline out
	ck.t = ck.t.Add(59 * time.Minute)
	m.Sweep()
	if s, _ := m.Snapshot(code, host); s.Status != Waiting {
		t.Fatal("activity must extend the room")
	}
	ck.t = ck.t.Add(2 * time.Minute)
	m.Sweep()
	if s, _ := m.Snapshot(code, host); s.Status != Expired {
		t.Fatalf("idle room must expire, got %s", s.Status)
	}
	var types []string
	for ev := range ms.C {
		types = append(types, ev.Type)
	}
	if types[len(types)-1] != "closed" {
		t.Fatalf("connections were not told: %v", types)
	}
	if err := m.SetReady(code, mia, false); !errors.Is(err, apperr.ErrGone) {
		t.Fatalf("expired rooms refuse changes: %v", err)
	}
	if _, _, err := m.Join(code, "X"); !errors.Is(err, apperr.ErrGone) {
		t.Fatal("expired room accepted a guest")
	}
	if (*saved)[len(*saved)-1].Status != Expired {
		t.Fatal("expiry must be persisted")
	}
	ck.t = ck.t.Add(11 * time.Minute)
	m.Sweep()
	if _, err := m.Preview(code); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatal("ended rooms should be forgotten after a while")
	}
	// close by host
	c2, h2, _, _, _ := m.Create(Config{HostName: "H", Capacity: 2, PhotosPerPerson: 1, Countdown: 3}, "s", "r2")
	if err := m.Close(c2, h2); err != nil {
		t.Fatal(err)
	}
	if p, _ := m.Preview(c2); p.Joinable || p.Reason == "" {
		t.Fatal("a closed room must not be joinable")
	}
}

func TestSlowConsumerIsDropped(t *testing.T) {
	m, _, code, host, _ := setup(t, 4)
	mia, _, _ := m.Join(code, "Mia")
	slow := online(t, m, code, mia) // nobody reads from slow.C
	for i := 0; i < 40; i++ {
		_ = m.SetReady(code, mia, i%2 == 0)
	}
	n := 0
	for range slow.C {
		n++
	}
	if n == 0 || n > 17 {
		t.Fatalf("expected the buffered events then a closed channel, got %d", n)
	}
	slow.Close()
	if s, _ := m.Snapshot(code, host); s.Participants[1].Online {
		t.Fatal("a dropped consumer must read as offline")
	}
}
