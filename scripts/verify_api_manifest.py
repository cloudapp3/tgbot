#!/usr/bin/env python3
import argparse
import gzip
import hashlib
import json
import re
import sys
from datetime import date
from pathlib import Path


OFFICIAL_BOT_API_URL = "https://core.telegram.org/bots/api"
VERSION_RE = re.compile(
    rb'<h4><a class="anchor" name="[^"]+" href="#[^"]+">'
    rb'<i class="anchor-icon"></i></a>([^<]+)</h4>\s*'
    rb'<p><strong>Bot API ([^<]+)</strong></p>',
    re.S,
)
SHA256_RE = re.compile(r"^[0-9a-f]{64}$")
HUMAN_DATE_RE = re.compile(r"^([A-Z][a-z]+) ([0-9]{1,2}), ([0-9]{4})$")
MONTHS = {
    "January": 1,
    "February": 2,
    "March": 3,
    "April": 4,
    "May": 5,
    "June": 6,
    "July": 7,
    "August": 8,
    "September": 9,
    "October": 10,
    "November": 11,
    "December": 12,
}


class ManifestError(ValueError):
    pass


def require_string(mapping, key, context):
    value = mapping.get(key)
    if not isinstance(value, str) or not value:
        raise ManifestError(f"{context}.{key} must be a non-empty string")
    return value


def parse_iso_date(value, context):
    try:
        parsed = date.fromisoformat(value)
    except ValueError as error:
        raise ManifestError(f"{context} must use YYYY-MM-DD: {value!r}") from error
    if parsed.isoformat() != value:
        raise ManifestError(f"{context} must use YYYY-MM-DD: {value!r}")
    return parsed


def digest(data):
    return hashlib.sha256(data).hexdigest()


def parse_snapshot_identity(content):
    match = VERSION_RE.search(content)
    if not match:
        raise ManifestError("snapshot does not contain a Telegram Bot API release heading")
    try:
        human_date = match.group(1).decode("ascii").strip()
        version = match.group(2).decode("ascii").strip()
    except UnicodeDecodeError as error:
        raise ManifestError("snapshot release identity must use ASCII text") from error
    date_match = HUMAN_DATE_RE.fullmatch(human_date)
    if not date_match or date_match.group(1) not in MONTHS:
        raise ManifestError(f"snapshot release date is not recognized: {human_date!r}")
    try:
        release_date = date(
            int(date_match.group(3)),
            MONTHS[date_match.group(1)],
            int(date_match.group(2)),
        ).isoformat()
    except ValueError as error:
        raise ManifestError(f"snapshot release date is not valid: {human_date!r}") from error
    return version, release_date


def load_manifest(path):
    try:
        document = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise ManifestError(f"cannot read manifest {path}: {error}") from error
    if not isinstance(document, dict):
        raise ManifestError("manifest root must be an object")
    return document


def validate_manifest(manifest_path, repo_root):
    document = load_manifest(manifest_path)
    if document.get("format_version") != 1:
        raise ManifestError("format_version must be 1")

    api = document.get("telegram_bot_api")
    snapshot = document.get("snapshot")
    if not isinstance(api, dict):
        raise ManifestError("telegram_bot_api must be an object")
    if not isinstance(snapshot, dict):
        raise ManifestError("snapshot must be an object")

    version = require_string(api, "version", "telegram_bot_api")
    release_date = require_string(api, "release_date", "telegram_bot_api")
    parsed_release_date = parse_iso_date(release_date, "telegram_bot_api.release_date")
    source_url = require_string(api, "source_url", "telegram_bot_api")
    if source_url != OFFICIAL_BOT_API_URL:
        raise ManifestError(f"telegram_bot_api.source_url must be {OFFICIAL_BOT_API_URL}")

    snapshot_relative = Path(require_string(snapshot, "path", "snapshot"))
    if snapshot_relative.is_absolute():
        raise ManifestError("snapshot.path must be relative to the repository root")
    root = repo_root.resolve()
    snapshot_path = (root / snapshot_relative).resolve()
    if snapshot_path != root and root not in snapshot_path.parents:
        raise ManifestError("snapshot.path must stay within the repository root")

    fetched_date = require_string(snapshot, "fetched_date", "snapshot")
    parsed_fetched_date = parse_iso_date(fetched_date, "snapshot.fetched_date")
    if parsed_fetched_date < parsed_release_date:
        raise ManifestError("snapshot.fetched_date cannot be earlier than telegram_bot_api.release_date")
    compressed_sha256 = require_string(snapshot, "compressed_sha256", "snapshot")
    content_sha256 = require_string(snapshot, "content_sha256", "snapshot")
    for key, value in (
        ("compressed_sha256", compressed_sha256),
        ("content_sha256", content_sha256),
    ):
        if not SHA256_RE.fullmatch(value):
            raise ManifestError(f"snapshot.{key} must be a lowercase SHA-256 digest")

    try:
        compressed = snapshot_path.read_bytes()
        content = gzip.decompress(compressed)
    except (OSError, EOFError, gzip.BadGzipFile) as error:
        raise ManifestError(f"cannot read snapshot {snapshot_path}: {error}") from error

    actual_compressed_sha256 = digest(compressed)
    actual_content_sha256 = digest(content)
    if compressed_sha256 != actual_compressed_sha256:
        raise ManifestError(
            "snapshot.compressed_sha256 does not match the bundled snapshot: "
            f"expected {compressed_sha256}, got {actual_compressed_sha256}"
        )
    if content_sha256 != actual_content_sha256:
        raise ManifestError(
            "snapshot.content_sha256 does not match the decompressed HTML: "
            f"expected {content_sha256}, got {actual_content_sha256}"
        )

    actual_version, actual_release_date = parse_snapshot_identity(content)
    if version != actual_version:
        raise ManifestError(
            f"telegram_bot_api.version does not match snapshot: expected {version}, got {actual_version}"
        )
    if release_date != actual_release_date:
        raise ManifestError(
            "telegram_bot_api.release_date does not match snapshot: "
            f"expected {release_date}, got {actual_release_date}"
        )

    return version, release_date, snapshot_relative


def main():
    script_root = Path(__file__).resolve().parent.parent
    parser = argparse.ArgumentParser(
        description="Validate the Telegram Bot API manifest and bundled documentation snapshot."
    )
    parser.add_argument(
        "--manifest",
        type=Path,
        default=script_root / "api" / "telegram-bot-api.json",
    )
    parser.add_argument("--repo-root", type=Path, default=script_root)
    args = parser.parse_args()

    try:
        version, release_date, snapshot = validate_manifest(args.manifest, args.repo_root)
    except ManifestError as error:
        print(f"API manifest error: {error}", file=sys.stderr)
        return 1

    print(f"API manifest OK: Telegram Bot API {version} ({release_date}), snapshot {snapshot}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
