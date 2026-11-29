"""
S3 Index Browser — serves index.json files from Ceph RGW S3 as HTML pages.

Reads index.json from S3, renders it as a browsable HTML page.
Designed to be deployed as a K8s deployment behind envoy ingress.

Environment variables:
  S3_ENDPOINT_URL   — RGW endpoint (e.g. http://rook-ceph-rgw-ai-object-store.rook-ceph.svc:80)
  S3_ACCESS_KEY     — S3 access key (from K8s secret)
  S3_SECRET_KEY     — S3 secret key (from K8s secret)
  DEFAULT_BUCKET    — Default bucket to browse (default: ai-agents)
  LISTEN_PORT       — Port to listen on (default: 8080)
"""

import json
import os
import sys
from datetime import datetime, timezone

import boto3
from flask import Flask, Response, jsonify, redirect, render_template_string, request, send_file
from werkzeug.utils import secure_filename

app = Flask(__name__)

S3_ENDPOINT = os.environ.get("S3_ENDPOINT_URL", "http://rook-ceph-rgw-ai-object-store.rook-ceph.svc:80")
S3_ACCESS_KEY = os.environ.get("S3_ACCESS_KEY", "")
S3_SECRET_KEY = os.environ.get("S3_SECRET_KEY", "")
DEFAULT_BUCKET = os.environ.get("DEFAULT_BUCKET", "ai-agents")

s3_client = boto3.client(
    "s3",
    endpoint_url=S3_ENDPOINT,
    aws_access_key_id=S3_ACCESS_KEY,
    aws_secret_access_key=S3_SECRET_KEY,
    config=boto3.session.Config(
        signature_version="s3v4",
        retries={"max_attempts": 3, "mode": "standard"},
    ),
)

BROWSER_URL = "https://s3-browser.ai-agents.private/ui"
API_URL = "https://s3.ai-agents.private"

# ─── HTML Templates ───────────────────────────────────────────────────────────

