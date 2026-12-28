"""Sub user API shapes served from the local tenant fixture."""
from collections import defaultdict
from datetime import datetime
import hashlib
import hmac
import math
import re
import secrets
from time import monotonic
from ledger import DB, DEMO_NEW_OWNER, Error, account, api_key, charge, clients, live_demo_groups, new_id, redeem, require, save, stamp, status

SESSION_SECONDS = 8 * 60 * 60
EMAIL = re.compile(r'[^\s@]+@[^\s@]+\.test')
MODELS = {'openai': 'gpt-5.2', 'anthropic': 'claude-sonnet-4-5', 'deepseek': 'deepseek-chat'}
TOKENS = {}
PENDING_EMAIL = {}
LOGO = '/__reseller/logo'


def change_password(u, value):
    require(isinstance(value, str) and 8 <= len(value) <= 100, '演示密码至少需要 8 位。')
    salt = secrets.token_bytes(16)
    u['password'] = salt.hex() + ':' + hashlib.scrypt(value.encode(), salt=salt, n=16384, r=8, p=1).hex()


def password_ok(u, value):
    if not isinstance(value, str) or len(value) > 100:
        return False
    if not u.get('password'):
        return False
    salt, reference = u['password'].split(':')
    candidate = hashlib.scrypt(value.encode(), salt=bytes.fromhex(salt), n=16384, r=8, p=1)
    return hmac.compare_digest(candidate.hex(), reference)


def public_user(u):
    return {k: v for k, v in u.items() if k != 'password'}


def identity(host, token, t=None):
    session = TOKENS.get(token)
    tid = t['id'] if t else None
    if not session or session[0:2] != (host, tid) or session[3] <= monotonic():
        return None
    users = clients(t) if t else DB['owners']
    return next((u for u in users if u['id'] == session[2]), None)


def session_for(host, t, user):
    now = monotonic()
    for key in [key for key, session in TOKENS.items() if session[3] <= now]:
        del TOKENS[key]
    token = 'preview-' + secrets.token_urlsafe(27)
    TOKENS[token] = (host, t['id'] if t else None, user['id'], now + SESSION_SECONDS)
    return dict(access_token=token, token_type='Bearer', user=public_user(user))


def preview_signin(host, t, preset):
    if host == 'reseller.localhost':
        uid = {'partner': 1002, 'admin': 1001, 'new': DEMO_NEW_OWNER, 'low': 1004}.get(preset)
        user = next((u for u in DB['owners'] if u['id'] == uid), None)
    else:
        uid = {'D-1002': 2001, 'D-1005': 2004}.get(t['id']) if t and preset == 'customer' else None
        user = next((u for u in clients(t) if u['id'] == uid), None) if t else None
    require(user is not None, '此站没有该演示账号。', 404)
    return session_for(host, t, user)


def settings(host, t):
    brand = t['brand'] if t else {}
    support = ' / '.join(prefix + brand[k] for k, prefix in [('qq','QQ '),('wechat','微信 '),('email','')] if brand.get(k))
    return dict(site_name=brand.get('name') or ('代理店铺' if t else 'SSHZYU'), site_logo=LOGO if t else '',
                site_subtitle='本地子站预览' if t else '代理分售 · 本地演示账号', api_base_url='http://' + host if t else '',
                contact_info=support, doc_url='', registration_enabled=bool(t and status(t) != 'sealed'),
                email_verify_enabled=False, registration_email_suffix_whitelist=['test'], turnstile_enabled=False,
                payment_enabled=False, table_default_page_size=10, table_page_size_options=[10,20,50],
                custom_menu_items=[], custom_endpoints=[], subscription_enabled=False, affiliate_enabled=False,
                hosted_accounts_enabled=False, model_plaza_enabled=False, backend_mode_enabled=False,
                hide_ccs_import_button=True, allow_user_view_error_requests=bool(t), version='')


