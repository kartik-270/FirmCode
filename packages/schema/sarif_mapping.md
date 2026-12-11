# SARIF 2.1.0 Mapping

FirmCode normalizes every scanner (`gitleaks`, `opengrep`, `osv-scanner`, `trivy`, `firmcode-ast`, `tree-sitter-slicer`) into `finding.schema.json` and exports SARIF 2.1.0 via:

| FirmCode Field | SARIF 2.1.0 Path | Notes |
|---|---|---|
| `rule_id` | `runs[].results[].ruleId` | Also registered in `runs[].tool.driver.rules[]` |
| `severity` | `runs[].results[].level` + `properties.severity` | `critical`/`high` → `error`, `medium` → `warning`, `low`/`info` → `note` |
| `fingerprint` | `runs[].results[].partialFingerprints.firmcodeV1` | Hash of `(rule_id, normalized snippet, enclosing symbol)` |
| `location` | `runs[].results[].locations[0].physicalLocation` | `artifactLocation.uri` + `region.{startLine,endLine}` |
| `code_flows[]` | `runs[].results[].codeFlows[0].threadFlows[0].locations[]` | Cross-file Tree-sitter call-graph / taint hops |
| `cwe[]` | `runs[].tool.driver.rules[].properties.tags` | Emitted as `CWE-XXX` security tags |
| `introduced_in` | `runs[].results[].properties.introducedIn` | `base` (pre-existing) or `head` (new in PR) |
| `triage` | `runs[].results[].properties.triage` | `{verdict, reasoning, by}` |