HTML_TEMPLATE = """
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{ title }}</title>
<style>
  :root { --bg: #0d1117; --fg: #c9d1d9; --muted: #8b949e; --border: #30363d;
          --accent: #58a6ff; --green: #3fb950; --red: #f85149; --purple: #bc8cff;
          --card: #161b22; --hover: #1c2128; }
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif;
         background: var(--bg); color: var(--fg); padding: 24px; line-height: 1.5; }
  a { color: var(--accent); text-decoration: none; }
  a:hover { text-decoration: underline; }
  .header { max-width: 1200px; margin: 0 auto 24px; padding-bottom: 16px; border-bottom: 1px solid var(--border); }
  .header h1 { font-size: 24px; font-weight: 600; margin-bottom: 4px; }
  .header .subtitle { color: var(--muted); font-size: 14px; }
  .breadcrumb { max-width: 1200px; margin-bottom: 16px; font-size: 14px; color: var(--muted); }
  .breadcrumb a { color: var(--accent); }
  .stats { display: flex; gap: 24px; margin-bottom: 24px; flex-wrap: wrap; }
  .stat { background: var(--card); border: 1px solid var(--border); border-radius: 6px; padding: 12px 20px; }
  .stat .label { font-size: 12px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.5px; }
  .stat .value { font-size: 20px; font-weight: 600; margin-top: 2px; }
  .stat .value.green { color: var(--green); }
  .stat .value.accent { color: var(--accent); }
  table { width: 100%; max-width: 1200px; border-collapse: collapse; }
  thead th { text-align: left; padding: 10px 12px; font-size: 12px; color: var(--muted);
             text-transform: uppercase; letter-spacing: 0.5px; border-bottom: 1px solid var(--border); }
  tbody tr { border-bottom: 1px solid var(--border); }
  tbody tr:hover { background: var(--hover); }
  td { padding: 10px 12px; font-size: 14px; vertical-align: middle; }
  td.name { font-weight: 500; }
  td.name .icon { margin-right: 6px; }
  td.size { color: var(--muted); font-variant-numeric: tabular-nums; }
  td.mime { color: var(--muted); font-size: 12px; }
  .badge { display: inline-block; padding: 2px 8px; border-radius: 12px; font-size: 11px; font-weight: 500; }
  .badge.folder { background: #1f63eb20; color: var(--accent); }
  .badge.file { background: #30363d; color: var(--muted); }
  .badge.workflow { background: #3fb95020; color: var(--green); cursor: pointer; }
  .badge.danger { background: #f8514920; color: var(--red); cursor: pointer; }
  .badge.link { background: #bc8cff20; color: var(--purple); cursor: pointer; }
  .actions { display: flex; gap: 8px; flex-wrap: wrap; margin: 24px 0; max-width: 1200px; }
  .action-btn { display: inline-flex; align-items: center; gap: 6px; padding: 8px 16px;
                border-radius: 6px; border: 1px solid var(--border); background: var(--card);
                color: var(--fg); cursor: pointer; font-size: 14px; transition: all 0.15s; }
  .action-btn:hover { border-color: var(--accent); background: var(--hover); }
  .action-btn.workflow:hover { border-color: var(--green); color: var(--green); }
  .action-btn.danger:hover { border-color: var(--red); color: var(--red); }
  .links { margin: 16px 0; max-width: 1200px; font-size: 13px; color: var(--muted); }
  .links a { margin-right: 20px; }
  .empty { color: var(--muted); padding: 40px; text-align: center; font-size: 16px; }
  .timestamp { font-size: 12px; color: var(--muted); }
  footer { max-width: 1200px; margin: 32px auto 0; padding-top: 16px; border-top: 1px solid var(--border);
           font-size: 12px; color: var(--muted); text-align: center; }
</style>
</head>
<body>
<div class="header">
  <h1>{{ title }}</h1>
  <div class="subtitle">
    {% if team %}{{ team }}{% endif %}
    — S3 Object Storage
    <span class="timestamp">Updated: {{ updated }}</span>
  </div>
</div>

<div class="breadcrumb">
  <a href="/s3/browse/">{{ bucket }}</a>
  {% for part in path_parts %} / <a href="/s3/browse/{{ bucket }}/{{ part }}/"> {{ part }} </a> {% endfor %}
</div>

{% if summary %}
<div class="stats">
  {% if summary.total_files is defined %}
  <div class="stat"><div class="label">Files</div><div class="value accent">{{ summary.total_files }}</div></div>
  {% endif %}
  {% if summary.total_folders is defined %}
  <div class="stat"><div class="label">Folders</div><div class="value accent">{{ summary.total_folders }}</div></div>
  {% endif %}
  {% if summary.total_size_bytes is defined %}
  <div class="stat"><div class="label">Size</div><div class="value">{{ human_size(summary.total_size_bytes) }}</div></div>
  {% endif %}
  {% if summary.status is defined %}
  <div class="stat"><div class="label">Status</div><div class="value green">{{ summary.status }}</div></div>
  {% endif %}
  {% for k, v in summary.items() %}
    {% if k not in ['total_files','total_folders','total_size_bytes','status'] %}
  <div class="stat"><div class="label">{{ k.replace('_', ' ') | title }}</div><div class="value">{{ v }}</div></div>
    {% endif %}
  {% endfor %}
</div>
{% endif %}

{% if actions %}
<div class="actions">
  {% for action in actions %}
    {% if action.type == 'workflow' %}
    <button class="action-btn workflow" onclick="runWorkflow('{{ action.id }}', {{ action|tojson }})" title="{{ action.description }}">
      ⚡ {{ action.label }}
    </button>
    {% elif action.type == 'danger' %}
    <button class="action-btn danger" onclick="confirmDanger('{{ action.id }}', {{ action|tojson }})" title="{{ action.description }}">
      🗑 {{ action.label }}
    </button>
    {% elif action.type == 'link' or action.type == 'download' %}
    <a class="action-btn" href="{{ action.url }}" title="{{ action.description }}">
      🔗 {{ action.label }}
    </a>
    {% endif %}
  {% endfor %}
</div>
{% endif %}

{% if children %}
<table>
  <thead><tr><th>Name</th><th>Type</th><th>Size</th><th>Mime</th></tr></thead>
  <tbody>
    {% for child in children %}
    <tr>
      <td class="name">
        {% if child.type == 'folder' %}
          <a href="/s3/browse/{{ bucket }}/{{ child.s3_key }}/">
            <span class="icon">📁</span>{{ child.name }}
          </a>
        {% else %}
          <a href="{{ child.url or child.s3_key }}" target="_blank">
            <span class="icon">📄</span>{{ child.name }}
          </a>
        {% endif %}
      </td>
      <td><span class="badge {{ child.type }}">{{ child.type }}</span></td>
      <td class="size">{{ child.size_bytes | filesize if child.type == 'file' else (child.file_count or '?') + ' files' if child.type == 'folder' else '-' }}</td>
      <td class="mime">{{ child.mime if child.type == 'file' else '' }}</td>
    </tr>
    {% endfor %}
  </tbody>
</table>
{% else %}
<div class="empty">No items in this folder.</div>
{% endif %}

{% if links %}
<div class="links">
  {% if links.browser %}<a href="{{ links.browser }}" target="_blank">📂 S3 Ninja Browser</a>{% endif %}
  {% if links.raw_prefix %}<a href="{{ links.raw_prefix }}" target="_blank">📡 Raw S3 Prefix</a>{% endif %}
</div>
{% endif %}

<footer>S3 Index Browser — {{ bucket }} bucket — Powered by Ceph RGW</footer>

<script>
function runWorkflow(id, action) {
  if (action.workflow) {
    fetch('/s3/workflow/' + encodeURIComponent(action.workflow), {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify(action.params || {})
    }).then(r => r.json()).then(d => alert('Workflow triggered: ' + JSON.stringify(d)))
      .catch(e => alert('Workflow trigger failed: ' + e));
  }
}
function confirmDanger(id, action) {
  if (confirm('Are you sure you want to "' + action.label + '"?')) {
    runWorkflow(id, action);
  }
}
</script>
</body>
</html>
"""


