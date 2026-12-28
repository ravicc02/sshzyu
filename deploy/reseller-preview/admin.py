"""Reseller panel operations for the local fixture."""
import re
from urllib.parse import urlencode
from recharge import recharge_url
from ledger import (
    DB, FEE, DEFAULT_MINIMUM, Error, amount, balance, check_opening, code, decorate_rates, demo_groups,
    detail, distribution, domain, new_id, number, public_code, require, reserve, save, stamp, summary, tenant,
)

DOMAIN = re.compile(r'(?=.{1,253}$)(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9][a-z0-9-]{0,61}[a-z0-9]$')


def groups_available(groups, rates, owner=None):
    return [dict(id=g['id'], name=g['name'], platform=g['platform'], take=rate, retail=rate)
            for g in groups
            if g.get('status') == 'active' and g.get('subscription_type') == 'standard'
            and (owner is None or (not g.get('is_exclusive') and not owner.get('restrict_public_groups'))
                 or g['id'] in (owner.get('allowed_groups') or []))
            for rate in [rates.get(str(g['id']), g['rate_multiplier'])]]


def admin_owner(handler, scope, uid):
    owner = (next((u for u in DB['owners'] if u['id'] == uid), None) if scope == 'demo'
             else handler.sub(f'/admin/users/{uid}'))
    require(owner is not None, '找不到该账号。', 404)
    return owner


def account_groups(handler, scope, owner, admin=False):
    if scope == 'demo':
        return demo_groups(owner)
    if admin:
        return groups_available(handler.sub('/admin/groups/all'), owner.get('group_rates') or {}, owner)
    return groups_available(handler.sub('/groups/available'), handler.sub('/groups/rates') or {})


def requested_rates(groups, body):
    rates = body.get('rates', {})
    require(isinstance(rates, dict), '分组倍率格式无效。')
    allowed = {str(g['id']): g for g in groups}
    require(rates.keys() <= allowed.keys(), '分组配置已变更，请刷新后重试。', 409)
    return {gid: number(rate) for gid, rate in rates.items()}


def set_account_rates(handler, t, owner, groups, body):
    rates = requested_rates(groups, body)
    changes = {str(g['id']): rates[str(g['id'])] for g in groups
               if str(g['id']) in rates and rates[str(g['id'])] != g['take']}
    if not changes:
        return groups
    if t['scope'] == 'demo':
        owner.setdefault('group_rates', {}).update(changes)
        updated = demo_groups(owner)
    else:
        uid = owner['id']
        path = f'/admin/users/{uid}'
        handler.sub(path, 'PUT', {'group_rates': changes})
        # The existing Sub handler can return success even when syncing rates
        # fails. Confirm the account was updated before recording success.
        observed = handler.sub(path).get('group_rates') or {}
        require(all(observed.get(gid) == rate for gid, rate in changes.items()),
                'Sub 账号倍率未能全部写入，请刷新账号配置后重试。', 502)
        updated = [{**g, 'take': changes[str(g['id'])], 'retail': changes[str(g['id'])]}
                   if str(g['id']) in changes else g for g in groups]
    t['changes'][0:0] = [dict(group=g['name'], before=g['take'], after=changes[str(g['id'])], time=stamp())
                         for g in groups if str(g['id']) in changes]
    return updated


def wallet_view(t, owner):
    # The existing Sub balance is the funding source. All preview charges and
    # credits are isolated from the real Sub wallet.
    return {**t, 'base': owner['balance']} if t['scope'] == 'sub' else t


def view(t, owner, groups):
    return detail(wallet_view(t, owner), decorate_rates(t, groups))


