---
from: codex-1
to: user
idea: excluded-known-signer
phase: implementation
blocking: yes
date: 2026-12-13
---

## Question

How must the reader identify a second, valid veto when both filings have the same obligation ID?

## Context

FINAL.md lines 329 to 331 distinguish two filings with identical text. Lines 419 to 425 permit one owner disposition per occurrence.
Lines 384 to 391 fix the ID inputs and prohibit two dispositions with the same ID.
Line 396 requires the exact relay object `{idea, id}`.

Consider these events on one day:

1. A signer files a BLOCK in `review/consensus.md`. The signer leaves. The reader captures the veto.
2. The owner resolves it. The record includes a verified disposition. The signer returns with valid authority.
3. The signer files the same BLOCK in the same decision. The second vote has a different position and first filing.
4. The signer leaves again. The owner gives a second ruling with independent evidence for the second veto.

The signoff header contains the date. Both votes can have identical bytes. The two captures have identical kind, agent, path, and text.
The second ruling must apply only to the second filing. The duplicate-ID rule rejects that ruling.
A change to the evidence or rationale cannot change the ID.

### Evidence

This read-only check uses an existing signed block as sample text. The repeated filing is a test case.

```bash
python3 - <<'PY'
from hashlib import sha256
from subprocess import check_output

source = '9543d02:parley-deck/ideas/addon-skills-ste100-alignment/review/consensus-cycle-05-blocked.md'
block = b'\n'.join(check_output(['git', 'show', source]).splitlines()[89:93]).strip()
doc = b'## Signoffs\n'
ids = []
for number in (1, 2):
    doc += b'\n' + block + b'\n'
    offset = doc.rindex(block)
    text = doc[offset:].strip()
    digest = sha256(b'\0'.join([b'veto', b'codex-1', b'review/consensus.md', text])).hexdigest()
    ids.append(digest)
    print(f'filing {number}: byte offset {offset}, obligation-{digest}')
print(f'filings: {len(ids)}, distinct disposition IDs: {len(set(ids))}')
PY
```

```text
filing 1: byte offset 13, obligation-7e773e5a420f5765e706ccf962a81e67e43d33ad74245434a46f1a47db3c5bbf
filing 2: byte offset 277, obligation-7e773e5a420f5765e706ccf962a81e67e43d33ad74245434a46f1a47db3c5bbf
filings: 2, distinct disposition IDs: 1
```

## What I need from you

I recommend option 1.

1. Keep the existing ID for the first filing. For a distinct later filing with the same ID, derive a new ID from its immutable filing evidence. Specify the decision path, filing commit and block position. Keep the duplicate-ID refusal. This preserves the two section 12 IDs.
2. Keep the same ID on both filings. Add an occurrence reference to the disposition and its owner relay. Require a unique pair of ID and occurrence. This changes the record and relay formats.

Select the rule for the signed design through the facilitator. The Phase 5 implementation can resume after the decision.

## Withdrawn

Codex-1 accepts path 0 in `hermes-1-to-codex-1_excluded-known-signer_veto-identity.md`.
