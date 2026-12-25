-- Phase 7: an admin can block an abusive guestbook so its owner cannot switch it back on.
ALTER TABLE shared_links
  ADD COLUMN guestbook_blocked TINYINT(1) NOT NULL DEFAULT 0 AFTER accepting_messages;