# ─── Helpers ──────────────────────────────────────────────────────────────────

def human_size(n):
    """Convert bytes to human-readable size."""
    if n is None:
        return "-"
    for unit in ("B", "KB", "MB", "GB", "TB"):
        if abs(n) < 1024:
            return f"{n:.1f} {unit}"
        n /= 1024
    return f"{n:.1f} PB"


def fetch_index(bucket, key):
    """Fetch and parse an index.json from S3. Falls back to list_objects if missing."""
    try:
        resp = s3_client.get_object(Bucket=bucket, Key=key)
        return json.loads(resp["Body"].read().decode())
    except s3_client.exceptions.NoSuchKey:
        return None
    except Exception:
        return None


def fallback_list(bucket, prefix=""):
    """Build index from S3 list_objects when no index.json exists."""
    children = []
    total_size = 0
    file_count = 0
    try:
        resp = s3_client.list_objects_v2(Bucket=bucket, Prefix=prefix, Delimiter="/")
        for cp in resp.get("CommonPrefixes", []):
            name = cp["Prefix"].replace(prefix, "").rstrip("/")
            sub_count = s3_client.list_objects_v2(Bucket=bucket, Prefix=cp["Prefix"]).get("KeyCount", "?")
            children.append({
                "name": name + "/",
                "type": "folder",
                "s3_key": cp["Prefix"],
                "file_count": sub_count,
                "url": f"/s3/browse/{bucket}/{cp['Prefix']}",
            })
        for obj in resp.get("Contents", []):
            key = obj["Key"]
            if key.endswith("/"):
                continue
            name = key.replace(prefix, "").rstrip("/")
            url = f"{API_URL}/{bucket}/{key}" if key else f"{API_URL}/{bucket}/"
            children.append({
                "name": name,
                "type": "file",
                "s3_key": key,
                "size_bytes": obj.get("Size", 0),
                "mime": obj.get("ContentType", ""),
                "url": url,
            })
            total_size += obj.get("Size", 0)
            file_count += 1
    except Exception as e:
        return {"error": str(e), "children": []}
    return {
        "folder": prefix or "/",
        "updated": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "summary": {"total_files": file_count, "total_size_bytes": total_size},
        "children": children,
        "links": {"browser": f"{BROWSER_URL}/ui?bucket={bucket}&prefix={prefix}",
                  "raw_prefix": f"{API_URL}/{bucket}/{prefix}" if prefix else f"{API_URL}/{bucket}/"},
    }


# ─── Routes ───────────────────────────────────────────────────────────────────

