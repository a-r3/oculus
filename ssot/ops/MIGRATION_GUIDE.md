# Oculus Migration Guide

**Version**: 0.1  
**Last Updated**: 2025-12-29  
**Status**: Draft

---

## Overview

This document provides procedures for migrating Oculus installations, including schema migrations, config changes, and data upgrades.

---

## Schema Migrations

### Knowledge Graph Schema Migrations

Oculus uses a versioned KG schema defined in [`ssot/schemas/SCHEMA_REGISTRY.md`](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/SCHEMA_REGISTRY.md).

#### Schema Version History

| Version | Released | Breaking Changes | Migration Required |
|---------|----------|------------------|-------------------|
| v0.1    | Phase 1  | Initial schema   | N/A               |

#### Future Migration Procedure (when schema changes occur)

1. **Backup existing KG**:
   ```bash
   cp -r .oculus/kg .oculus/kg.backup
   ```

2. **Check schema version**:
   ```bash
   oculus version --schema
   ```

3. **Run migration** (if tool provides migration command):
   ```bash
   oculus migrate --from v0.1 --to v0.2
   ```

4. **Verify migration**:
   ```bash
   oculus index --validate-only
   ```

5. **Rollback if needed**:
   ```bash
   rm -rf .oculus/kg
   mv .oculus/kg.backup .oculus/kg
   ```

---

## Config Schema Migrations

### oculus.yml Config File

Config file schema is versioned. Current version: **v0.1**.

#### Config Version History

| Version | Changes | Migration Steps |
|---------|---------|-----------------|
| v0.1    | Initial config format | N/A |

#### Config Migration Procedure (for future versions)

1. **Backup config**:
   ```bash
   cp oculus.yml oculus.yml.backup
   ```

2. **Check config version**:
   ```bash
   grep '^version:' oculus.yml
   ```

3. **Manual migration** (if no automated migration available):
   - Review CHANGELOG.md for breaking changes
   - Update `oculus.yml` fields according to new schema
   - Validate: `oculus init --validate-config`

4. **Rollback if needed**:
   ```bash
   mv oculus.yml.backup oculus.yml
   ```

---

## Version Upgrade Procedure

### Upgrading Oculus Binary

#### Minor Version Upgrades (e.g., v0.1.0 → v0.1.1)

Minor versions are backward-compatible. No migration required.

1. Download new binary:
   ```bash
   wget https://github.com/$ORG/oculus/releases/download/v0.1.1/oculus_v0.1.1_linux_amd64.tar.gz
   ```

2. Verify checksum:
   ```bash
   sha256sum -c oculus_v0.1.1_linux_amd64.tar.gz.sha256
   ```

3. Replace binary:
   ```bash
   tar -xzf oculus_v0.1.1_linux_amd64.tar.gz
   sudo mv oculus_v0.1.1_linux_amd64 /usr/local/bin/oculus
   ```

4. Verify:
   ```bash
   oculus --version
   ```

#### Major Version Upgrades (e.g., v0.x → v1.x)

Major versions may include breaking changes. **Always review release notes.**

1. **Read release notes**: Check CHANGELOG.md for breaking changes

2. **Backup data**:
   ```bash
   tar -czf oculus_backup_$(date +%Y%m%d).tar.gz .oculus/
   ```

3. **Download and install** new version (same as minor upgrade)

4. **Run migrations** if required (see release notes)

5. **Verify functionality**:
   ```bash
   oculus index
   oculus query deps <test-symbol>
   ```

6. **Rollback if needed**:
   ```bash
   # Restore old binary
   sudo mv /usr/local/bin/oculus.backup /usr/local/bin/oculus
   # Restore old data
   rm -rf .oculus/
   tar -xzf oculus_backup_$(date +%Y%m%d).tar.gz
   ```

---

## Rollback Procedures

### Emergency Rollback

If new version causes issues:

1. **Stop any running processes**:
   ```bash
   pkill -f oculus
   ```

2. **Restore previous binary**:
   ```bash
   sudo mv /usr/local/bin/oculus.v{OLD_VERSION} /usr/local/bin/oculus
   ```

3. **Restore data backup**:
   ```bash
   rm -rf .oculus/
   tar -xzf oculus_backup.tar.gz
   ```

4. **Verify rollback**:
   ```bash
   oculus --version
   oculus index --validate-only
   ```

---

## Data Retention \u0026 Cleanup

### Knowledge Graph Cleanup

To reset KG without losing config:

```bash
rm -rf .oculus/kg
oculus index  # Rebuild from scratch
```

### Full Clean Reinstall

```bash
# Backup config
cp oculus.yml oculus.yml.backup

# Remove all data
rm -rf .oculus/

# Reinstall
oculus init

# Restore config if desired
mv oculus.yml.backup oculus.yml

# Rebuild KG
oculus index
```

---

## Backward Compatibility Guidelines

Oculus follows semantic versioning (SemVer):

- **Patch versions** (v0.1.0 → v0.1.1): Bug fixes only, fully backward-compatible
- **Minor versions** (v0.1.0 → v0.2.0): New features, backward-compatible
- **Major versions** (v0.x → v1.x): Breaking changes, migration required

---

## Support \u0026 Troubleshooting

### Migration Issues

If migration fails:

1. Check logs in `.oculus/logs/`
2. Verify schema versions: `oculus version --schema`
3. Restore backup and retry
4. Report issue: https://github.com/$ORG/oculus/issues

### Version Compatibility Matrix

| Oculus Version | Min Config Version | Min Schema Version |
|----------------|--------------------|--------------------|
| v0.1.x         | v0.1               | v0.1               |

---

## References

- [SCHEMA_REGISTRY.md](file:///home/oem/Documents/Projects/Docs/Oculus/ssot/schemas/SCHEMA_REGISTRY.md) — Schema version history
- [CHANGELOG.md](file:///home/oem/Documents/Projects/Docs/Oculus/CHANGELOG.md) — Release notes and breaking changes
- [INSTALLATION.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/INSTALLATION.md) — Installation procedures
