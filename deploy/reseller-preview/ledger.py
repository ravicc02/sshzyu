"""Balances, customers and usage for the loopback-only simulation."""
from datetime import datetime, timedelta, timezone
from pathlib import Path
import json
import math
import secrets

FILE = Path('/state/preview.json')
FEE = 50
DEFAULT_MINIMUM = 0  # No global reserve is configured for this preview.
DEMO_NEW_OWNER = 1008
ZONE = timezone(timedelta(hours=8))
GROUPS = [
    dict(id=11, name='OpenAI 标准', platform='openai', take=0.8, retail=1.2),
    dict(id=12, name='Claude 高速', platform='anthropic', take=1.05, retail=1.4),
    dict(id=13, name='DeepSeek', platform='deepseek', take=0.65, retail=0.95),
]


class Error(Exception):
    def __init__(self, message, status=400):
        self.message = message
        self.status = status


def require(condition, message, status=400):
    if not condition:
        raise Error(message, status)


def number(value, zero=False):
    require(not isinstance(value, bool), '请输入有效数值。')
    n = float(value)
    require(math.isfinite(n) and (n > 0 or zero and n == 0) and n <= 1e9, '请输入有效数值。')
    return n


def stamp(days=0, minutes=0):
    return (datetime.now(ZONE) - timedelta(days=days, minutes=minutes)).isoformat(timespec='seconds')


def account(uid, name, email, balance, tid=None, role='user', days=0):
    return dict(id=uid, username=name, email=email, balance=balance, tenant_id=tid, role=role,
                status='active', concurrency=5, email_bound=True, allowed_groups=None,
                balance_notify_enabled=False, balance_notify_extra_emails=[],
                created_at=stamp(days), updated_at=stamp(), run_mode='standard')


def domain(host, active=False):
    return dict(host=host, status='active' if active else 'pending', bound=stamp(15 if active else 0),
                expires=stamp(-75) if active else '', token='sshzyu-check-' + secrets.token_hex(6),
                verified=stamp(15) if active else '')


def demo_groups(owner):
    rates = owner.get('group_rates', {})
    return [{**g, 'take': rates.get(str(g['id']), g['take'])} for g in GROUPS]


def tenant(owner, scope, fee, groups, method='自助解锁', days=0):
    return dict(id=('D-' if scope == 'demo' else 'T-') + str(owner['id']), owner=owner['id'], scope=scope,
                name=owner['username'] or '代理 ' + str(owner['id']), email=owner['email'],
                base=owner['balance'], fee=fee, method=method, opened=stamp(days), minimum=None,
                brand=dict(name='', logo='', announcement='', qq='', wechat='', email='', rechargeUrl=''), domains=[],
                retail_rates={str(g['id']): max(g['retail'], g['take']) for g in groups},
                changes=[], status='active', credits=[], usage=[], redemptions=[], priced=False)


def decorate_rates(t, account_groups):
    return [{**g, 'retail': retail, 'available': retail >= g['take'] > 0}
            for g in account_groups
            for retail in [t['retail_rates'].get(str(g['id']), max(g['retail'], g['take']))]]


def live_demo_groups(t, owners=None):
    owner = next(u for u in (DB['owners'] if owners is None else owners) if u['id'] == t['owner'])
    return decorate_rates(t, demo_groups(owner))


def code(t, face, batch, state='stock', days=0):
    return dict(code='DEMO-' + secrets.token_hex(6).upper(), face=face, batch=batch, allocated=t['id'],
                issued=stamp(days), state=state, customer='', used='', redeemedTenant='')


def api_key(kid, u, group, name, days=0):
    return dict(id=kid, user_id=u['id'], tenant_id=u['tenant_id'], name=name, group_id=group,
                key='sk-demo-' + secrets.token_hex(12), status='active', created_at=stamp(days),
                updated_at=stamp(), last_used_at=None, last_used_ip=None, ip_whitelist=[], ip_blacklist=[],
                quota=0, quota_used=0, quota_tokens=0, quota_tokens_used=0, current_concurrency=0,
                rate_limit_5h=0, rate_limit_1d=0, rate_limit_7d=0, usage_5h=0, usage_1d=0, usage_7d=0)


def amount(value):
    return round(value, 6)


def reserve(t):
    return t['minimum'] if t['minimum'] is not None else DEFAULT_MINIMUM


