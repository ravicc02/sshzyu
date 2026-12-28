"""Loopback-only preview runner with a narrow Sub account-rate adapter."""
import base64
import datetime as dt
import json
import re
from pathlib import Path
import threading
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit

from admin import panel
from customer import LOGO, gateway, identity, preview_signin, sub_api
from ledger import DB, Error, require, save, stamp, status

MAIN = {'127.0.0.1', 'localhost'}
DEMO = 'reseller.localhost'
DEMO_CHECKOUT_HOST = 'checkout.localhost'
DEMO_CHECKOUT_PATH = '/__reseller/recharge-demo'
DEMO_CHECKOUT_HTML = Path(__file__).with_name('recharge-demo.html').read_bytes()
TARGET = 'edge.sshzyu.test'
UPSTREAM = 'http://sub2api-dev:8080'


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


SUB_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
LOCK = threading.RLock()


def site_tenant(host):
    return next((t for t in DB['tenants'].values() if any(d['host'] == host and d['status'] == 'active' for d in t['domains'])), None)


def settle_domains():
    changed = False
    for t in DB['tenants'].values():
        for d in t['domains']:
            if d['status'] == 'issuing' and (dt.datetime.fromisoformat(stamp()) - dt.datetime.fromisoformat(d['verified'])).total_seconds() >= 3:
                d.update(status='active', expires=stamp(-90))
                changed = True
    if changed:
        save()


