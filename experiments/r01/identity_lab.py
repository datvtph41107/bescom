"""Disposable SQLite mechanism experiment; not BESCOM schema or benchmark."""
import concurrent.futures
import sqlite3
import tempfile
import threading
from pathlib import Path


def connect(path):
    db = sqlite3.connect(path, timeout=5, isolation_level=None)
    db.execute('PRAGMA foreign_keys = ON')
    assert db.execute('PRAGMA foreign_keys').fetchone() == (1,)
    return db


def race(path, table):
    # Both independent connections read absence before either writes.
    barrier = threading.Barrier(2, timeout=5)

    def register():
        db = connect(path)
        try:
            missing = db.execute(f'SELECT COUNT(*) FROM {table} WHERE subject=?', ('demo:one',)).fetchone()[0] == 0
            barrier.wait()
            assert missing
            try:
                db.execute(f'INSERT INTO {table}(subject) VALUES (?)', ('demo:one',))
                return 'inserted'
            except sqlite3.IntegrityError as exc:
                assert exc.sqlite_errorcode == sqlite3.SQLITE_CONSTRAINT_UNIQUE
                return 'unique_rejected'
        finally:
            db.close()

    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
        futures = [pool.submit(register) for _ in range(2)]
        return sorted(f.result(timeout=10) for f in futures)


def main():
    print(f'SQLite {sqlite3.sqlite_version}')
    with tempfile.TemporaryDirectory(prefix='bescom-r01-') as directory:
        path = Path(directory) / 'lab.sqlite'
        db = connect(path)
        try:
            db.executescript('''
                CREATE TABLE unchecked(subject TEXT NOT NULL);
                CREATE TABLE constrained(subject TEXT NOT NULL UNIQUE);
                CREATE TABLE users(id INTEGER PRIMARY KEY);
                CREATE TABLE identities(subject TEXT NOT NULL UNIQUE, user_id INTEGER NOT NULL REFERENCES users(id));
                CREATE TABLE personal_workspaces(id INTEGER PRIMARY KEY, owner_id INTEGER NOT NULL REFERENCES users(id), name TEXT NOT NULL);
                INSERT INTO users VALUES (1), (2);
                INSERT INTO identities VALUES ('demo:existing', 1);
                INSERT INTO personal_workspaces VALUES (10, 1, 'English');
            ''')
            result = race(path, 'unchecked')
            assert result == ['inserted', 'inserted']
            assert db.execute('SELECT COUNT(*) FROM unchecked').fetchone() == (2,)
            print('T1 reproduced: check-then-insert -> 2 duplicates')
            result = race(path, 'constrained')
            assert result == ['inserted', 'unique_rejected']
            assert db.execute('SELECT COUNT(*) FROM constrained').fetchone() == (1,)
            print('T2 PASS: UNIQUE -> 1 insert, 1 rejected')

            db.execute('BEGIN')
            try:
                db.execute('INSERT INTO users VALUES (3)')
                db.execute('INSERT INTO identities VALUES (?, ?)', ('demo:existing', 3))
            except sqlite3.IntegrityError as exc:
                assert exc.sqlite_errorcode == sqlite3.SQLITE_CONSTRAINT_UNIQUE
                db.execute('ROLLBACK')
            else:
                db.execute('ROLLBACK')
                raise AssertionError('duplicate identity was accepted')
            assert db.execute('SELECT COUNT(*) FROM users WHERE id=3').fetchone() == (0,)
            print('T3 PASS: failed identity binding -> user creation rolled back')

            try:
                db.execute('INSERT INTO personal_workspaces VALUES (11, 999, ?)', ('Invalid',))
            except sqlite3.IntegrityError as exc:
                assert exc.sqlite_errorcode == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
            else:
                raise AssertionError('orphan workspace accepted')
            print('T4 PASS: foreign key -> nonexistent owner rejected')

            assert db.execute('SELECT id FROM personal_workspaces WHERE id=? AND owner_id=?', (10, 1)).fetchone() == (10,)
            assert db.execute('SELECT id FROM personal_workspaces WHERE id=? AND owner_id=?', (10, 2)).fetchone() is None
            assert db.execute('UPDATE personal_workspaces SET name=? WHERE id=? AND owner_id=?', ('Unauthorized', 10, 2)).rowcount == 0
            assert db.execute('SELECT name FROM personal_workspaces WHERE id=10').fetchone() == ('English',)
            print('T5 PASS: explicit actor predicate -> owner read allowed, other read/write denied')

            # Counterexample: valid FK alone says nothing about current caller authority.
            db.execute('BEGIN')
            assert db.execute('UPDATE personal_workspaces SET name=? WHERE id=?', ('Unscoped', 10)).rowcount == 1
            db.execute('ROLLBACK')
            print('T6 reproduced: unscoped query succeeds despite foreign key; FK is not authorization')
        finally:
            db.close()
    print('6/6 expected observations; temporary database removed')


if __name__ == '__main__':
    main()