def group_view(t):
    return [dict(id=g['id'], tenant_id=t['id'], name=g['name'], platform=g['platform'], description='',
                 rate_multiplier=g['retail'], status='active', subscription_type='standard', is_exclusive=False,
                 allow_image_generation=False, allow_batch_image_generation=False, allow_messages_dispatch=False,
                 model_mapping={}, image_rate_multiplier=1, long_context_pricing_enabled=False) for g in live_demo_groups(t) if g['available']] if t and t['scope'] == 'demo' else []


def paginate(items, q):
    page, size = max(1,int(q.get('page',1))), min(1000,max(1,int(q.get('page_size',20))))
    return dict(items=items[(page-1)*size:page*size], total=len(items), pages=max(1,math.ceil(len(items)/size)), page=page,page_size=size)


def aggregates(rows):
    inputs, outputs = sum(r['input_tokens'] for r in rows), sum(r['output_tokens'] for r in rows)
    return dict(requests=len(rows), input_tokens=inputs, output_tokens=outputs, cache_creation_tokens=0, cache_read_tokens=0,
                total_tokens=inputs+outputs, cost=round(sum(r['total_cost'] for r in rows),6),
                actual_cost=round(sum(r['actual_cost'] for r in rows),6))


def aggregate_by(rows, label, key):
    groups = defaultdict(list)
    for r in rows:
        groups[r[key][:10] if key == 'created_at' else r[key]].append(r)
    return [{label:v, **aggregates(rs)} for v,rs in sorted(groups.items())]


def usage_api(path, q, rows, gs, ks):
    by_group = {g['id']:g for g in gs}
    by_key = {k['id']:dict(id=k['id'],name=k['name']) for k in ks}
    start,end = q.get('start_date', ''),q.get('end_date','9999')
    selected = [r for r in rows if start <= r['created_at'][:10] <= end
                and all(str(r.get(k,'')) == q[k] for k in ('model','api_key_id','group_id','billing_mode','request_type') if q.get(k))]
    if path == '/usage':
        if q.get('sort_by') in ('created_at','model'):
            selected.sort(key=lambda r:r[q['sort_by']], reverse=q.get('sort_order') != 'asc')
        return paginate([{**{k:v for k,v in r.items() if k not in ('debit','take','prepaid_consumed','margin')},'group':by_group.get(r['group_id']),
                           'api_key':by_key.get(r['api_key_id'])} for r in selected],q)
    if path in ('/usage/stats','/usage/dashboard/stats'):
        out = aggregates(selected)
        stats = {**{k if k.startswith('total_') else 'total_'+k:v for k,v in out.items()}, 'total_cache_tokens':0,
                 'average_duration_ms':862 if rows else 0,'endpoints':[], 'upstream_endpoints':[], 'endpoint_paths':[]}
        today = aggregates([r for r in rows if r['created_at'][:10] == stamp()[:10]])
        return {**stats, **{'today_'+k.removeprefix('total_'):v for k,v in today.items()},
                'total_api_keys':len(ks), 'active_api_keys':sum(k['status']=='active' for k in ks), 'rpm':0,'tpm':0}
    if path in ('/usage/dashboard/snapshot-v2','/usage/dashboard/models','/usage/dashboard/trend'):
        return dict(trend=aggregate_by(selected,'date','created_at'), models=aggregate_by(selected,'model','model'),
                    groups=[{**g,'group_name':by_group.get(g['group_id'],{}).get('name','—')} for g in aggregate_by(selected,'group_id','group_id')],
                    start_date=start,end_date=end,granularity='day',generated_at=stamp())
    if path == '/usage/dashboard/api-keys-usage':
        return dict(stats={str(k['id']):dict(api_key_id=k['id'],today_actual_cost=0,total_actual_cost=sum(
            r['actual_cost'] for r in rows if r['api_key_id'] == k['id'])) for k in ks})
    if path == '/usage/errors':
        return paginate([],q)
    raise Error('该用量接口未接入本地预览。',404)


