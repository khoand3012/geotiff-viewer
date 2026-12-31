"""Writes the records of an old viewer.db as SQL for PostgreSQL.

Use: python3 -I copy-records.py FILE
The README says how, see "Copy the image details from an older version".
"""

import json
import os
import pathlib
import shutil
import sqlite3
import sys
import tempfile

COLUMNS = ('id, original_name, uploaded_at, file_size, width, height, band_count, '
           'band_names, data_type, nodata, crs, pixel_size, bands_assumed, hidden')


# The output has only ASCII characters: PowerShell 5.1 changes others in a pipe.
def text(v):
    if v is None:
        return 'NULL'
    out = ''
    for c in v.replace('\0', '\ufffd'):
        if c == "'":
            out += "''"
        elif c == '\\':
            out += '\\\\'
        elif ' ' <= c <= '~':
            out += c
        else:
            out += '\\+%06X' % ord(c)
    return "U&'" + out + "'"


# PostgreSQL refuses a zero byte also inside JSON. Each name is changed after the
# JSON was read, so that a backslash in a name stays as it is.
def band_names(v):
    names = json.loads(v)
    if names is not None:
        names = [n.replace('\0', '\ufffd') for n in names]
    return text(json.dumps(names, ensure_ascii=False))


def boolean(v):
    return 'TRUE' if v else 'FALSE'


def insert(row):
    (id, original_name, uploaded_at, file_size, width, height, band_count,
     names, data_type, nodata, crs, pixel_size, bands_assumed, hidden) = row
    values = [
        text(id),
        text(original_name),
        "timestamptz 'epoch' + %d * interval '1 microsecond'" % uploaded_at,
        '%d' % file_size,
        '%d' % width,
        '%d' % height,
        '%d' % band_count,
        band_names(names),
        text(data_type),
        text(nodata),
        text(crs),
        text(pixel_size),
        boolean(bands_assumed),
        boolean(hidden),
    ]
    return 'INSERT INTO images (%s) VALUES (%s);' % (COLUMNS, ', '.join(values))


# A crash can leave a journal next to the file, which SQLite must roll back before
# it reads. That writes, so it works on a copy and the original is not changed.
def read(path, folder):
    copy = os.path.join(folder, 'viewer.db')
    shutil.copyfile(path, copy)
    if os.path.exists(path + '-journal'):
        shutil.copyfile(path + '-journal', copy + '-journal')
    # mode=rw: a new, empty database is never made.
    db = sqlite3.connect(pathlib.Path(copy).as_uri() + '?mode=rw', uri=True)
    try:
        db.text_factory = lambda b: b.decode('utf-8', 'replace')
        # A cut or damaged file can give wrong values without an error.
        problem = db.execute('PRAGMA integrity_check(1)').fetchone()[0]
        if problem != 'ok':
            raise sqlite3.DatabaseError(problem)
        return db.execute('SELECT %s FROM images' % COLUMNS).fetchall()
    finally:
        db.close()


def main(path):
    if not os.path.isfile(path):
        sys.exit('STOP: there is no file ' + path)
    try:
        with tempfile.TemporaryDirectory() as folder:
            rows = read(path, folder)
        # All records are made before the first line goes out. COMMIT is the last
        # line, so a stop halfway saves nothing.
        lines = ['BEGIN;'] + [insert(row) for row in rows] + ['COMMIT;']
    except (OSError, sqlite3.Error, TypeError, ValueError) as e:
        sys.exit('STOP: the file is damaged or cannot be read: ' + ' '.join(str(e).split()))
    print('\n'.join(lines))
    hidden = sum(1 for row in rows if row[-1])
    print('The old database has %d records, %d of them hidden.' % (len(rows), hidden), file=sys.stderr)


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('Use: python3 -I copy-records.py FILE')
    main(sys.argv[1])
