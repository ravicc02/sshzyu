"""Local-only sample data. The Sub database is never written by this adapter."""
from datetime import datetime, timedelta, timezone
from pathlib import Path
import copy
import json
import math
import secrets

FILE = Path('/state/preview.json')
FEE = 50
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


def tenant(owner, scope, fee, groups, method='自助解锁', days=0):
    return dict(id=('D-' if scope == 'demo' else 'T-') + str(owner['id']), owner=owner['id'], scope=scope,
                name=owner['username'] or '代理 ' + str(owner['id']), email=owner['email'],
                base=owner['balance'], fee=fee, method=method, opened=stamp(days), minimum=None,
                brand=dict(name='', logo='', announcement='', qq='', wechat='', email=''), domains=[],
                groups=copy.deepcopy(groups), changes=[], status='active', credits=[], usage=[], sales=[], priced=False)


def code(t, face, batch, state='stock', days=0):
    return dict(code='DEMO-' + secrets.token_hex(6).upper(), face=face, batch=batch, allocated=t['id'],
                issued=stamp(days), state=state, customer='', used='', redeemedTenant='')


def api_key(kid, u, group, name, days=0):
    return dict(id=kid, user_id=u['id'], tenant_id=u['tenant_id'], name=name, group_id=group,
                key='sk-demo-' + secrets.token_hex(12), status='active', created_at=stamp(days),
                updated_at=stamp(), last_used_at=None, last_used_ip=None, ip_whitelist=[], ip_blacklist=[],
                quota=0, quota_used=0, quota_tokens=0, quota_tokens_used=0, current_concurrency=0,
                rate_limit_5h=0, rate_limit_1d=0, rate_limit_7d=0, usage_5h=0, usage_1d=0, usage_7d=0)


def charge(t, u, key, official, model, date, tokens):
    g = next(x for x in t['groups'] if x['id'] == key['group_id'])
    cost = round(official * g['retail'], 6)
    debit = round(official * g['take'], 6)
    require(u['balance'] >= cost and balance(t) >= debit, '余额不足。', 402)
    u['balance'] = round(u['balance'] - cost, 6)
    key['last_used_at'] = date
    t['usage'].insert(0, dict(id=len(t['usage'])+1, user_id=u['id'], tenant_id=t['id'], api_key_id=key['id'],
        created_at=date, model=model, group_id=g['id'], take=g['take'], debit=debit,
        rate_multiplier=g['retail'], total_cost=official, actual_cost=cost,
        input_tokens=tokens, output_tokens=tokens//6, cache_creation_tokens=0, cache_read_tokens=0,
        input_cost=round(official * .7, 6), output_cost=round(official * .3, 6), cache_creation_cost=0,
        cache_read_cost=0, image_count=0, stream=False, request_type='sync', billing_type=0,
        billing_mode='token', duration_ms=862, first_token_ms=220, inbound_endpoint='/v1/chat/completions'))


def redeem(t, u, item, date):
    # Allocation records inventory only. The authenticated buyer determines attribution.
    require(u['tenant_id'] == t['id'] and item and item['state'] in ('stock', 'sold'), '兑换码无效或已使用。')
    item.update(state='redeemed', used=date, customer=u['email'], redeemedTenant=u['tenant_id'])
    u['balance'] = round(u['balance'] + item['face'], 6)
    t['sales'].insert(0, dict(time=date, user=u['id'], customer=u['email'], value=item['face'], code=item['code']))


def balance(t):
    return round(max(0, t['base'] + sum(r['value'] for r in t['credits']) - t['fee'] - sum(r['debit'] for r in t['usage'])), 6)


def status(t):
    if t['status'] != 'active':
        return t['status']
    return 'active' if balance(t) > 0 else 'paused'


