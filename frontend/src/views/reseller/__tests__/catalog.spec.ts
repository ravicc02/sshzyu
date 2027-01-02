import { describe, expect, it } from 'vitest'
import { effectiveRule, mergeRule, project, tokenPrice, type CatalogRow, type Rule } from '../catalog'

describe('reseller catalog draft pricing', () => {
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
