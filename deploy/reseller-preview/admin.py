"""Reseller panel operations for the local fixture."""
import copy
import re
from urllib.parse import urlencode
from ledger import DB, FEE, GROUPS, Error, balance, code, detail, domain, new_id, number, public_code, require, save, stamp, summary, tenant

DOMAIN = re.compile(r'(?=.{1,253}$)(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9][a-z0-9-]{0,61}[a-z0-9]$')


def groups_available(groups, rates, allowed=None):
    return [dict(id=g['id'], name=g['name'], platform=g['platform'], take=rates.get(str(g['id']), g['rate_multiplier']),
                 retail=rates.get(str(g['id']), g['rate_multiplier']))
            for g in groups if g.get('status') == 'active' and g.get('subscription_type') == 'standard'
            and (not g.get('is_exclusive') or g['id'] in (allowed or []))]


def update_rates(t, body, field):
    rates = body.get('rates', {})
    changes = [(g, number(rates[str(g['id'])], zero=field=='take')) for g in t['groups'] if str(g['id']) in rates]
    for g, rate in changes:
        if g[field] != rate and field == 'take':
            t['changes'].insert(0, dict(group=g['name'], before=g[field], after=rate, time=stamp()))
        g[field] = rate
    if field == 'retail':
        t['priced'] = True


def view(t, identity):
    if identity and t and t['scope'] == 'sub':
        return detail({**t, 'base': identity['balance']})
    return detail(t) if t else None


def panel(handler, path, method, q, b):
    scope, u = handler.panel_identity()
    tid = ('D-' if scope == 'demo' else 'T-') + str(u['id'])
    t = DB['tenants'].get(tid)
    if path == '/me' and method == 'GET':
        return dict(balance=u['balance'], fee=FEE, tenant=view(t, u))
    if path == '/unlock' and method == 'POST':
        if t is None:
            require(u['balance'] >= FEE, '主余额不足 50，暂不能解锁。', 409)
            gs = GROUPS if scope == 'demo' else groups_available(handler.sub('/groups/available'), handler.sub('/groups/rates') or {}, u.get('allowed_groups'))
            t = tenant(u, scope, FEE, gs)
            DB['tenants'][tid] = t
            save()
        return dict(balance=u['balance'], fee=FEE, tenant=view(t, u))
    if path.startswith('/admin/'):
        require(u['role'] == 'admin', '只有管理员可以访问。', 403)
        return admin(handler, path[7:], method, q, b, scope)
    require(t is not None, '请先开通代理。', 403)
    if path == '/brand' and method == 'PUT':
        logo = str(b.get('logo', ''))
        require(not logo or (len(logo) <= 620000 and re.fullmatch(r'data:image/(?:png|jpeg|webp);base64,[A-Za-z0-9+/=]+', logo)),
                'Logo 支持 PNG、JPEG 或 WebP，最大 450 KB。')
        t['brand'] = {k: str(b.get(k, '')).strip()[:(600 if k == 'announcement' else 120)] for k in ('name','announcement','qq','wechat','email')}
        t['brand']['logo'] = logo
    elif path == '/pricing' and method == 'PUT':
        update_rates(t, b, 'retail')
    elif path == '/domains' and method == 'POST':
        host = str(b.get('host', '')).strip().lower().rstrip('.')
        require(DOMAIN.fullmatch(host) and host != 'reseller.localhost' and host != 'sshzyu.com' and not host.endswith('.sshzyu.com'),
                '请输入有效的自定义域名，例如 shop.example.com。')
        require(not any(d['host'] == host for item in DB['tenants'].values() for d in item['domains']), '该域名已提交绑定。', 409)
        require(len(t['domains']) < 2, '请先处理当前的域名变更。', 409)
        t['domains'].append(domain(host))
    elif path == '/domains/verify' and method == 'POST':
        d = next((d for d in t['domains'] if d['host'] == b.get('host')), None)
        require(d is not None, '绑定记录不存在。', 404)
        if d['status'] == 'pending':
            d.update(status='issuing', verified=stamp())
    elif path == '/domains' and method == 'DELETE':
        require(not (len(t['domains']) > 1 and any(d['host'] == b.get('host') and d['status'] == 'active' for d in t['domains'])
                     and not any(d['host'] != b.get('host') and d['status'] == 'active' for d in t['domains'])),
                '请先验证新域名，再解绑当前域名。', 409)
        t['domains'] = [d for d in t['domains'] if d['host'] != b.get('host')]
    elif path == '/codes/sold' and method == 'POST':
        item = next((c for c in DB['codes'] if c['allocated'] == tid and c['code'] == b.get('code')), None)
        require(item and item['state'] == 'stock', '只能标记库存兑换码。', 409)
        item['state'] = 'sold'
    else:
        raise Error('该演示接口不存在。', 404)
    save()
    return view(t, u)