def wallet(t):
    total = balance(t)
    return dict(balance=total, minimum=reserve(t), spendable=amount(max(0, total - reserve(t))))


def check_opening(owner, fee, minimum):
    threshold = DEFAULT_MINIMUM if minimum is None else minimum
    require(amount(owner['balance'] - fee) >= threshold,
            '扣除解锁费后的主余额低于开通门槛，请先充值。', 409)


def prepaid_by_customer(t):
    balances = {}
    for r in t['redemptions']:
        uid = r['user']
        balances[uid] = amount(balances.get(uid, 0) + r['value'])
    for r in t['usage']:
        uid = r['user_id']
        balances[uid] = amount(balances.get(uid, 0) - r['prepaid_consumed'])
    return balances


def realized_margin(retail_cost, debit, prepaid_consumed):
    if retail_cost <= debit or prepaid_consumed <= 0:
        return 0
    return amount((retail_cost - debit) * prepaid_consumed / retail_cost)


def charge(t, u, key, g, official, model, date, tokens):
    require(u['tenant_id'] == key['tenant_id'] == t['id'], '账号和密钥须属于本站。', 403)
    require(status(t) == 'active', '站点已停服或主余额低于服务门槛。', 402)
    require(g['available'], '该分组零售倍率低于当前拿货倍率，暂不可用。', 409)
    cost = amount(official * g['retail'])
    debit = amount(official * g['take'])
    require(u['balance'] >= cost, '客户余额不足。', 402)
    require(amount(balance(t) - debit) >= reserve(t), '主余额不足以支付本次调用并保留最低主余额。', 402)
    prepaid_consumed = amount(min(cost, max(0, prepaid_by_customer(t).get(u['id'], 0))))
    u['balance'] = amount(u['balance'] - cost)
    key['last_used_at'] = date
    t['usage'].insert(0, dict(id=len(t['usage'])+1, user_id=u['id'], tenant_id=t['id'], api_key_id=key['id'],
        created_at=date, model=model, group_id=g['id'], take=g['take'], debit=debit,
        rate_multiplier=g['retail'], total_cost=official, actual_cost=cost,
        prepaid_consumed=prepaid_consumed, margin=realized_margin(cost, debit, prepaid_consumed),
        input_tokens=tokens, output_tokens=tokens//6, cache_creation_tokens=0, cache_read_tokens=0,
        input_cost=round(official * .7, 6), output_cost=round(official * .3, 6), cache_creation_cost=0,
        cache_read_cost=0, image_count=0, stream=False, request_type='sync', billing_type=0,
        billing_mode='token', duration_ms=862, first_token_ms=220, inbound_endpoint='/v1/chat/completions'))


def redeem(t, u, item, date):
    # Allocation records inventory only. The authenticated buyer determines attribution.
    require(u['tenant_id'] == t['id'] and item and item['state'] in ('stock', 'sold'), '兑换码无效或已使用。')
    item.update(state='redeemed', used=date, customer=u['email'], redeemedTenant=u['tenant_id'])
    u['balance'] = amount(u['balance'] + item['face'])
    t['redemptions'].insert(0, dict(time=date, user=u['id'], customer=u['email'], value=item['face'], code=item['code']))


def balance(t):
    return amount(max(0, t['base'] + sum(r['value'] for r in t['credits']) - t['fee'] - sum(r['debit'] for r in t['usage'])))


def status(t):
    if t['status'] != 'active':
        return t['status']
    return 'active' if balance(t) > reserve(t) else 'paused'


def distribution(logs):
    return amount(sum(r['margin'] for r in logs))


