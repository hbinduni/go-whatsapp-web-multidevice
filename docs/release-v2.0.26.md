# GOWA v2.0.26

The gateway image now includes SQLite and the `backup-chatstorage` command.
It takes an online snapshot of `storages/chatstorage.db`, including committed
changes still in the write-ahead log. It validates the database and the
`chats` and `messages` tables before streaming the snapshot.

Run the command from the application directory without a TTY. Redirect stdout
to a private file and capture stderr separately for the `snapshot_sha256` value.
Discard any partial file on failure. Confirm the digest after transfer and run
`PRAGMA integrity_check` on the restored file before counting it as a backup.
The command covers chat storage only. Session credentials and external media
are outside this snapshot.