def keys_api(path, method, q, b, u, t, gs, keys):
    by_group = {g['id']:g for g in gs}

    def public_key(k, created=False):
        return {**k, 'group':by_group.get(k['group_id']), 'key':k['key'] if created else k['key'][:8]+'…'+k['key'][-4:]}

    if path == '/keys' and method == 'GET':
        items = [k for k in keys if q.get('search','').lower() in k['name'].lower()
                 and all(str(k.get(f,'')) == q[f] for f in ('status','group_id') if q.get(f))]
        items.sort(key=lambda k:str(k.get(q.get('sort_by','created_at')) or ''), reverse=q.get('sort_order') != 'asc')
        return paginate([public_key(k) for k in items],q)
    require(t and status(t)=='active', '站点维护中，密钥操作不可用。',403)
    if path == '/keys' and method == 'POST':
        name = str(b.get('name','')).strip()
        require(name and len(name) <= 100 and b.get('group_id') in by_group, '请输入密钥名称并选择分组。')
        key = api_key(new_id(),u,b['group_id'],name)
        DB['keys'].insert(0,key)
        save()
        return public_key(key,True)
    key = next((k for k in keys if str(k['id']) == path.rsplit('/',1)[-1]),None)
    require(key is not None, '找不到此密钥。',404)
    if method == 'DELETE':
        DB['keys'].remove(key)
        save()
        return dict(message='演示密钥已删除')
    if method == 'PUT':
        require(b.get('group_id', key['group_id']) in by_group, '请选择本站分组。')
        require(b.get('status', key['status']) in ('active','inactive'), '密钥状态无效。')
        for field in ('name','group_id','status'):
            if field in b:
                key[field]=b[field]
        key['updated_at']=stamp()
        save()
    return public_key(key)


def sub_api(handler,path,method,q,b,t):
    if path == '/settings/public' and method == 'GET':
        return settings(handler.netloc,t)
    if path in ('/auth/login','/auth/register') and method == 'POST':
        email,pwd = str(b.get('email','')).strip().lower(), b.get('password','')
        tid = t['id'] if t else None
        u = next((u for u in (clients(t) if t else DB['owners']) if u['email']==email),None)
        if path == '/auth/register':
            require(t and status(t) != 'sealed', '当前站点暂停注册。',403)
            require(EMAIL.fullmatch(email), '请使用以 .test 结尾的演示邮箱。')
            require(u is None, '当前子站已有该邮箱。',409)
            u = account(new_id(),str(b.get('username') or email.split('@')[0])[:80],email,0,tid)
            change_password(u,pwd)
            DB['customers'].append(u)
            save()
        else:
            require(u and password_ok(u,pwd),'演示邮箱或密码不正确。',401)
        return session_for(handler.host, t, u)
    u = identity(handler.host,handler.token,t)
    require(u is not None,'请登录当前站点。',401)
    if path == '/auth/logout' and method == 'POST':
        TOKENS.pop(handler.token,None)
        return {}
    if path in ('/auth/me','/user/profile') and method == 'GET':
        return public_user(u)
    if path == '/admin/compliance' and not t and u['role']=='admin':
        return dict(required=False)
    if path in ('/announcements','/subscriptions/active','/subscriptions/progress','/user/passkeys') and method == 'GET':
        return []
    if path == '/user/totp/status':
        return dict(enabled=False,available=False)
    if path == '/user/platform-quotas':
        return dict(platform_quotas=[])
    if path == '/user' and method == 'PUT' and t:
        if 'username' in b:
            u['username']=str(b['username']).strip()[:80]
        save()
        return public_user(u)
    if path == '/user/password' and method == 'PUT' and t:
        require(password_ok(u,b.get('old_password')),'当前演示密码不正确。')
        change_password(u,b.get('new_password'))
        save()
        return dict(message='演示密码已更新')
    if path in ('/user/account-bindings/email/send-code','/user/account-bindings/email') and method == 'POST' and t:
        email=str(b.get('email','')).strip().lower()
        require(EMAIL.fullmatch(email),'请使用 .test 演示邮箱。')
        require(not any(x['email']==email and x['id']!=u['id'] for x in clients(t)),'当前站点已使用该邮箱。',409)
        key=(u['id'],email)
        if path.endswith('/send-code'):
            PENDING_EMAIL[key]=True
            return dict(message='演示验证码为 123456')
        require(PENDING_EMAIL.get(key) and b.get('verify_code')=='123456','演示验证码为 123456。')
        PENDING_EMAIL.pop(key)
        u['email']=email
        save()
        return public_user(u)
    gs=group_view(t)
    keys=[k for k in DB['keys'] if k['user_id']==u['id'] and k['tenant_id']==u['tenant_id']]
    if path == '/groups/available':
        return gs
    if path == '/groups/rates':
        return {str(g['id']):g['rate_multiplier'] for g in gs}
    group_models = re.fullmatch(r'/groups/(\d+)/models',path)
    if group_models:
        group=next((g for g in gs if str(g['id'])==group_models[1]),None)
        require(group is not None,'分组不存在。',404)
        return dict(data=[dict(id=MODELS.get(group['platform'],'gpt-5.2'))])
    if path == '/keys' or path.startswith('/keys/'):
        return keys_api(path,method,q,b,u,t,gs,keys)
    if path.startswith('/usage'):
        return usage_api(path,q,[r for r in t['usage'] if r['user_id']==u['id']] if t else [],gs,keys)
    if path == '/redeem/history' and t and method == 'GET':
        return paginate([dict(id=i,code=r['code'],type='balance',value=r['value'],status='used',used_at=r['time'],created_at=r['time'])
                         for i,r in enumerate(t['redemptions'],1) if r['user']==u['id']],q)
    if path == '/redeem' and t and method == 'POST':
        require(t['status']!='sealed','子站已经封停。',403)
        candidate = str(b.get('code','')).strip().upper()
        item = next((c for c in DB['codes'] if c['code']==candidate and DB['tenants'][c['allocated']]['scope']==t['scope']),None)
        redeem(t,u,item,stamp())
        save()
        return dict(message='演示兑换成功',type='balance',value=item['face'],new_balance=u['balance'])
    raise Error('该操作未接入本地预览。',404)


