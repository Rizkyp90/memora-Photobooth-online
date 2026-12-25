-- One working composition per photo session.
ALTER TABLE compositions
  DROP INDEX idx_compositions_session,
  ADD UNIQUE KEY uq_compositions_session (session_id);
