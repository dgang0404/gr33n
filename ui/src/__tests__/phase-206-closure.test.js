/**
 * Phase 206 — docs/plans archive migration closure.
 */
import { describe, it, expect } from 'vitest'
import { execSync } from 'node:child_process'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'

const repoRoot = join(process.cwd(), '..')
const plansDir = join(repoRoot, 'docs/plans')
const archiveDir = join(plansDir, 'archive')

const HUBS_AT_TOP = [
  'product_backlog_operator_runtime.plan.md',
  'pre_development_gaps_index.plan.md',
  'phase_84_100_master_roadmap.plan.md',
  'phase_68_73_spa_workspace_roadmap.plan.md',
  'farmer_ux_roadmap_40_plus.plan.md',
  'phase_53_59_roadmap.plan.md',
  'phase_173_177_today_excellence_roadmap.plan.md',
  'phase_205_pre_existing_test_debt.plan.md',
  'phase_206_docs_plans_archive_migration.plan.md',
]

/** Active feature plans still at repo root (natural-farming arc + federation test). */
const ACTIVE_FEATURE_AT_TOP = [
  'phase_207_natural_farming_studio.plan.md',
  'phase_208_natural_farming_process_knowledge.plan.md',
  'phase_209_natural_farming_studio_ui.plan.md',
  'phase_210_natural_farming_guardian_integration.plan.md',
  'phase_211_natural_farming_switchover_commons.plan.md',
  'phase_211_01_nf_studio_declutter.plan.md',
  'phase_211_02_recipe_formula_history.plan.md',
  'phase_211_05_recipe_outcome_insights.plan.md',
  'phase_211_06_guardian_smoke_reliability.plan.md',
  'phase_211_07_guardian_pending_e2e.plan.md',
  'phase_212_dual_farm_federation_test.plan.md',
  'phase_213_ci_keep_green.plan.md',
  'phase_218_first_live_tent.plan.md',
  'phase_219_local_wifi_socket_integration.plan.md',
  'phase_220_device_key_access.plan.md',
  'phase_221_account_tenant_security.plan.md',
  'phase_222_runtime_hardening.plan.md',
  'phase_223_actuator_safety.plan.md',
  'phase_224_service_migration_reliability.plan.md',
  'phase_225_reusable_deployment_docs.plan.md',
]

const ALLOWED_AT_TOP = [...HUBS_AT_TOP, ...ACTIVE_FEATURE_AT_TOP]

describe('Phase 206 — docs/plans archive migration', () => {
  it('ships the inventory and migration scripts', () => {
    expect(existsSync(join(repoRoot, 'scripts/docs-plans-archive-inventory.mjs'))).toBe(true)
    expect(existsSync(join(repoRoot, 'scripts/migrate-plans-to-archive.mjs'))).toBe(true)
  })

  it('keeps only hub + active feature plans at docs/plans/ root', () => {
    const rootPlans = readdirSync(plansDir).filter((n) => n.endsWith('.plan.md')).sort()
    expect(rootPlans).toEqual([...ALLOWED_AT_TOP].sort())
  })

  it('moved shipped plans into docs/plans/archive/', () => {
    const archiveCount = readdirSync(archiveDir).filter((n) => n.endsWith('.plan.md')).length
    expect(archiveCount).toBeGreaterThanOrEqual(190)
  })

  it('inventory batch A is empty after migration', () => {
    const out = execSync('node scripts/docs-plans-archive-inventory.mjs --batch=A', {
      cwd: repoRoot,
      encoding: 'utf8',
    })
    expect(out.trim()).toBe('')
  }, 30000)

  it('archive README documents Phase 206 and hub exclusions', () => {
    const readme = readFileSync(join(archiveDir, 'README.md'), 'utf8')
    expect(readme).toContain('Phase 206')
    expect(readme).toContain('phase_68_73_spa_workspace_roadmap')
  })

  it('plan is marked shipped with acceptance criteria met', () => {
    const plan = readFileSync(join(plansDir, 'phase_206_docs_plans_archive_migration.plan.md'), 'utf8')
    expect(plan).toContain('**Status:** shipped')
    expect(plan).toContain('status: completed')
  })
})
