#!/usr/bin/python3
"""Root-side TLS worker. Only accept bounded DNS names and independently verify ownership."""
import ipaddress
import json
import logging
import os
import re
import stat
import subprocess
import time
import urllib.parse
import urllib.request
from pathlib import Path

SPOOL = Path('/var/lib/aishop-domain-origin')
SITES = Path('/etc/nginx/sites-enabled')
WEBROOT = '/var/lib/aishop-acme'
TOKEN = re.compile('[a-f0-9]{48}')
HOST = re.compile(r'(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z](?:[a-z0-9-]{0,61}[a-z0-9])?')
SSLROOT = Path('/etc/letsencrypt/live')


def resolve(name, kind):
    query = urllib.parse.urlencode({'type': kind, 'name': name})
    req = urllib.request.Request('https://cloudflare-dns.com/dns-query?' + query,
                                 headers={'Accept': 'application/dns-json'})
    with urllib.request.urlopen(req, timeout=8) as stream:
        data = json.load(stream)
    if data['Status'] != 0:
        raise ValueError('DNS lookup unsuccessful')
    types = {'TXT': 16, 'A': 1, 'AAAA': 28}
    return {r['data'].strip('"') for r in data.get('Answer', []) if r['type'] == types[kind]}


def write_site(path, content):
    old = path.read_bytes() if path.exists() else None
    if old == content.encode():
        return
    # Stage outside sites-enabled so nginx never reads the temporary file.
    temp = path.parent.parent / ('.' + path.name + '.tmp')
    temp.write_text(content)
    temp.replace(path)
    try:
        subprocess.run(['nginx', '-t'], check=True)
        subprocess.run(['systemctl', 'reload', 'nginx'], check=True)
    except subprocess.CalledProcessError:
        if old is None:
            path.unlink()
        else:
            temp.write_bytes(old)
            temp.replace(path)
        raise


def issue(token, host, ip):
    if not HOST.fullmatch(host) or len(host) > 253:
        raise ValueError('invalid hostname')
    if any(host == zone or host.endswith('.' + zone) for zone in
           ('xuegaogx.cc', 'xuegaoai.com', 'evoxt.com', 'localhost', 'local', 'internal')):
        raise ValueError('reserved hostname')
    if token not in resolve('_xuegao-verify.' + host, 'TXT'):
        raise ValueError('ownership proof missing')
    if resolve(host, 'A') != {ip} or resolve(host, 'AAAA'):
        raise ValueError('address mismatch')
    site = SITES / ('zz-aishop-auto-' + host)
    if not site.exists():
        config = subprocess.check_output(['nginx', '-T'], stderr=subprocess.DEVNULL).decode()
        for names in re.findall(r'^\s*server_name\s+([^;]+);', config, re.M):
            if host in names.split():
                raise ValueError('hostname already managed')
    http = f'''server {{
 listen 80;
 listen [::]:80;
 server_name {host};
 location ^~ /.well-known/acme-challenge/ {{ root {WEBROOT}; try_files $uri =404; }}
 location / {{ return 301 https://{host}$request_uri; }}
}}
'''
    name = 'aishop-auto-' + host
    cert = SSLROOT / name
    if not site.exists():
        write_site(site, http)
    subprocess.run(['certbot', 'certonly', '--non-interactive', '--agree-tos',
                    '--keep-until-expiring', '--webroot', '-w', WEBROOT,
                    '--cert-name', name, '-d', host], check=True, timeout=240)
    https = f'''server {{
 listen 443 ssl;
 listen [::]:443 ssl;
 server_name {host};
 ssl_certificate {cert}/fullchain.pem;
 ssl_certificate_key {cert}/privkey.pem;
 client_max_body_size 12m;
 location ^~ /.well-known/acme-challenge/ {{ root {WEBROOT}; try_files $uri =404; }}
 location / {{
  proxy_pass http://127.0.0.1:18320;
  proxy_http_version 1.1;
  proxy_set_header Host {host};
  proxy_set_header X-Forwarded-Host {host};
  proxy_set_header X-Forwarded-Proto https;
  proxy_set_header X-Forwarded-For $realip_remote_addr;
  proxy_set_header X-Real-IP $realip_remote_addr;
  proxy_set_header CF-Connecting-IP $realip_remote_addr;
  proxy_set_header CF-IPCountry "";
  proxy_set_header Forwarded "";
  proxy_set_header Connection "";
  proxy_read_timeout 90s;
  add_header X-Storefront-Origin reseller-vps always;
 }}
}}
'''
    write_site(site, http + https)
    # Validate the installed vhost, SNI and public trust chain before enabling the tenant.
    for attempt in range(6):
        probe = subprocess.run(['curl', '-sS', '--noproxy', '*', '--max-time', '8',
            '--resolve', host + ':443:127.0.0.1', '-D', '-', '-o', '/dev/null',
            'https://' + host + '/health'], capture_output=True, text=True)
        headers = probe.stdout.lower()
        if (probe.returncode == 0 and re.match(r'http/\S+ 200\b', headers)
                and 'x-storefront-origin: reseller-vps' in headers.splitlines()):
            return
        if attempt < 5:
            time.sleep(2)
    raise ValueError('origin health check failed')


def run():
    ip = str(ipaddress.IPv4Address(os.environ['RESELLER_ORIGIN_IPV4']))
    for p in (SPOOL / 'requests').iterdir():
        token = p.name
        if not TOKEN.fullmatch(token):
            continue
        backoff = SPOOL / 'retry' / token
        if backoff.exists() and time.time() < backoff.stat().st_mtime:
            continue
        try:
            fd = os.open(p, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
            with os.fdopen(fd, 'rb') as stream:
                if not stat.S_ISREG(os.fstat(fd).st_mode):
                    raise ValueError('invalid request')
                host = stream.read(254).decode('ascii')
            issue(token, host, ip)
            (SPOOL / 'ready' / token).write_text(host)
            p.unlink(missing_ok=True)
            backoff.unlink(missing_ok=True)
        except Exception as exc:
            logging.warning('Domain activation deferred: %s', exc)
            try:
                failures = int(backoff.read_text()) + 1
            except FileNotFoundError:
                failures = 1
            backoff.write_text(str(failures))
            retry = time.time() + min(900, 60 * 2 ** min(failures, 4))
            os.utime(backoff, (retry, retry))


if __name__ == '__main__':
    run()