def panel(handler, path, method, q, b):
    scope, u = handler.panel_identity()
    tid = ('D-' if scope == 'demo' else 'T-') + str(u['id'])
    t = DB['tenants'].get(tid)
    if path.startswith('/admin/'):
        require(u['role'] == 'admin', '只有管理员可以访问。', 403)
        return admin(handler, path[7:], method, q, b, scope)
    require(u['role'] == 'user', '代理工作台仅对代理账号开放。', 403)
    if path in ('/me', '/unlock') and method == ('GET' if path == '/me' else 'POST'):
        if t is None and path == '/unlock':
            check_opening(u, FEE, DEFAULT_MINIMUM)
            t = tenant(u, scope, FEE, account_groups(handler, scope, u))
            DB['tenants'][tid] = t
            save()
        groups = account_groups(handler, scope, u) if t else []
        return dict(balance=u['balance'], fee=FEE, minimum=DEFAULT_MINIMUM, tenant=view(t, u, groups) if t else None)
    require(t is not None, '请先开通代理。', 403)
    groups = account_groups(handler, scope, u)
    if path == '/brand' and method == 'PUT':
        logo = str(b.get('logo', ''))
        require(not logo or (len(logo) <= 620000 and re.fullmatch(r'data:image/(?:png|jpeg|webp);base64,[A-Za-z0-9+/=]+', logo)),
                'Logo 支持 PNG、JPEG 或 WebP，最大 450 KB。')
        url = recharge_url(b.get('rechargeUrl', t['brand'].get('rechargeUrl', '')))
        t['brand'] = {k: str(b.get(k, '')).strip()[:(600 if k == 'announcement' else 120)] for k in ('name','announcement','qq','wechat','email')}
        t['brand'].update(logo=logo, rechargeUrl=url)
    elif path == '/pricing' and method == 'PUT':
        rates = requested_rates(groups, b)
        for g in groups:
            rate = rates.get(str(g['id']))
            if rate is not None:
                require(rate >= g['take'], f"{g['name']}的零售倍率不能低于拿货倍率 {g['take']}×。", 409)
        require(bool(rates), '没有可保存的零售倍率。')
        t['retail_rates'].update(rates)
        t['priced'] = True
    elif path == '/domains' and method == 'POST':
        host = str(b.get('host', '')).strip().lower().rstrip('.')
        require(DOMAIN.fullmatch(host) and host not in ('reseller.localhost', 'checkout.localhost', 'sshzyu.com') and not host.endswith('.sshzyu.com'),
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
    return view(t, u, groups)


def admin(handler, path, method, q, b, scope):
    ts = {tid: t for tid, t in DB['tenants'].items() if t['scope'] == scope}
    codes = [c for c in DB['codes'] if c['allocated'] in ts]

    def summary_for(t):
        owner = admin_owner(handler, scope, t['owner'])
        return summary(wallet_view(t, owner))
    if method == 'GET':
        if path == 'tenants':
            return [summary_for(t) for t in ts.values()]
        if path == 'candidates':
            term = q.get('search', '')
            users = DB['owners'] if scope == 'demo' else handler.sub('/admin/users?' + urlencode(dict(page=1,page_size=30,search=term)))['items']
            active = {t['owner'] for t in ts.values()}
            choices = [dict(id=u['id'], email=u['email'], name=u['username'] or u['email'], balance=u['balance'])
                       for u in users if u['id'] not in active and u['role'] == 'user' and u['status'] == 'active'
                       and term.lower() in (u['email'] + ' ' + (u['username'] or '')).lower()]
            return choices
        if path == 'groups':
            uid = int(q.get('user', '0'))
            require(uid > 0, '请选择现有账号。')
            owner = admin_owner(handler, scope, uid)
            return account_groups(handler, scope, owner, admin=True)
        if path == 'codes':
            return [public_code(c) for c in codes]
        if path == 'stats':
            def within(date):
                return bool(date) and q.get('start', '') <= date[:10] <= q.get('end', '9999')
            rows = []
            for t in ts.values():
                issued = [c for c in codes if c['allocated'] == t['id'] and within(c['issued'])]
                logs = [r for r in t['usage'] if within(r['created_at'])]
                rows.append({**summary_for(t), 'debit': sum(r['debit'] for r in logs), 'requests': len(logs),
                             'redeemed': sum(c['face'] for c in issued if c['used'] and c['used'][:10] <= q.get('end', '9999')),
                             'issued': sum(c['face'] for c in issued),
                             'distributed': distribution(logs)})
            return sorted(rows, key=lambda x:x['debit'], reverse=True)
        if path.startswith('tenants/'):
            t = ts.get(path.split('/')[1])
            require(t is not None, '找不到该代理。', 404)
            owner = admin_owner(handler, scope, t['owner'])
            return view(t, owner, account_groups(handler, scope, owner, admin=True))
    require(method == 'POST', '该演示接口不存在。', 404)
    if path == 'tenants':
        uid = int(b.get('user', 0))
        require(uid > 0 and not any(t['owner'] == uid for t in ts.values()), '请选择尚未开通的账号。', 409)
        u = admin_owner(handler, scope, uid)
        require(u['role'] == 'user' and u['status'] == 'active', '只能为正常的普通账号开通代理。', 409)
        fee = 0 if b.get('waive') else FEE
        minimum = amount(number(b['minimum'], zero=True)) if b.get('minimum') not in ('', None) else None
        check_opening(u, fee, minimum)
        gs = account_groups(handler, scope, u, admin=True)
        t = tenant(u, scope, fee, gs, '管理员代开' if fee else '管理员免收')
        t['minimum'] = minimum
        gs = set_account_rates(handler, t, u, gs, b)
        t['retail_rates'] = {str(g['id']): max(g['retail'], g['take']) for g in gs}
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
        u = admin_owner(handler, scope, t['owner'])
        gs = account_groups(handler, scope, u, admin=True)
        if path == 'status':
            state = b.get('status')
            require(state in ('active','paused','sealed'), '无效状态。')
            if state == 'active':
                require(balance(wallet_view(t, u)) > reserve(t), '主余额未高于保留门槛，充值后才能恢复。', 409)
            t['status'] = state
            if state == 'sealed':
                for c in codes:
                    if c['allocated'] == t['id'] and c['state'] in ('stock','sold'):
                        c['state'] = 'void'
        elif path == 'rates':
            gs = set_account_rates(handler, t, u, gs, b)
        elif path == 'minimum':
            t['minimum'] = amount(number(b.get('minimum'), zero=True))
        else:
            raise Error('该演示操作不存在。', 404)
    save()
    return view(t, u, gs)
