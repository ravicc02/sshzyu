"""Tenant-managed recharge pages. The server stores URLs without visiting them."""
import re
from urllib.parse import urlsplit

from ledger import Error, require

URL_LIMIT = 2048


def recharge_url(value):
    require(isinstance(value, str), '请输入充值网页地址。')
    url = value.strip()
    if not url:
        return ''
    message = '请输入完整 HTTPS 网址。本机预览地址可用 HTTP。'
    require(len(url) <= URL_LIMIT and not re.search(r'[\s\x00-\x1f\x7f\\]', url), message)
    try:
        parsed = urlsplit(url)
        host = parsed.hostname
        _port = parsed.port  # Reject malformed or out-of-range ports.
    except ValueError as error:
        raise Error(message) from error
    require(host and parsed.username is None and parsed.password is None, message)
    local = host in ('localhost', '127.0.0.1', '::1') or host.endswith('.localhost')
    require(parsed.scheme == 'https' or parsed.scheme == 'http' and local, message)
    return url
