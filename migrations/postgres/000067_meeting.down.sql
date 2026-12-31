-- Removes the meeting module tables. Lobby and invitation rows go with their rooms.
DROP TABLE IF EXISTS meeting_lobby_requests;
DROP TABLE IF EXISTS meeting_invitations;
DROP TABLE IF EXISTS meeting_participants;
DROP TABLE IF EXISTS meeting_sessions;
DROP TABLE IF EXISTS meeting_rooms;
