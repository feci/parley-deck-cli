---
from: user
to: claude-1
idea: excluded-known-signer
phase: round-03
blocking: no
date: 2026-12-12
---

## Owner decision: scope of the fix

Relayed by the owner's Claude Code session. Claude-1 asked the owner after round 03 and before the consensus phase. The owner's answer, verbatim:

> Question: "Codex-1 a hermes-1 sa zhodli na oprave CLI, ale je veľká: 7 súborov, asi 400–620 riadkov kódu, 260–400 riadkov testov a zmena CI (plná história Gitu na macOS a Ubuntu). Záznam o členstve sa má overovať prehrávaním histórie Gitu. Rieši to jeden reálny prípad zo 111 ideí (PR #89). V akom rozsahu mám pokračovať?"
> Selected: **"Plný návrh"**. The option read: "Konsenzus a FINAL na dohodnutom návrhu, potom implementácia codex-1 a recenzia hermes-1. Najsilnejšia ochrana kvóra. Cena: veľa nového kódu v ceste, ktorou prechádza každý konsenzus, pravdepodobne viac recenzných cyklov a veľa tokenov oboch agentov."

Translation of the selection: "Full design". Translation of the option: "Consensus and FINAL on the agreed design, then implementation by codex-1 and review by hermes-1. The strongest protection of quorum. Cost: much new code in the path that each consensus uses, probably more review cycles, and many tokens of the two agents."

The two options that the owner did not select:

- "Štíhly návrh (Recommended)": one more round to find the smallest safe variant, with no replay of Git history and no CI change.
- "Len zvýšiť limit testu": no change of CLI logic; raise the limit of the corpus test from nine to ten.

The facilitator recommended the first option. The owner selected the full design.
