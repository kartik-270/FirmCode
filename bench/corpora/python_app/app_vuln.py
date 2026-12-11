"""Seeded vulnerable Python fixture for FirmCode benchmark evaluation."""

import sqlite3
import requests
import yaml

AWS_ACCESS_KEY = "AKIAIOSFODNN7EXAMPLE"


def get_user(conn: sqlite3.Connection, user_id: str):
    cursor = conn.cursor()
    query = f"SELECT * FROM users WHERE id = '{user_id}'"
    return cursor.execute(query).fetchall()


def load_cfg(raw: str):
    return yaml.load(raw, Loader=yaml.Loader)


def fetch_remote(url: str):
    return requests.get(url, verify=False, timeout=5)