def seed():
    owners = [account(1001, '演示管理员', 'admin@preview.test', 866, role='admin'),
              account(1002, '林澄', 'partner@preview.test', 178.6),
              account(1003, '新代理', 'new@preview.test', 168),
              account(1004, '待充值代理', 'low@preview.test', 24),
              account(1005, '竹间科技', 'bamboo@preview.test', 58.2),
              account(1006, '知屿网络', 'island@preview.test', 120),
              account(1007, '远山工作室', 'hills@preview.test', 256)]
    a = tenant(owners[1], 'demo', FEE, GROUPS, days=21)
    a.update(domains=[domain('aurora.localhost', True)], priced=True,
             credits=[dict(time=stamp(12), value=550, note='主站充值')])
    a['brand'].update(name='Aurora API', announcement='支持 OpenAI 与 Anthropic 接入。购买兑换码请联系店铺客服。',
                      email='support@aurora.example', wechat='AuroraStudio')
    b = tenant(owners[4], 'demo', 0, GROUPS, '管理员免收', 17)
    b['domains'] = [domain('bamboo.localhost', True)]
    b['brand']['name'] = '竹间 API'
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
        charge(b if k == 4 else a, buyer, key, price, ['gpt-5.2', 'claude-sonnet-4-5', 'deepseek-chat'][key['group_id']-11],
               stamp(days, (12-i)*4), [7200, 14600, 9500, 4400, 13300, 10800, 8000, 11100, 19200, 10020, 4680, 8260][i])
    for t, face, state in [(a, 50, 'stock'), (a, 50, 'stock'), (a, 100, 'sold'), (a, 200, 'stock'),
                            (b, 50, 'stock'), (c, 100, 'sold'), (d, 50, 'void')]:
        codes.insert(0, code(t, face, 'P-' + str(t['owner']) + '-' + str(face), state))
    return dict(tenants={t['id']: t for t in (a, b, c, d)}, owners=owners, customers=people, keys=keys, codes=codes, seq=4000)


DB = json.loads(FILE.read_text()) if FILE.exists() else seed()


def save():
    tmp = FILE.with_suffix('.tmp')
    tmp.write_text(json.dumps(DB, ensure_ascii=False))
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


def summary(t):
    users, logs = clients(t), t['usage']
    today = stamp()[:10]
    current = [r for r in logs if r['created_at'][:10] == today]
    daily = sum(r['debit'] for r in logs if r['created_at'][:10] >= stamp(6)[:10]) / 7
    # Preview estimate, based on the observed mix of group rates.
    retail = sum(r['actual_cost'] for r in logs)
    ratio = sum(r['debit'] for r in logs) / retail if retail else max((g['take']/g['retail'] for g in t['groups']), default=1)
    liability = sum(u['balance'] for u in users) * ratio
    return dict(id=t['id'], name=t['name'], email=t['email'], brandName=t['brand']['name'] or '代理店铺',
                domain=next((d['host'] for d in t['domains'] if d['status'] == 'active'), ''),
                status=status(t), opened=t['opened'], balance=balance(t), distribution=sum(r['value'] for r in t['sales']),
                coverage=round(100*balance(t)/liability, 1) if liability > 0 else None,
                daily=daily, customers=len(users), added=sum(u['created_at'][:10] == today for u in users),
                todayUsage=sum(r['total_cost'] for r in current), todayDebit=sum(r['debit'] for r in current))


def detail(t):
    users = {u['id']: u for u in clients(t)}
    return {**t, **summary(t), 'groups': [{**g, 'weekly': sum(r['total_cost'] for r in t['usage']
            if r['group_id'] == g['id'] and r['created_at'][:10] >= stamp(6)[:10])} for g in t['groups']],
            'usage': [dict(id=r['id'], time=r['created_at'], model=r['model'], official=r['total_cost'], take=r['take'],
                           debit=r['debit'], customer=users[r['user_id']]['email'], user=r['user_id']) for r in t['usage']],
            'clients': [dict(id=u['id'], email=u['email'], balance=u['balance'], joined=u['created_at']) for u in users.values()],
            'codes': [public_code(c, t['id']) for c in DB['codes'] if c['allocated'] == t['id']]}