def seed():
    owners = [account(1001, '演示管理员', 'admin@preview.test', 866, role='admin'),
              account(1002, '林澄', 'partner@preview.test', 178.6),
              account(1003, '新代理', 'new@preview.test', 168),
              account(1004, '待充值代理', 'low@preview.test', 24),
              account(1005, '竹间科技', 'bamboo@preview.test', 58.2),
              account(1006, '知屿网络', 'island@preview.test', 120),
              account(1007, '远山工作室', 'hills@preview.test', 256)]
    a = tenant(owners[1], 'demo', FEE, demo_groups(owners[1]), days=21)
    a.update(domains=[domain('aurora.localhost', True)], priced=True, minimum=100,
             credits=[dict(time=stamp(12), value=550, note='主站充值')])
    a['brand'].update(name='Aurora API', announcement='支持 OpenAI 与 Anthropic 接入。购买兑换码请联系店铺客服。',
                      email='support@aurora.example', wechat='AuroraStudio')
    b = tenant(owners[4], 'demo', 0, GROUPS, '管理员免收', 17)
    b.update(domains=[domain('bamboo.localhost', True)], minimum=20)
    b['brand'].update(name='竹间 API', rechargeUrl='http://checkout.localhost:8081/__reseller/recharge-demo')
    c = tenant(owners[5], 'demo', 0, GROUPS, '管理员免收', 8)
    c.update(status='paused', domains=[domain('island.localhost', True)])
    c['brand']['name'] = '知屿智能'
    d = tenant(owners[6], 'demo', FEE, GROUPS, days=5)
    d.update(status='sealed')
    people = [account(2001, '林小满', 'customer@preview.test', 0, a['id'], days=14),
              account(2002, '青禾工作室', 'studio@preview.test', 0, a['id'], days=12),
              account(2003, '程安', 'dev@preview.test', 0, a['id'], days=10),
              account(2004, '小竹', 'customer@preview.test', 0, b['id'], days=11),
              account(2005, '鹿野', 'luye@preview.test', 0, a['id'])]
    keys = [api_key(301, people[0], 11, '日常调用', 12), api_key(302, people[0], 12, '内容服务', 9),
            api_key(303, people[1], 12, '工作室', 8), api_key(304, people[2], 13, '分析任务', 7),
            api_key(305, people[3], 11, '竹间服务', 9)]
    codes = []
    for i, face in enumerate([100, 400, 300, 180, 50]):
        t = b if i == 3 else a
        days = [13, 11, 9, 8, 0][i]
        item = code(t, face, 'P-120' + str(i+1), days=days+1)
        redeem(t, people[i], item, stamp(days, 3))
        codes.append(item)
    for i, (k, price, days) in enumerate([(0, 4.1, 6), (0, 3.2, 5), (1, 6.5, 4), (0, 2.7, 3), (2, 36, 3),
                                          (1, 4.8, 2), (3, 26, 2), (4, 45, 1), (0, 7.6, 1), (2, 19.2, 0),
                                          (1, 2.8, 0), (0, 3.2, 0)]):
        key = keys[k]
        buyer = next(u for u in people if u['id'] == key['user_id'])
        shop = b if k == 4 else a
        group = next(g for g in live_demo_groups(shop, owners) if g['id'] == key['group_id'])
        charge(shop, buyer, key, group, price, ['gpt-5.2', 'claude-sonnet-4-5', 'deepseek-chat'][key['group_id']-11],
               stamp(days, (12-i)*4), [7200, 14600, 9500, 4400, 13300, 10800, 8000, 11100, 19200, 10020, 4680, 8260][i])
    for t, face, state in [(a, 50, 'stock'), (a, 50, 'stock'), (a, 100, 'sold'), (a, 200, 'stock'),
                            (b, 50, 'stock'), (c, 100, 'sold'), (d, 50, 'void')]:
        codes.insert(0, code(t, face, 'P-' + str(t['owner']) + '-' + str(face), state))
    return dict(tenants={t['id']: t for t in (a, b, c, d)}, owners=owners, customers=people, keys=keys, codes=codes, seq=4000, schema=2)


def upgrade_v1(db):
    if db.get('schema') == 2:
        return db
    for t in db['tenants'].values():
        old_groups = t.pop('groups', [])
        t['retail_rates'] = {str(g['id']): g['retail'] for g in old_groups}
        if t['scope'] == 'demo':
            owner = next(u for u in db['owners'] if u['id'] == t['owner'])
            owner['group_rates'] = {str(g['id']): g['take'] for g in old_groups if g['take'] > 0}
            if t['minimum'] is None:
                t['minimum'] = {'D-1002': 100, 'D-1005': 20}.get(t['id'])
        t['redemptions'] = t.pop('sales', [])
        # Replay the demo history using the amounts recorded at settlement.
        funds = {}
        events = [(r['time'], 0, i, r) for i, r in enumerate(t['redemptions'])]
        events += [(r['created_at'], 1, r['id'], r) for r in t['usage']]
        for _, kind, _, r in sorted(events, key=lambda e: e[:3]):
            uid = r['user_id'] if kind else r['user']
            held = funds.get(uid, 0)
            if kind:
                consumed = amount(min(r['actual_cost'], held))
                r.update(prepaid_consumed=consumed, margin=realized_margin(r['actual_cost'], r['debit'], consumed))
                funds[uid] = amount(held - consumed)
            else:
                funds[uid] = amount(held + r['value'])
    db['schema'] = 2
    return db


