## 1) Gündəlik iş axını (ən praktik rutin)

### Hər gün işə başlamazdan əvvəl (5 dəqiqə)

**Məqsəd:** repo sağlamdırmı, governance pozulmayıb ki, işə başlayasan.

1. SoT yolunu bir dəfə export et:

```bash
export SOT_PATH="./docs/oculus/DOC-01 — SSOT Charter (Single Source of Truth Governance).md"
```

2. Gündəlik preflight:

```bash
./scripts/preflight.sh "$SOT_PATH"
```

Bu nələri edir:

* tool preflight (`ensure_tools.sh`)
* bootstrap verify (`verify_bootstrap.sh`)
* determinism FS check (`check_determinism_fs.sh`)
* secret scan (`check_no_secrets.sh`)

Əgər bu keçmirsə, həmin gün “implementasiya”ya başlamırsan, əvvəl fix edirsən.

---

## 2) Faza ilə işləmə qaydası (Entry → Work → Closeout)

### 2.1 Faza başlayanda (Entry audit)

**Məqsəd:** “bu fazaya başlamaq olar?” sualını rəsmi cavablandırmaq.

Məsələn, Phase 1-ə girirsən:

```bash
./scripts/phase_entry.sh "$SOT_PATH" PHASE1
```

**Harada?** Repo root-da (Oculus/).
**Nə vaxt?** Faza başladığın gün və ya böyük dəyişikliklərdən sonra.

Əgər FAIL/BLOCKED çıxırsa:

* audit output fayllarına baxırsan:

  * `artifacts/audit/PHASE1/entry_audit.md`
  * `artifacts/audit/PHASE1/entry_audit.json`

və orada yazılan blocker-ləri həll edib yenidən run edirsən.

---

### 2.2 Fazanın içində işləyərkən (artefakt generatorları)

**Məqsəd:** işi sürətləndirmək, SSOT artefaktlarını standart yaratmaq.

Bu generatorlar “work loop” zamanı istifadə olunur.

#### Qərar lazımdırsa → ADR

**Nə vaxt?** storage engine seçimi, repo layout qərarı, dil seçimi kimi “decision” lazım olanda.

```bash
./scripts/new_adr.sh "Choose KG storage engine"
```

**Harada yaranır?**

* `ssot/architecture/ADR-XXX.md`
* `ssot/architecture/ADR_INDEX.md` update

#### Dəyişiklik təklifi lazımdırsa → CR

**Nə vaxt?** SoT, schema, policy, phase plan dəyişəcəkdisə.

```bash
./scripts/new_cr.sh "Update phase gates for Phase 1" Proposed
```

**Harada yaranır?**

* `ssot/change_control/CR-XXX.md`
* `ssot/change_control/CR_INDEX.md` update

#### Açıq sual varsa → OQ

**Nə vaxt?** qərar vermək üçün məlumat çatışmır, bloklayır.

```bash
./scripts/new_oq.sh "Choose MVP language (Go/Python/JS/Rust)" "Tural"
```

**Harada?**

* `ssot/open_questions/OQ-XXX.md`
* `ssot/open_questions/OQ_INDEX.md`

#### Risk qeyd etmək lazımdırsa → RISK

**Nə vaxt?** S0/S1 risk görürsən (secrets, determinism, data loss).

```bash
./scripts/new_risk.sh "Secret leakage via artifacts" S0
```

**Harada?**

* `ssot/risks/RISK-XXX.md`
* `ssot/risks/RISK_INDEX.md`

#### İş planını rəsmi etmək lazımdırsa → TASK

**Nə vaxt?** hər real iş parçasını “track” etmək üçün.

```bash
./scripts/new_task.sh "Define KG Schema v0.1" PHASE1 P0 Tural
```

**Harada?**

* `ssot/tasks/TASK-XXX-*.md`
* `ssot/tasks/TASK_INDEX.md`
* `docs/TASKS.md` (user-facing backlog)

#### Schema version çıxarırsansa → new_schema

**Nə vaxt?** data model / KG schema / config schema versiya çıxaranda.

```bash
./scripts/new_schema.sh "KG Schema" 0.1
```

**Harada?**

* `ssot/schemas/KG-SCHEMA-0.1.md` (ad avtomatik formalaşır)
* `ssot/schemas/SCHEMA_REGISTRY.md` update

