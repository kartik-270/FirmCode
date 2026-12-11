"""Known-clean Python fixture for FirmCode false-positive evaluation."""

import os
import sqlite3
import requests
import yaml


def get_api_key() -> str:
    return os.environ.get("SERVICE_API_KEY", "")


def get_user(conn: sqlite3.Connection, user_id: str):
    cursor = conn.cursor()
    return cursor.execute("SELECT * FROM users WHERE id = ?", (user_id,)).fetchall()


def load_cfg(raw: str):
    return yaml.safe_load(raw)


def fetch_remote(url: str):
    return requests.get(url, verify=True, timeout=5)
