"""Phase 0 schema, OpenAPI contract, and benchmark corpus integrity tests."""

import json
import pathlib

import jsonschema
import yaml

ROOT = pathlib.Path(__file__).resolve().parents[2]
SCHEMA_DIR = ROOT / "packages" / "schema"
CORPORA_DIR = ROOT / "bench" / "corpora"


def test_root_policy_matches_schema():
    policy_schema = json.loads((SCHEMA_DIR / "policy.schema.json").read_text(encoding="utf-8"))
    policy_doc = yaml.safe_load((ROOT / "firmcode.yml").read_text(encoding="utf-8"))
    jsonschema.validate(instance=policy_doc, schema=policy_schema)


def test_corpus_manifest_matches_finding_schema_and_files():
    finding_schema = json.loads((SCHEMA_DIR / "finding.schema.json").read_text(encoding="utf-8"))
    manifest = json.loads((CORPORA_DIR / "manifest.json").read_text(encoding="utf-8"))

    for rel in manifest["clean_files"]:
        assert (CORPORA_DIR / rel).is_file(), f"Missing clean fixture: {rel}"

    for finding in manifest["expected_findings"]:
        jsonschema.validate(instance=finding, schema=finding_schema)
        target = CORPORA_DIR / finding["location"]["path"]
        assert target.is_file(), f"Missing vulnerable fixture: {target}"
        line_count = len(target.read_text(encoding="utf-8").splitlines())
        assert finding["location"]["end_line"] <= line_count


def test_openapi_contracts_are_valid_yaml():
    for name in ("mgmt.openapi.yaml", "core.openapi.yaml"):
        spec = yaml.safe_load((SCHEMA_DIR / "openapi" / name).read_text(encoding="utf-8"))
        assert spec["openapi"].startswith("3.1")
        assert len(spec["paths"]) >= 5
