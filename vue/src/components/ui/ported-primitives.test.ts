import fs from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'

const uiRoot = path.resolve(import.meta.dirname)
const indexSource = fs.readFileSync(path.join(uiRoot, 'index.ts'), 'utf8')

const PORTED_FAMILIES = [
  'accordion',
  'alert-dialog',
  'aspect-ratio',
  'avatar',
  'button-group',
  'carousel',
  'code-block',
  'combobox',
  'context-menu',
  'dialog',
  'drawer',
  'empty',
  'field',
  'form',
  'hover-card',
  'input-group',
  'input-otp',
  'item',
  'kbd',
  'native-select',
  'navigation-menu',
  'number-field',
  'pin-input',
  'questionnaire',
  'radio-group',
  'range-calendar',
  'resizable',
  'sidebar',
  'slider',
  'sonner',
  'stepper',
  'tags-input',
  'trace',
]

function walkFiles(dir: string): string[] {
  const out: string[] = []
  for (const ent of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, ent.name)
    if (ent.isDirectory()) out.push(...walkFiles(full))
    else if (/\.(vue|ts)$/.test(ent.name)) out.push(full)
  }
  return out
}

describe('ported shadcn-vue compound primitives', () => {
  it('exports all 33 newly ported families from ui/index.ts', () => {
    for (const name of PORTED_FAMILIES) {
      expect(fs.existsSync(path.join(uiRoot, name, 'index.ts'))).toBe(true)
      expect(indexSource).toContain(`export * from './${name}'`)
    }
  })

  it('has no leftover upstream registry or cn bare imports', () => {
    for (const name of PORTED_FAMILIES) {
      for (const file of walkFiles(path.join(uiRoot, name))) {
        const src = fs.readFileSync(file, 'utf8')
        expect(src, file).not.toMatch(/from\s+["']cn["']/)
        expect(src, file).not.toMatch(/from\s+["']@\/registry\//)
        expect(src, file).not.toMatch(/from\s+["']@\/lib\//)
      }
    }
  })

  it('has no duplicate barrel export symbols across compound families', () => {
    const allFamilies = [
      'attachment',
      'bubble',
      'collapsible',
      'marker',
      'message',
      'message-scroller',
      'spinner',
      ...PORTED_FAMILIES,
    ]
    const seen = new Map<string, string>()
    const collisions: string[] = []

    for (const dir of allFamilies) {
      const idx = fs.readFileSync(path.join(uiRoot, dir, 'index.ts'), 'utf8')
      const re = /export\s+(?:type\s+)?(?:\{([^}]+)\}|const\s+(\w+)|function\s+(\w+)|interface\s+(\w+))/g
      let match: RegExpExecArray | null
      while ((match = re.exec(idx))) {
        const names: string[] = []
        if (match[1]) {
          for (const part of match[1].split(',')) {
            const clean = part.replace(/^\s*type\s+/, '').trim()
            if (!clean) continue
            const asMatch = clean.match(/\bas\s+(\w+)$/)
            names.push(asMatch ? asMatch[1] : clean.split(/\s+/)[0])
          }
        } else if (match[2] || match[3] || match[4]) {
          names.push(match[2] || match[3] || match[4])
        }
        for (const symbol of names) {
          if (seen.has(symbol)) collisions.push(`${symbol}: ${seen.get(symbol)} vs ${dir}`)
          else seen.set(symbol, dir)
        }
      }
    }

    expect(collisions).toEqual([])
  })

  it('defines monochrome sidebar tokens in styles/tokens.css', () => {
    const tokens = fs.readFileSync(path.resolve(uiRoot, '../../styles/tokens.css'), 'utf8')
    expect(tokens).toContain('--color-sidebar:')
    expect(tokens).toContain('--sidebar:')
    expect(tokens).toContain('--sidebar-foreground:')
    expect(tokens).toContain('--sidebar-border:')
    expect(tokens).toContain('animate-accordion-down')
  })
})
