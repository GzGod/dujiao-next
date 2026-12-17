#!/usr/bin/env python3
"""Add newly verified storefronts to Turnstile, without changing checkout policy."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request

CONFIG = Path("/root/aishop-payment-challenge-20261214.env")
PREFIX = "PAYMENT_TURNSTILE_WIDGETS="
LIMIT = 10
SQL = """
SELECT DISTINCT lower(trim(trailing '.' from d.domain))
FROM reseller_domains d JOIN reseller_profiles p ON p.id=d.reseller_id
WHERE d.status='active' AND d.verification_status='verified' AND p.status='active'
  AND d.deleted_at IS NULL AND p.deleted_at IS NULL
ORDER BY 1
"""
LABEL = re.compile(r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?")


def active_hosts():
    rows = subprocess.check_output(
        ["/usr/sbin/runuser", "-u", "postgres", "--", "psql", "-XAt0", "-v", "ON_ERROR_STOP=1",
         "-d", "aishop_production", "-c", SQL],
        text=True, timeout=15, env={"PATH": "/usr/bin:/bin"})
    hosts = set(rows.rstrip("\0").split("\0")) if rows else set()
    for host in hosts:
        if len(host) > 253 or "." not in host or not all(LABEL.fullmatch(s) for s in host.split(".")):
            raise ValueError("invalid verified hostname")
    return hosts


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def api(method, suffix="", data=None):
    account = os.environ["CF_ACCOUNT_ID"]
    if not re.fullmatch("[a-fA-F0-9]{32}", account):
        raise ValueError("invalid account id")
    req = urllib.request.Request(
        f"https://api.cloudflare.com/client/v4/accounts/{account}/challenges/widgets{suffix}",
        method=method, data=json.dumps(data).encode() if data is not None else None,
        headers={"Authorization": "Bearer " + os.environ["CF_API_TOKEN"],
                 "Content-Type": "application/json", "User-Agent": "AIshop-Turnstile/1"})
    with urllib.request.build_opener(NoRedirect()).open(req, timeout=12) as resp:
        payload = json.load(resp)
    if payload["success"] is not True:
        raise RuntimeError("Cloudflare rejected request")
    return payload["result"]


def check_widget(group):
    widget = api("GET", "/" + group["site_key"])
    if (widget["sitekey"] != group["site_key"] or widget.get("secret", group["secret_key"]) != group["secret_key"]
            or not isinstance(widget["domains"], list)):
        raise ValueError("unexpected widget")
    return widget


def new_group(number, hosts):
    name = f"AIshop checkout {number}"
    # A previous POST might have succeeded just before a timeout or local rollback.
    matches = [w for w in api("GET", "?per_page=100") if w["name"] == name]
    if matches:
        if len(matches) != 1 or not set(matches[0]["domains"]).intersection(hosts):
            raise ValueError("unexpected widget with reserved name")
        widget = api("GET", "/" + matches[0]["sitekey"])
    else:
        widget = api("POST", "", {"domains": hosts[:LIMIT], "name": name, "mode": "managed"})
    if not widget["secret"] or widget["mode"] != "managed":
        raise ValueError("invalid new widget")
    return {"hosts": [], "site_key": widget["sitekey"], "secret_key": widget["secret"]}


def assign(groups, missing):
    # First widget includes the main shop. Never PUT into this group.
    candidates = groups[1:]
    while missing:
        if candidates:
            group = candidates.pop()
        else:
            group = new_group(len(groups) + 1, sorted(missing))
            groups.append(group)
        widget = check_widget(group)
        domains = set(widget["domains"])
        existing = missing & domains
        additions = sorted(missing - domains)[:max(0, LIMIT - len(domains))]
        if additions:
            settings = {k: widget[k] for k in ("name", "mode", "clearance_level", "region",
                        "bot_fight_mode", "ephemeral_id", "offlabel") if k in widget}
            settings["domains"] = widget["domains"] + additions
            api("PUT", "/" + group["site_key"], settings)
            confirmed = check_widget(group)
            if not set(settings["domains"]).issubset(confirmed["domains"]):
                raise RuntimeError("unconfirmed domain update")
        claimed = existing.union(additions)
        if not claimed and not group["hosts"]:
            raise RuntimeError("empty new widget")
        group["hosts"].extend(sorted(claimed))
        missing.difference_update(claimed)


def atomic_write(content):
    with tempfile.NamedTemporaryFile(dir=CONFIG.parent, delete=False) as f:
        try:
            f.write(content.encode())
            f.flush()
            os.fsync(f.fileno())
            os.replace(f.name, CONFIG)
        finally:
            Path(f.name).unlink(missing_ok=True)


def restart():
    subprocess.run(["systemctl", "restart", "aishop-live"], check=True, timeout=90)


def ready(added):
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    for host, key in added.items():
        req = urllib.request.Request("http://127.0.0.1:18320/api/v1/public/payment-challenge",
                                     headers={"Host": host})
        with opener.open(req, timeout=3) as response:
            data = json.load(response)["data"]
        if data.get("enabled") is not True or data.get("site_key") != key:
            return False
    return True


def publish(old, updated, added):
    if CONFIG.read_text() != old:
        raise RuntimeError("concurrent configuration change")
    # Durable intent: retry activation after a crash between replace and restart.
    marker = CONFIG.with_suffix(".sync-pending")
    marker.write_text(json.dumps(added))
    atomic_write(updated)
    try:
        restart()
        for _ in range(10):
            time.sleep(1)
            try:
                if ready(added):
                    marker.unlink(missing_ok=True)
                    return
            except (OSError, ValueError, KeyError):
                continue
        raise RuntimeError("checkout probe failed")
    except Exception:
        if CONFIG.read_text() == updated:
            print("Restoring previous checkout settings", file=sys.stderr)
            atomic_write(old)
            restart()
            marker.unlink(missing_ok=True)
        raise


def sync(dry_run=False, check_api=False):
    old = CONFIG.read_text()
    line, = [s for s in old.splitlines() if s.startswith(PREFIX)]
    groups = json.loads(line[len(PREFIX):].strip().strip("'"))
    if not groups or not all(g["site_key"] and g["secret_key"] and isinstance(g["hosts"], list)
                             for g in groups):
        raise ValueError("invalid checkout settings")
    if check_api:
        for group in groups:
            check_widget(group)
        print("Cloudflare widget reads OK", len(groups))
        return
    marker = CONFIG.with_suffix(".sync-pending")
    if not dry_run and marker.exists():
        intent = json.loads(marker.read_text())
        mapped = {h: g["site_key"] for g in groups for h in g["hosts"]}
        if intent and all(mapped.get(h) == k for h, k in intent.items()):
            restart()
            time.sleep(4)
            if not ready(intent):
                raise RuntimeError("interrupted activation not ready")
        marker.unlink(missing_ok=True)
    active = active_hosts()
    missing = active - {host.lower().rstrip(".") for g in groups for host in g["hosts"]}
    print("active", len(active), "missing", len(missing), *sorted(missing))
    if dry_run or not missing:
        return
    missing = set(sorted(missing)[:10])
    assign(groups, missing.copy())
    added = {host: g["site_key"] for g in groups for host in g["hosts"] if host in missing}
    if set(added) != missing or not missing.issubset(active_hosts()):
        raise RuntimeError("domain set changed")
    encoded = json.dumps(groups, separators=(",", ":"))
    if "'" in encoded:
        raise ValueError("invalid environment value")
    updated = old.replace(line, PREFIX + "'" + encoded + "'", 1)
    publish(old, updated, added)
    print("Checkout settings updated", len(added))


def main():
    parser = argparse.ArgumentParser()
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--dry-run", action="store_true")
    mode.add_argument("--check-api", action="store_true")
    args = parser.parse_args()
    with open("/run/aishop-turnstile-sync.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        sync(args.dry_run, args.check_api)


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        # Do not log environment values, response bodies or tokens.
        print("Turnstile sync failed", type(exc).__name__, getattr(exc, "code", ""), file=sys.stderr)
        sys.exit(1)