#### Spec yazırsansa → SPEC

**Nə vaxt?** subsystem spec, CLI contract spec, indexer spec, TUI spec.

```bash
./scripts/new_spec.sh "KG Indexer MVP Spec"
```

**Harada?**

* `ssot/specs/SPEC-XXX-*.md`
* `ssot/specs/SPEC_INDEX.md`

#### Correctness invariant təyin edirsənsə → INV

**Nə vaxt?** “həmişə doğru olmalıdır” qaydası (no silent egress, stable ordering).

```bash
./scripts/new_invariant.sh "No silent egress"
```

**Harada?**

* `ssot/invariants/INV-XXX-*.md`
* `ssot/invariants/INV_INDEX.md`

#### Test planı / golden snapshot → TESTCASE

**Nə vaxt?** determinism və correctness testləri planlayanda.

```bash
./scripts/new_testcase.sh "KG index snapshot determinism" snapshot PHASE1 TASK-010
```

**Harada?**

* `ssot/tests/TC-XXX-*.md`
* `ssot/tests/TEST_INDEX.md`

#### Ops proseduru lazımdırsa → RUNBOOK

**Nə vaxt?** “bu işi necə edirik?” (incident, release, audit, CI).

```bash
./scripts/new_runbook.sh "How to run phase entry audits locally"
```

**Harada?**

* `ssot/runbooks/RUNBOOK-XXX-*.md`
* `ssot/runbooks/RUNBOOK_INDEX.md`

---

### 2.3 Fazanı bitirəndə (Closeout audit)

**Məqsəd:** “faza həqiqətən hazırdırmı?” sualını rəsmi cavablandırmaq.

```bash
./scripts/phase_closeout.sh "$SOT_PATH" PHASE1
```

**Nə vaxt?**

* fazanın deliverable-ları tamamlananda
* release gate yaxınlaşanda
* böyük PR-lardan əvvəl

Closeout FAIL olsa: audit sənə “nə çatmır”ı dəqiq deyir.

---

## 3) Toplu auditlər (status matrisi üçün)

### Bütün fazalar üzrə Entry status

**Nə vaxt?** repo böyük dəyişiklikdən sonra, “hardening”dən əvvəl.

```bash
./scripts/entry_all.sh "$SOT_PATH"
```

### Bütün fazalar üzrə Closeout status

**Nə vaxt?** “progress dashboard” kimi, hansı fazalar blokludur görmək üçün.

```bash
./scripts/closeout_all.sh "$SOT_PATH"
```

Qeyd: implementasiya olmayan fazalar closeout-da BLOCKED çıxması normaldır.

---

## 4) Git və hook-lar (opsional, amma real işdə çox faydalı)

### Repo git deyilsə (warning çıxırdı)

**Nə vaxt?** artıq ciddi workflow başlayanda.

```bash
./scripts/init_git_safe.sh
```

### Pre-commit checks aktivləşdirmək

**Nə vaxt?** governance pozulmasın deyə.

```bash
./scripts/install_githooks.sh
```

Bundan sonra commit zamanı avtomatik:

* `preflight` işləyəcək (SOT_PATH set olmalıdır)

---

## 5) Şablonları bir dəfəlik qurmaq

**Nə vaxt?** repo yeni qurulanda və ya template-lər yoxdursa.

```bash
./scripts/init_ssot_templates.sh
```

Bu yalnız “yoxdursa yaradır”, var olanı dəyişmir.

---

## 6) Praktik “Nə zaman hansını istifadə edim?” xəritəsi

* **Repo sağlamlığı**: `preflight.sh`
* **Faza başlama qərarı**: `phase_entry.sh`
* **Faza bitirmə qərarı**: `phase_closeout.sh`
* **Qərar sənədi**: `new_adr.sh`
* **SoT/policy/schema dəyişiklik prosesi**: `new_cr.sh`
* **Cavabsız sual**: `new_oq.sh`
* **Risk qeydiyyatı**: `new_risk.sh`
* **İş parçası/backlog**: `new_task.sh`
* **Schema versiyası**: `new_schema.sh`
* **Spec yazısı**: `new_spec.sh`
* **Invariant**: `new_invariant.sh`
* **Test planı / snapshot**: `new_testcase.sh`
* **Operational prosedur**: `new_runbook.sh`


