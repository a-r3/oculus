DoC++: Product Vision & Positioning — Oculus (Anti-Vibe Coding Manifesto)

doc_id: DOC-03

version: v0.1

status: Draft

owner: Product Owner

audience: Sponsors, Product, Engineering, Security, QA, Sales/Go-To-Market

last_updated_utc: 2025-12-18T00:00:00Z

1) Purpose
Establish a clear, differentiated product vision for Oculus: a CLI/TUI engineering agent that prioritizes correctness and understanding (System 2), introduces productive friction, and competes by changing the game from “speed of code output” to “quality of engineering outcomes”.

2) Scope
2.1 In-Scope
- Core philosophy and product principles.
- Positioning statement, unique value proposition, and non-goals.
- Target personas, primary use-cases, and adoption narrative.
- Success metrics aligned to correctness and comprehension.
- Competitive framing (what we are and what we are not).

2.2 Out-of-Scope
- Detailed feature spec and user stories (DOC-04 PRD).
- Full requirements catalog (DOC-05).
- Technical architecture and data model (DOC-07/08).
- Security controls and compliance mapping (DOC-12).

3) Context & Background
2024–2025 tooling trends reward velocity: minimal friction from intent to code output. This creates “vibe coding” behavior: shipping functionality without a durable mental model or architectural oversight, resulting in opaque codebases and rapidly compounding technical debt.

Oculus is designed to counter this trend:
- It refuses to optimize for “lines per hour”.
- It optimizes for: correct behavior, preserved intent, preserved history, and predictable change impact.

4) Requirements
4.1 Functional Requirements (REQ-F-###)
REQ-F-001 — Correctness-First Interaction Model
- Oculus SHALL prefer “Specify-and-Verify” workflows over “Generate-and-Fix”.
- Oculus SHALL require explicit invariants/contracts before performing high-impact transformations when gatekeeper policy marks them “required”.

REQ-F-002 — Refusal to Vibe-Code High-Risk Changes
- Oculus SHALL be able to refuse implementation output (or downgrade to “proposal only”) when:
  - invariants are missing for critical surfaces, OR
  - blast radius exceeds a configured threshold without an approved change plan (CR).

REQ-F-003 — Archaeology as a First-Class Outcome
- Oculus SHALL provide a “Why” narrative output that links code behavior to provenance:
  - commits, PRs, tickets, and decisions (ADRs/CRs),
  producing durable Context Notes (CTX artifacts).

REQ-F-004 — Architecture as Code
- Oculus SHALL treat designated diagrams as authoritative artifacts and SHALL support a diagram-driven workflow where architecture views are not merely descriptive but enforceable via checks.

REQ-F-005 — Evidence-Centric Outputs
- For gated changes, Oculus SHALL produce verification evidence artifacts (tests, PBT runs, model-check outputs where enabled) stored under SSOT evidence rules.

REQ-F-006 — Local-First by Default
- Oculus SHALL run core workflows (index, graph, archaeology, blast radius, TUI navigation) without network connectivity.
- Any external calls (LLM or connectors) SHALL be explicitly opt-in and governed by policy.

4.2 Non-Functional Requirements (REQ-NFR-###; measurable)
REQ-NFR-001 — Quality Metrics over Speed Metrics
- Oculus SHALL track and report success using quality indicators, including at minimum:
  - defect escape rate proxy (post-merge regressions),
  - change failure rate proxy (rollbacks/hotfixes),
  - “understanding” proxies (time-to-safe-change; onboarding time reduction),
  rather than “lines generated” or “acceptance rate”.

REQ-NFR-002 — Explainability
- For any recommendation that changes behavior, Oculus SHALL provide:
  - rationale, linked invariants, and impacted surfaces (blast radius),
  in a consistent structured format.

REQ-NFR-003 — Predictability
- For a given repo state and config, blast radius and gatekeeper outcomes SHALL be reproducible.

5) Deliverables
- A stable product narrative for:
  - internal alignment (engineering, security, QA),
  - external messaging (website pitch, deck, README).
- A “Manifesto” section intended to be reused verbatim (with versioning control) in:
  - README,
  - docs site,
  - sales/enablement collateral.

6) Acceptance Criteria & Verification (AC-###; testable)
AC-001 — Differentiation Clarity
- A reviewer can answer, from DOC-03 alone:
  - “What Oculus refuses to do”
  - “What Oculus optimizes for”
  - “Why this is not a Cursor clone”
  with no contradictions.

AC-002 — Principle-to-Behavior Mapping
- Each stated principle (Section 3/Appendix A) maps to at least one REQ-F and one measurable REQ-NFR.

AC-003 — Persona Alignment
- Each target persona has:
  - a problem statement,
  - primary scenarios,
  - expected value outcomes,
  - adoption blockers and mitigations.

7) Governance (SSOT)
7.1 SSOT definition + update rules
- This document is SSOT for product philosophy and positioning.
- Changes to “Manifesto” principles require:
  - CR-### and PO approval,
  - ARCH review if principles affect gatekeeper/verification posture.