def admin(handler, path, method, q, b, scope):
    ts = {tid: t for tid, t in DB['tenants'].items() if t['scope'] == scope}
    codes = [c for c in DB['codes'] if c['allocated'] in ts]
    if method == 'GET':
        if path == 'tenants':
            return [summary(t) for t in ts.values()]
        if path == 'candidates':
            term = q.get('search', '')
            users = DB['owners'] if scope == 'demo' else handler.sub('/admin/users?' + urlencode(dict(page=1,page_size=30,search=term)))['items']
            active = {t['owner'] for t in ts.values()}
            choices = [dict(id=u['id'], email=u['email'], name=u['username'] or u['email'], balance=u['balance'])
                       for u in users if u['id'] not in active and term.lower() in (u['email'] + ' ' + u['username']).lower()]
            return choices
        if path == 'groups':
            if scope == 'demo':
                return GROUPS
            uid = int(q.get('user', '0'))
            require(uid > 0, '请选择现有账号。')
            owner = handler.sub(f'/admin/users/{uid}')
            return groups_available(handler.sub('/admin/groups?page=1&page_size=100')['items'], owner.get('group_rates') or {}, owner.get('allowed_groups'))
        if path == 'codes':
            return [public_code(c) for c in codes]
        if path == 'stats':
            def within(date):
                return bool(date) and q.get('start', '') <= date[:10] <= q.get('end', '9999')
            rows = []
            for t in ts.values():
                issued = [c for c in codes if c['allocated'] == t['id'] and within(c['issued'])]
                logs = [r for r in t['usage'] if within(r['created_at'])]
                rows.append({**summary(t), 'debit': sum(r['debit'] for r in logs), 'requests': len(logs),
                             'redeemed': sum(c['face'] for c in issued if c['used'] and c['used'][:10] <= q.get('end', '9999')),
                             'issued': sum(c['face'] for c in issued),
                             'distributed': sum(r['value'] for r in t['sales'] if within(r['time']))})
            return sorted(rows, key=lambda x:x['debit'], reverse=True)
        if path.startswith('tenants/'):
            t = ts.get(path.split('/')[1])
            require(t is not None, '找不到该代理。', 404)
            if scope == 'sub':
                return view(t, handler.sub(f"/admin/users/{t['owner']}"))
            return detail(t)
    require(method == 'POST', '该演示接口不存在。', 404)
    if path == 'tenants':
        uid = int(b.get('user', 0))
        require(uid > 0 and not any(t['owner'] == uid for t in ts.values()), '请选择尚未开通的账号。', 409)
        u = next((u for u in DB['owners'] if u['id'] == uid), None) if scope == 'demo' else handler.sub(f'/admin/users/{uid}')
        require(u is not None, '找不到该账号。', 404)
        fee = 0 if b.get('waive') else FEE
        require(u['balance'] >= fee, '账号余额不足以支付解锁费。', 409)
        gs = GROUPS if scope == 'demo' else groups_available(handler.sub('/admin/groups?page=1&page_size=100')['items'], u.get('group_rates') or {}, u.get('allowed_groups'))
        t = tenant(u, scope, fee, gs, '管理员代开' if fee else '管理员免收')
        t['minimum'] = number(b['minimum'], zero=True) if b.get('minimum') not in ('', None) else None
        update_rates(t, b, 'take')
        DB['tenants'][t['id']] = t
    elif path == 'codes/void':
        selected = [c for c in codes if c['state'] in ('stock','sold') and
                    (c['code'] == b.get('code') or c['batch'] == b.get('batch') and c['allocated'] == b.get('tenant'))]
        require(selected, '没有可作废的未兑换码。', 409)
        for c in selected:
            c['state'] = 'void'
        save()
        return len(selected)
    else:
        t = ts.get(b.get('tenant'))
        require(t is not None, '找不到该代理。', 404)
        if path == 'codes':
            require(t['status'] != 'sealed', '封停代理不可发码。', 409)
            count, face = number(b.get('count')), number(b.get('face'))
            require(count.is_integer() and count <= 100, '每批可发 1 到 100 张。')
            batch = 'P-' + str(new_id())
            items = [code(t, face, batch) for _ in range(int(count))]
            DB['codes'][0:0] = items
            save()
            return items
        if path == 'status':
            state = b.get('status')
            require(state in ('active','paused','sealed'), '无效状态。')
            t['status'] = state
            if state == 'sealed':
                for c in codes:
                    if c['allocated'] == t['id'] and c['state'] in ('stock','sold'):
                        c['state'] = 'void'
        elif path == 'rates':
            update_rates(t, b, 'take')
        else:
            raise Error('该演示操作不存在。', 404)
    save()
    return detail(t)