DB = upgrade_v1(json.loads(FILE.read_text(encoding='utf-8'))) if FILE.exists() else seed()
# Older fixtures need one configured checkout for the configured/blank preview pair.
# setdefault keeps a user's explicit empty value after saving and restarting.
if 'D-1005' in DB['tenants']:
    DB['tenants']['D-1005']['brand'].setdefault('rechargeUrl', 'http://checkout.localhost:8081/__reseller/recharge-demo')
if not any(u['id'] == DEMO_NEW_OWNER for u in DB['owners']):
    DB['owners'].append(account(DEMO_NEW_OWNER, '待开通代理', 'start@preview.test', 168))


def save():
    tmp = FILE.with_suffix('.tmp')
    tmp.write_text(json.dumps(DB, ensure_ascii=False), encoding='utf-8')
    tmp.replace(FILE)


def new_id():
    DB['seq'] += 1
    return DB['seq']


def clients(t):
    return [u for u in DB['customers'] if u['tenant_id'] == t['id']]


def public_code(c, tid=None):
    # A reseller must not see a buyer from a different tenant.
    if tid and c['redeemedTenant'] and c['redeemedTenant'] != tid:
        return {**c, 'customer': '其他站点', 'redeemedTenant': ''}
    return c


def summary(t, groups=()):
    users, logs = clients(t), t['usage']
    today = stamp()[:10]
    current = [r for r in logs if r['created_at'][:10] == today]
    daily = sum(r['debit'] for r in logs if r['created_at'][:10] >= stamp(6)[:10]) / 7
    # Preview estimate, based on the observed mix of group rates.
    retail = sum(r['actual_cost'] for r in logs)
    ratio = sum(r['debit'] for r in logs) / retail if retail else max((g['take']/g['retail'] for g in groups if g['available']), default=1)
    prepaid = amount(sum(max(0, v) for v in prepaid_by_customer(t).values()))
    liability = prepaid * ratio
    funds = wallet(t)
    return dict(id=t['id'], name=t['name'], email=t['email'], brandName=t['brand']['name'] or '代理店铺',
                domain=next((d['host'] for d in t['domains'] if d['status'] == 'active'), ''),
                status=status(t), manualStatus=t['status'], opened=t['opened'], **funds, distribution=distribution(logs),
                prepaid=prepaid, monthlyDistribution=distribution(r for r in logs if r['created_at'][:7] == today[:7]),
                coverage=round(100*funds['spendable']/liability, 1) if liability > 0 else None,
                daily=daily, customers=len(users), added=sum(u['created_at'][:10] == today for u in users),
                todayUsage=sum(r['total_cost'] for r in current), todayDebit=sum(r['debit'] for r in current))


def detail(t, groups):
    users = {u['id']: u for u in clients(t)}
    return {**summary(t, groups), 'fee': t['fee'], 'method': t['method'], 'domains': t['domains'],
            'brand': t['brand'], 'priced': t['priced'], 'credits': t['credits'], 'redemptions': t['redemptions'],
            'changes': t['changes'], 'groups': [{**g, 'weekly': sum(r['total_cost'] for r in t['usage']
            if r['group_id'] == g['id'] and r['created_at'][:10] >= stamp(6)[:10])} for g in groups],
            'usage': [dict(id=r['id'], time=r['created_at'], model=r['model'], official=r['total_cost'], take=r['take'],
                           debit=r['debit'], retailCost=r['actual_cost'], prepaidConsumed=r['prepaid_consumed'], margin=r['margin'],
                           customer=users[r['user_id']]['email'], user=r['user_id']) for r in t['usage']],
            'clients': [dict(id=u['id'], email=u['email'], balance=u['balance'], joined=u['created_at']) for u in users.values()],
            'codes': [public_code(c, t['id']) for c in DB['codes'] if c['allocated'] == t['id']]}