class Handler(BaseHTTPRequestHandler):
    server_version = 'SSHZYU-LocalPreview'

    def log_message(self, *_):
        # Do not log account identifiers, uploaded images or bearer credentials.
        pass

    @property
    def netloc(self):
        return self.headers.get('Host', '').lower()

    @property
    def host(self):
        return self.netloc.split(':')[0].rstrip('.')

    @property
    def token(self):
        return self.headers.get('Authorization', '').removeprefix('Bearer ')

    def sub(self, path, method='GET', data=None):
        # The only authorized write forwards the current administrator's session
        # to the local Sub user rate endpoint. No balance or permission writes.
        if method != 'GET':
            require(method == 'PUT' and self.host in MAIN and re.fullmatch(r'/admin/users/[1-9][0-9]*', path)
                    and isinstance(data, dict) and data.keys() == {'group_rates'}, '不支持该本地 Sub 写入。', 403)
        forwarded = ('User-Agent', 'Authorization', 'Accept-Language', 'X-Real-IP',
                     'X-Forwarded-For', 'X-Forwarded-Proto', 'X-Sshzy-Client-Contract')
        headers = {k: self.headers[k] for k in forwarded if k in self.headers}
        headers['Host'] = self.host
        if path.startswith('/admin/'):
            headers['X-Admin-UI-Request'] = '1'
        if data is not None:
            headers['Content-Type'] = 'application/json'
        request = urllib.request.Request(UPSTREAM + '/api/v1' + path, headers=headers, method=method,
                                         data=json.dumps(data).encode() if data is not None else None)
        try:
            with SUB_OPENER.open(request, timeout=5) as response:
                payload = json.load(response)
                require(payload.get('code') == 0, '本地 Sub API 返回错误。', 502)
                return payload['data']
        except urllib.error.HTTPError as error:
            raise Error('本地 Sub 拒绝此操作，请检查登录和权限。', error.code if error.code >= 400 else 502) from error
        except (OSError, ValueError) as error:
            raise Error('本地 Sub API 暂不可用。', 502) from error

    def panel_identity(self):
        if self.host == DEMO:
            u = identity(self.host, self.token)
            require(u is not None, '请登录演示站。', 401)
            return 'demo', u
        require(self.host in MAIN, '当前域名没有代理后台。', 404)
        require(self.token and not self.token.startswith('preview-'), '请登录本地 Sub。', 401)
        return 'sub', self.sub('/auth/me')

    def send(self, value, code=200, content_type='application/json; charset=utf-8'):
        body = value if isinstance(value, bytes) else json.dumps(value, ensure_ascii=False).encode('utf-8')
        self.send_response(code)
        self.send_header('Content-Type', content_type)
        self.send_header('Content-Length', str(len(body)))
        self.send_header('Cache-Control', 'no-store')
        self.send_header('X-Content-Type-Options', 'nosniff')
        self.end_headers()
        if self.command != 'HEAD':
            self.wfile.write(body)

    def data(self):
        size = int(self.headers.get('Content-Length', '0'))
        require(0 <= size <= 1024 * 1024, '内容过大。', 413)
        body = json.loads(self.rfile.read(size)) if size else {}
        require(isinstance(body, dict), '请求数据必须是对象。')
        return body

    def site(self, t):
        if self.host in MAIN:
            return dict(mode='main', target=TARGET)
        if self.host == DEMO:
            return dict(mode='demo', target=TARGET)
        if not t:
            return dict(mode='unbound', host=self.host)
        return dict(mode='tenant', tenant=t['id'], host=self.host, owner=t['name'], status=status(t),
                    brand={**t['brand'], 'logo': LOGO})

    def dispatch(self, path, method, q, b):
        t = site_tenant(self.host) if self.host not in MAIN | {DEMO} else None
        if self.host == DEMO_CHECKOUT_HOST and path == DEMO_CHECKOUT_PATH and method == 'GET':
            return self.send(DEMO_CHECKOUT_HTML, content_type='text/html; charset=utf-8')
        if path == '/__reseller/site':
            return self.site(t)
        if path == '/__reseller/demo-session' and method == 'POST':
            require(self.host == DEMO or (t and t['scope'] == 'demo'), '该域名没有演示登录。', 404)
            require(self.headers.get('Origin') == f'http://{self.netloc}' and self.headers.get('Sec-Fetch-Site') == 'same-origin',
                    '演示登录需要从本站页面发起。', 403)
            return preview_signin(self.host, t, str(b.get('preset', '')))
        if path == LOGO:
            require(t is not None, '域名尚未开通。', 404)
            logo = t['brand']['logo']
            if logo:
                data_type, encoded = logo.split(',', 1)
                return self.send(base64.b64decode(encoded, validate=True), content_type=data_type[5:].split(';')[0])
            return self.send(b'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="15" fill="#1c65d6"/><path d="M17 46 30 18h4l13 28h-7l-3-7H27l-3 7Zm12-13h6l-3-8Z" fill="white"/></svg>', content_type='image/svg+xml')
        if path.startswith('/__reseller/'):
            return panel(self, path.removeprefix('/__reseller'), method, q, b)
        if path == '/health':
            return self.send({'status': 'ok'})
        if path == '/setup/status':
            return dict(needs_setup=False, step='completed')
        require(self.host == DEMO or t, '该域名暂未开通。', 404)
        if path.startswith('/api/v1/'):
            return sub_api(self, path.removeprefix('/api/v1'), method, q, b, t)
        if t and (path.startswith('/v1/') or path == '/messages'):
            result = gateway('/v1/messages' if path == '/messages' else path, method,
                             self.headers.get('x-api-key') or self.token, b, t)
            return self.send(result)
        raise Error('该接口未接入本地预览。', 404)

    def run(self):
        try:
            require(self.host in MAIN or self.host.endswith('.localhost'), '仅供本地预览。', 404)
            url = urlsplit(self.path)
            method = 'GET' if self.command == 'HEAD' else self.command
            if method != 'GET' and self.headers.get('Origin'):
                require(urlsplit(self.headers['Origin']).netloc.lower() == self.netloc, '只允许本站操作。', 403)
            body = self.data() if method in ('PUT', 'POST', 'DELETE', 'PATCH') else {}
            q = {k: v[0] for k, v in parse_qs(url.query).items()}
            with LOCK:
                settle_domains()
                result = self.dispatch(url.path, method, q, body)
                if result is not None:
                    self.send(dict(code=0, data=result))
        except Error as error:
            self.send(dict(code=error.status, message=error.message), error.status)
        except (ValueError, KeyError, TypeError, OverflowError):
            self.send(dict(code=400, message='演示请求参数无效。'), 400)
        except (BrokenPipeError, ConnectionResetError):
            pass

    do_HEAD = do_GET = do_POST = do_PUT = do_DELETE = do_PATCH = run


if __name__ == '__main__':
    save()
    ThreadingHTTPServer(('0.0.0.0', 8095), Handler).serve_forever()