@app.route("/")
def root():
    """Root: redirect based on hostname, or list bucket."""
    host = request.host.split(':')[0]
    if host == "s3-browser.ai-agents.private":
        return redirect("/s3/browse/ai-agents/job-opportunity/")
    elif host == "s3.ai-agents.private":
        return redirect("/s3/browse/ai-agents/")
    try:
        resp = s3_client.list_objects_v2(Bucket=DEFAULT_BUCKET, Delimiter="/")
        children = []
        total_files = 0
        total_size = 0
        total_folders = 0
        for cp in resp.get("CommonPrefixes", []):
            name = cp["Prefix"].rstrip("/").split("/")[-1]
            sub = s3_client.list_objects_v2(Bucket=DEFAULT_BUCKET, Prefix=cp["Prefix"])
            total_folders += 1
            total_files += sub.get("KeyCount", 0)
            children.append({
                "name": name + "/",
                "type": "folder",
                "s3_key": cp["Prefix"],
                "file_count": sub.get("KeyCount", 0),
                "url": f"/s3/browse/{DEFAULT_BUCKET}/{cp['Prefix']}",
            })
        for obj in resp.get("Contents", []):
            key = obj["Key"]
            if "/" in key:
                continue
            total_files += 1
            total_size += obj.get("Size", 0)
            children.append({
                "name": key,
                "type": "file",
                "s3_key": key,
                "size_bytes": obj.get("Size", 0),
                "url": f"{API_URL}/{DEFAULT_BUCKET}/{key}",
            })
        return render_template_string(HTML_TEMPLATE,
            title=DEFAULT_BUCKET,
            bucket=DEFAULT_BUCKET,
            team="",
            updated=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
            summary={"total_files": total_files, "total_folders": total_folders, "total_size_bytes": total_size},
            children=children,
            actions=[],
            links={"browser": f"{BROWSER_URL}/ui?bucket={DEFAULT_BUCKET}",
                   "raw_prefix": f"{API_URL}/{DEFAULT_BUCKET}/"},
            path_parts=[],
            human_size=human_size,
        )
    except Exception as e:
        return render_template_string(HTML_TEMPLATE,
            title="Error", bucket=DEFAULT_BUCKET, team="",
            updated="", summary={}, children=[], actions=[], links={},
            path_parts=[], human_size=human_size, error=str(e))


@app.route("/s3/browse/<path:path>")
def browse(path):
    """Browse a bucket folder. path = bucket/prefix or bucket/folder/prefix."""
    parts = path.split("/")
    bucket = parts[0] if parts else DEFAULT_BUCKET
    prefix = "/".join(parts[1:]).rstrip("/") + "/" if len(parts) > 1 else ""

    # Try to read index.json
    idx_key = prefix + "index.json" if prefix else "index.json"
    idx = fetch_index(bucket, idx_key)

    if idx and not idx.get("error"):
        # Render from index.json
        children = idx.get("children", [])
        actions = idx.get("actions", [])
        summary = idx.get("summary", {})
        links = idx.get("links", {})
        team = idx.get("team", "")
        title = idx.get("team", bucket)
        updated = idx.get("updated", "")
        path_parts_raw = prefix.rstrip("/").split("/")
        return render_template_string(HTML_TEMPLATE,
            title=title, bucket=bucket, team=team,
            updated=updated, summary=summary, children=children,
            actions=actions, links=links,
            path_parts=path_parts_raw,
            human_size=human_size)

    # Fall back to S3 list_objects
    fb = fallback_list(bucket, prefix)
    children = fb.get("children", [])
    summary = fb.get("summary", {})
    links = fb.get("links", {})
    path_parts_raw = prefix.rstrip("/").split("/") if prefix else []
    return render_template_string(HTML_TEMPLATE,
        title=bucket + (f"/{prefix.rstrip('/')}" if prefix else ""),
        bucket=bucket, team="",
        updated=fb.get("updated", ""), summary=summary, children=children,
        actions=[], links=links,
        path_parts=path_parts_raw,
        human_size=human_size)


@app.route("/s3/json/<path:path>")
def browse_json(path):
    """Return index.json or fallback as raw JSON (for Playwright testing)."""
    parts = path.split("/")
    bucket = parts[0] if parts else DEFAULT_BUCKET
    prefix = "/".join(parts[1:]).rstrip("/") + "/" if len(parts) > 1 else ""

    idx_key = prefix + "index.json" if prefix else "index.json"
    idx = fetch_index(bucket, idx_key)
    if idx and not idx.get("error"):
        return jsonify(idx)

    fb = fallback_list(bucket, prefix)
    return jsonify(fb)


@app.route("/s3/workflow/<workflow_id>", methods=["POST"])
def trigger_workflow(workflow_id):
    """Trigger a Temporal workflow (stub — wire to actual Temporal endpoint)."""
    data = request.get_json(silent=True) or {}
    return jsonify({
        "workflow_id": workflow_id,
        "params": data,
        "status": "triggered",
        "note": "Wire this to Temporal gRPC endpoint",
    })


@app.route("/s3/ping")
def ping():
    """Health check."""
    try:
        s3_client.list_buckets()
        return jsonify({"status": "ok", "bucket": DEFAULT_BUCKET})
    except Exception as e:
        return jsonify({"status": "error", "error": str(e)}), 500


if __name__ == "__main__":
    port = int(os.environ.get("LISTEN_PORT", "8080"))
    print(f"S3 Index Browser starting on :{port} (bucket={DEFAULT_BUCKET}, endpoint={S3_ENDPOINT})")
    app.run(host="0.0.0.0", port=port)