def gateway(path,method,token,b,t):
    require(t['scope'] == 'demo', '当前预览仅支持演示租户的网关调用。', 503)
    key=next((k for k in DB['keys'] if k['tenant_id']==t['id'] and k['key']==token and k['status']=='active'),None)
    require(key is not None,'演示密钥无效或不属于本站。',401)
    require(status(t)=='active','子站主余额不足或处于停服状态。',402)
    u=next(x for x in clients(t) if x['id']==key['user_id'])
    g=next((g for g in live_demo_groups(t) if g['id']==key['group_id']),None)
    require(g is not None and g['available'], '分组当前不可用。', 403)
    model=MODELS.get(g['platform'],'gpt-5.2')
    if path == '/v1/models' and method=='GET':
        return dict(object='list',data=[dict(id=model,object='model',owned_by='local-preview')])
    require(method=='POST' and path in ('/v1/chat/completions','/v1/messages') and not b.get('stream'),
            '预览仅支持非流式模拟调用。',400)
    require(b.get('model')==model,'此模型不在密钥分组内。',404)
    charge(t,u,key,g,.01,model,stamp(),100)
    save()
    content='本地模拟响应。此次调用只更新演示用量及两笔演示扣费。'
    if path=='/v1/messages':
        return dict(id='preview-message',type='message',role='assistant',model=model,content=[dict(type='text',text=content)],
                    stop_reason='end_turn',usage=dict(input_tokens=100,output_tokens=16))
    return dict(id='preview-completion',object='chat.completion',created=int(datetime.now().timestamp()),model=model,
                choices=[dict(index=0,message=dict(role='assistant',content=content),finish_reason='stop')],
                usage=dict(prompt_tokens=100,completion_tokens=16,total_tokens=116))
