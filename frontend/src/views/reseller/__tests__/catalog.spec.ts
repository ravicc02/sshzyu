import { describe, expect, it } from 'vitest'
import { effectiveRule, mergeRule, project, tokenPrice, type CatalogRow, type Rule, type Patch, type Preview } from '../catalog'
import { accessEnabled, changeAccess, changeScope, changedRules, editProblem, normalizeEdit, ruleLabel, writePatch } from '../catalogEdits'

describe('reseller catalog inline pricing', () => {
  const dynamic:Rule={unit:'token',kind:'percent',value:'25'}
  it('keeps a fixed rate fixed, but recalculates dynamic margins', () => {
    expect(project('0.12',dynamic)).toMatchObject({price:'0.15',margin:'0.03',markup:'25%'})
    expect(project('0.16',dynamic)?.price).toBe('0.2')
    expect(project('0.16',{unit:'token',kind:'multiplier',value:'0.15'})?.below).toBe(true)
    expect(project('0',dynamic)?.markup).toBe('—')
  })
  it('keeps image, task and second amounts separate, including small decimals', () => {
    expect(project('0.08',{unit:'image',kind:'add',value:'0.02'})?.price).toBe('0.1')
    expect(project('1.5',{unit:'request',kind:'add',value:'0.30'})?.price).toBe('1.8')
    expect(project('0.06',{unit:'second',kind:'add',value:'0.01'})?.price).toBe('0.07')
    expect(project('0.0000000012',{unit:'image',kind:'add',value:'0.0000000001'})?.price).toBe('0.0000000013')
    expect(tokenPrice('10','1.2')).toBe('12')
  })
  it('applies one matching rule and clears one spec without replacing other items', () => {
    const group={rules:[dynamic],take:'1',legacy:'1.2',priced:true} as CatalogRow
    const fine:Rule={unit:'token',kind:'multiplier',model:'Media',spec:'2K',value:'1.6'}
    const changes=mergeRule([],fine)
    expect(effectiveRule(group,changes,'token','media','2k').value).toBe('1.6')
    expect(effectiveRule(group,changes,'token','media','4K')).toEqual(dynamic)
    expect(effectiveRule(group,changes,'image','media','2K').value).toBe('1.2')
    expect(effectiveRule(group,[...changes,{...fine,kind:'clear'}],'token','media','2K')).toEqual(dynamic)
  })
})

describe('catalog checkbox and save', () => {
  const group = { id:17, name:'Example', version:'A', scope:'all', mainAllowed:true, authorized:true, listed:true, rules:[] } as unknown as CatalogRow
  it('discards a reversed checkbox, and keeps an independent price change', () => {
    const off = normalizeEdit(group, undefined, {listing:false})
    expect(off).toEqual({group:17,version:'A',listing:false})
    expect(normalizeEdit(group,off,{listing:true})).toBeUndefined()
    const rules = changedRules(group, [], {unit:'image',model:'m',spec:'2K',kind:'add',value:'0.02'})
    const both = normalizeEdit(group,off,{rules})
    expect(normalizeEdit(group,both,{listing:true})).toEqual({group:17,version:'A',rules})
    expect(changedRules(group,rules,{unit:'image',model:'m',spec:'2k',kind:'clear',value:'0'})).toBeUndefined()
  })
  it('permits explicit subsite-only approval and never grants an off group', () => {
    const restricted = {...group,authorized:false,mainAllowed:false,scope:'selected' as const}
    const grant = normalizeEdit(restricted,undefined,changeAccess(restricted,'inherit',true))!
    expect(grant.access).toBe('append')
    expect(editProblem(restricted,grant)).toContain('仅子站')
    expect(editProblem(restricted,{...grant,siteOnly:true})).toBe('')
    expect(accessEnabled({...restricted,scope:'off'},'inherit','append')).toBe(false)
    expect(changeAccess(group,'inherit',false).access).toBe('exclude')
    expect(normalizeEdit(group,undefined,changeScope(group,'all'))).toBeUndefined()
  })
  it('only confirms zero-margin groups on the explicit save', () => {
    const patch:Patch = { operation:'catalog-12345',reason:'operator',edits:[{group:1,version:'A',listing:true},{group:2,version:'B',listing:false},{group:3,version:'C',listing:true}] }
    const impact = {token:'proof',changes:[{group:1,zeroMargin:2},{group:2},{group:3}]} as Preview
    const write = writePatch(patch,impact)
    expect(write.edits.map(e => e.confirmZero)).toEqual([true,undefined,undefined])
    expect(patch.edits.every(e => e.confirmZero == null)).toBe(true)
    expect(write.preview).toBe('proof')
    expect(write.operation).toBe(patch.operation)
  })
  it('labels amounts by actual unit', () => {
    expect(ruleLabel('add','request')).toBe('每次加额')
    expect(ruleLabel('fixed','second')).toBe('每秒固定售价')
    expect(ruleLabel('add','image')).toBe('每张加额')
  })
})
