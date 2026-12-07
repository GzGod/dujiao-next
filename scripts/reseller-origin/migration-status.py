#!/usr/bin/python3
"""Advance existing DNS-01 migrations after the installed and public routes pass."""
import json
import re
import subprocess
import time
from pathlib import Path

def sql(query, **params):
    args = ['runuser', '-u', 'postgres', '--', 'psql', '-XAtq', '-v', 'ON_ERROR_STOP=1', '-d', 'aishop_production']
    for key, val in params.items():
        args.extend(['-v', key + '=' + val])
    return subprocess.check_output(args, input=query, text=True).splitlines()

def reaches_store(host, local):
    args = ['curl', '--noproxy', '*', '--proto', '=https', '--max-time', '8', '--fail', '--silent', '-i']
    if local:
        args += ['--resolve', host + ':443:127.0.0.1']
    args += ['https://' + host + '/api/v1/public/config?migration_check=' + str(time.time_ns())]
    try:
        raw = subprocess.check_output(args).decode()
        headers, body = raw.split('\r\n\r\n', 1)
        tenant = json.loads(body)['data']['tenant']
        return ('x-storefront-origin: vps-direct' in headers.lower().split('\r\n')
                and tenant['mode'] == 'reseller' and tenant['host'] == host)
    except (subprocess.CalledProcessError, ValueError, KeyError, TypeError):
        return False

def main():
    rows = sql("""SELECT domain FROM reseller_domains WHERE deleted_at IS NULL AND status='active'
        AND dns->>'txt_host' LIKE '_acme-challenge%' AND dns->>'status' IN ('pending_tls','pending_dns');""")
    for host in rows:
        if not re.fullmatch(r'[a-z0-9]+(?:[a-z0-9.-]*[a-z0-9])?', host):
            continue
        if not Path('/etc/nginx/sites-enabled/zz-aishop-reseller-' + host).is_symlink():
            continue
        if not reaches_store(host, True):
            continue
        state = 'ready' if reaches_store(host, False) else 'pending_dns'
        sql("""UPDATE reseller_domains SET dns=(dns::jsonb || jsonb_build_object('status', :'state'::text, 'updated_at', now()))::json,
            updated_at=now() WHERE domain=:'host' AND deleted_at IS NULL AND status='active'
            AND split_part(dns->>'txt_host','.',1)='_acme-challenge'
            AND dns->>'status' IN ('pending_tls','pending_dns') AND dns->>'status' <> :'state';""",host=host,state=state)

if __name__ == '__main__':
    main()
