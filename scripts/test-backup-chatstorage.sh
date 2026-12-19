#!/bin/sh
# Exercise the runtime command with a writer holding an uncheckpointed commit.
set -eu
umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
mkdir storages
if backup-chatstorage > missing.db 2>/dev/null; then exit 1; fi
test ! -e storages/chatstorage.db
sqlite3 storages/chatstorage.db 'CREATE TABLE unrelated(x);'
if backup-chatstorage > invalid.db 2>/dev/null; then exit 1; fi
test ! -s invalid.db

mkfifo input
sqlite3 -batch -bail storages/chatstorage.db < input > writer.log &
writer=$!
exec 3>input
cat >&3 <<'SQL'
PRAGMA journal_mode=WAL;
PRAGMA wal_autocheckpoint=0;
BEGIN;
CREATE TABLE chats(id);
CREATE TABLE messages(id);
INSERT INTO messages VALUES(42);
COMMIT;
.output ready
SELECT 1;
.output stdout
SQL
for _ in 1 2 3 4 5; do
    [ ! -s ready ] || break
    sleep 1
done
test -s ready
test -s storages/chatstorage.db-wal
cp storages/chatstorage.db main-only.db
test "$(sqlite3 main-only.db "SELECT count(*) FROM sqlite_schema WHERE name='messages'")" = 0
backup-chatstorage > restored.db 2> checksum
exec 3>&-
wait "$writer"
test "$(cat checksum)" = "snapshot_sha256=$(sha256sum restored.db | cut -d' ' -f1)"
test "$(sqlite3 -readonly restored.db 'PRAGMA integrity_check; SELECT id FROM messages;')" = "ok
42"
