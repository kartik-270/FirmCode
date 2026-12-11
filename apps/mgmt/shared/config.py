"""Configuration settings for FirmCode management plane services."""

from functools import lru_cache

from pydantic_settings import BaseSettings, SettingsConfigDict


class MgmtSettings(BaseSettings):
    """Environment-backed settings shared across management plane services."""

    model_config = SettingsConfigDict(env_file=".env", extra="ignore")

    firmcode_env: str = "development"
    database_url: str = "sqlite+pysqlite:///:memory:"
    jwt_secret: str = "dev-insecure-change-me-32-bytes-minimum!!"
    jwt_algorithm: str = "HS256"
    jwt_ttl_seconds: int = 3600
    stripe_webhook_secret: str = "whsec_dev_firmcode"
    device_verification_uri: str = "https://app.firmcode.dev/device"


@lru_cache(maxsize=1)
def get_settings() -> MgmtSettings:
    """Return cached settings instance."""
    return MgmtSettings()
