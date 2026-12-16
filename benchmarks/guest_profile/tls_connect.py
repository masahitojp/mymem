"""Exercise one local host with fresh Connector/Python TLS connections."""

import mysql.connector
import mymem

with mymem.start(tls=True, user="app", password="sample7") as db:
    for _ in range(100):
        with mysql.connector.connect(**db.connection_info(), use_pure=False) as conn:
            with conn.cursor() as cursor:
                cursor.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                if not cursor.fetchone()[1]:
                    raise RuntimeError("expected an encrypted connection")
