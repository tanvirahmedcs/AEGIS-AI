# Licensing and attribution review

## Upstream license files inspected

- **ARTEX:** repository `LICENSE` contains the GNU Affero General Public License, version 3 (AGPL-3.0).
- **Strix:** repository `LICENSE` contains the Apache License, version 2.0 (Apache-2.0); `pyproject.toml` declares Apache-2.0.

## Consequences for AEGIS

These licenses are not interchangeable. AGPL-3.0 is a strong copyleft license with network-use source-offer provisions for covered modified versions; Apache-2.0 is permissive and includes express patent terms. The exact obligations depend on what code is copied, modified, linked, combined, conveyed, or offered as a network service.

Keeping engines in separate processes or containers is a useful technical boundary, but it is **not by itself a legal conclusion** that a particular distribution is independent or license-compatible. AEGIS must not copy upstream source or binaries into its distribution until the intended architecture and distribution model have been reviewed.

## Required controls

- Preserve upstream copyright and license notices for any redistributed components.
- Keep a bill of materials with exact upstream commit/tag, package versions, and transitive dependencies.
- Preserve required source, attribution, NOTICE, and license texts.
- Track changes to any upstream component and the corresponding source availability obligations.
- Distinguish public open-source functionality from hosted/proprietary cloud or enterprise features.
- Obtain qualified legal review before publishing a combined distribution or offering a hosted service.

## Current AEGIS licensing decision

AEGIS's own license is **undecided**. No ARTEX or Strix source code has been copied into this repository as part of this audit. This document is an engineering risk summary, not legal advice.