7.2 ADR process
- If a principle implies a new technical constraint (e.g., diagram authority enforcement), an ADR MUST be created to codify the implementation approach.

7.3 Change control
- Any revision that changes:
  - target personas,
  - core principles,
  - definition of “local-first privacy”,
  requires a CR-###.

7.4 Roles & responsibilities (RACI if relevant)
- Accountable: Product Owner (vision integrity).
- Responsible: Documentation Owner (consistency, versioning).
- Consulted: Architect, Security Lead, QA/Verification Lead.
- Informed: Delivery Lead, SRE/Operations.

8) Risks & mitigations (RISK-###)
RISK-001 — Market Misinterpretation (“too slow”, “too strict”)
- Mitigation: tiered modes (explore → recommend → gate), explicit ROI messaging (reduce outages/hotfixes).

RISK-002 — Becoming “just another chatbot”
- Mitigation: TUI cockpit + graph-based reasoning + evidence artifacts as required outputs.

RISK-003 — Adoption friction in low-maturity teams
- Mitigation: progressive disclosure defaults; start with blast radius + archaeology, then add gatekeeping.

RISK-004 — Overclaiming correctness
- Mitigation: precise language: “increases confidence via evidence”; formal methods are targeted and optional.

RISK-005 — Philosophy drift under delivery pressure
- Mitigation: SSOT governance + CI traceability + refusal policies; treat “speed metrics” as anti-goals.

9) Open questions (OQ-###)
OQ-001 — “Correctness” definition per domain
- What domains require stronger guarantees (finance, medical, automotive) and which verification levels apply?

OQ-002 — Default policy profiles
- Do we ship multiple default profiles (Startup, Enterprise, High-Assurance) with different gate thresholds?

OQ-003 — Evidence burden vs adoption
- What is the minimal evidence set for MVP that still expresses the philosophy?

10) Appendix

A) Oculus Manifesto (SSOT Text)
- Understanding > Creating
- Proof (properties/invariants) > Examples (single-case tests)
- History is Context
- Architecture is Code (diagrams must not lie)
- Slow is Fast (verify design before debugging production)

B) Positioning Statement
Oculus is a local-first CLI/TUI agent that helps engineers change software safely by understanding history, modeling impact, and generating verification evidence—before code is merged.

C) What Oculus is NOT
- Not an IDE-first autocompletion product.
- Not a “tab-tab-ship” code generator.
- Not a national-language clone of existing speed-first tools.
- Not a replacement for engineering judgment; it is an evidence engine that augments it.

D) Primary Personas (initial)
- Senior/Staff Engineers: reduce review burden; enforce invariants; maintain quality.
- Legacy Maintainers (bank/telecom/public sector): recover “why”; prevent regressions in critical code.
- High-Assurance Teams: integrate stronger verification and privacy constraints; minimize defect escape.

E) Primary Use-Cases (initial)
- Legacy code archaeology for safe modifications.
- Diagram-driven refactoring with pre-change blast radius.
- Gatekeeper verification before commit/merge with evidence capture.

