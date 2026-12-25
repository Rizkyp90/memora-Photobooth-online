package rooms

import (
	"testing"
	"time"

	"memora/backend/internal/apperr"
)

func TestAdminListAndClose(t *testing.T) {
	m, _, code, _, _ := setup(t, 4)
	if _, _, err := m.Join(code, "Mia"); err != nil {
		t.Fatal(err)
	}
	sub := online(t, m, code, mustID(t, m, code, "Host"))

	list := m.AdminList()
	if len(list) != 1 || list[0].Code != code || list[0].Capacity != 4 || list[0].HostName != "Host" || len(list[0].Participants) != 2 {
		t.Fatalf("unexpected admin list: %+v", list)
	}
	if len(m.Codes()) != 1 {
		t.Fatalf("live codes: %v", m.Codes())
	}

	if err := m.AdminClose(code); err != nil {
		t.Fatal(err)
	}
	closed := false
	for i := 0; i < 5; i++ {
		ev, ok := <-sub.C
		if !ok || ev.Type == "closed" {
			closed = true
			break
		}
	}
	if !closed {
		t.Fatal("participant was not told about the close")
	}
	if after := m.AdminList(); len(after) != 0 {
		t.Fatalf("closed room still listed as live: %+v", after)
	}
	if len(m.Codes()) != 0 {
		t.Fatalf("closed room still reported live: %v", m.Codes())
	}
	if err := m.AdminClose("NOSUCHRM"); err != apperr.ErrNotFound {
		t.Fatalf("unknown room: %v", err)
	}
}

// mustID returns the participant id of the participant with the given name.
func mustID(t *testing.T, m *Manager, code, name string) string {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[code]
	if !ok {
		t.Fatal("room missing")
	}
	for _, p := range r.Participants {
		if p.Name == name {
			return p.ID
		}
	}
	t.Fatalf("participant %q missing", name)
	return ""
}

func TestAdminListSortsNewestFirst(t *testing.T) {
	m, ck, first, _, _ := setup(t, 2)
	ck.t = ck.t.Add(time.Minute)
	second, _, _, _, err := m.Create(Config{HostName: "Host", Capacity: 4, PhotosPerPerson: 1, Countdown: 3}, "s2", "r2")
	if err != nil {
		t.Fatal(err)
	}
	list := m.AdminList()
	if len(list) != 2 || list[0].Code != second || list[1].Code != first {
		t.Fatalf("wrong order: %+v", list)
	}
}
