"""
S3 Index Sync Agent — populates S3 buckets with index.json files.

Reads job-opportunity tracker data (tracker.json) and uploads it to S3,
creating the folder structure and index.json files per AC-3.

Usage:
  python s3_sync.py [--bucket BUCKET] [--tracker TRACKER_FILE] [--dry-run] [--force]

Environment:
  S3_ENDPOINT_URL  — RGW endpoint (default from env or cluster-internal)
  S3_ACCESS_KEY    — S3 access key
  S3_SECRET_KEY    — S3 secret key
"""

import argparse
import hashlib
import json
import os
import sys
from datetime import datetime, timezone
from pathlib import PurePosixPath

import boto3

# ─── Defaults ─────────────────────────────────────────────────────────────────

S3_ENDPOINT = os.environ.get(
    "S3_ENDPOINT_URL",
    "http://rook-ceph-rgw-ai-object-store.rook-ceph.svc:80",
)
S3_ACCESS_KEY = os.environ.get("S3_ACCESS_KEY", "")
S3_SECRET_KEY = os.environ.get("S3_SECRET_KEY", "")

API_URL = "https://s3.ai-agents.private"
BROWSER_URL = "https://s3-browser.ai-agents.private/ui"

# ─── S3 Client ────────────────────────────────────────────────────────────────

def get_s3():
    return boto3.client(
        "s3",
        endpoint_url=S3_ENDPOINT,
        aws_access_key_id=S3_ACCESS_KEY,
        aws_secret_access_key=S3_SECRET_KEY,
        config=boto3.session.Config(
            signature_version="s3v4",
            retries={"max_attempts": 3, "mode": "standard"},
        ),
    )


# ─── Bucket Initialization ────────────────────────────────────────────────────

BUCKET_ROOT_INDEX = {
    "bucket": "ai-agents",
    "updated": "",
    "summary": {"total_folders": 0, "total_files": 0, "total_size_bytes": 0},
    "teams": [
        {
            "name": "job-opportunity",
            "type": "agent-team",
            "s3_key": "job-opportunity/",
            "url": f"{API_URL}/ai-agents/job-opportunity/",
            "browser": f"{BROWSER_URL}/ui?bucket=ai-agents&prefix=job-opportunity/",
            "description": "Job opportunity research and application pipeline",
        },
        {"name": "backups", "type": "system", "s3_key": "backups/"},
    ],
}

JOB_OPP_INDEX = {
    "folder": "job-opportunity/",
    "team": "Job Opportunity Agent Team",
    "updated": "",
    "summary": {
        "total_opportunities": 0,
        "active": 0,
        "applied": 0,
        "archived": 0,
        "total_files": 0,
        "total_size_bytes": 0,
    },
    "children": [
        {
            "name": "tracker/",
            "type": "folder",
            "s3_key": "job-opportunity/tracker/",
            "description": "Job opportunity tracker data",
        },
        {
            "name": "agents/",
            "type": "folder",
            "s3_key": "job-opportunity/agents/",
            "description": "Per-agent sub-teams (niche-finder, niche-researcher, niche-presenter)",
        },
        {
            "name": "templates/",
            "type": "folder",
            "s3_key": "job-opportunity/templates/",
            "description": "Resume and cover-letter templates",
        },
    ],
    "actions": [
        {
            "id": "scan-new-jobs",
            "label": "Scan for New Jobs",
            "description": "Run the initial job opportunity scan",
            "type": "workflow",
            "workflow": "job-initial-scan",
            "target": "tracker/",
        },
        {
            "id": "export-tracker",
            "label": "Export Tracker",
            "description": "Download tracker.json as a single file",
            "type": "download",
            "target": "tracker/tracker.json",
        },
    ],
    "links": {
        "browser": f"{BROWSER_URL}/ui?bucket=ai-agents&prefix=job-opportunity/",
        "raw_prefix": f"{API_URL}/ai-agents/job-opportunity/",
    },
}

TRACKER_INDEX_TEMPLATE = {
    "folder": "",
    "updated": "",
    "summary": {"total_opportunities": 0, "active": 0, "applied": 0, "archived": 0, "total_files": 0, "total_size_bytes": 0},
    "children": [],
    "actions": [
        {
            "id": "scan-new-jobs",
            "label": "Scan for New Jobs",
            "description": "Run the initial job opportunity scan",
            "type": "workflow",
            "workflow": "job-initial-scan",
        },
        {
            "id": "export-tracker",
            "label": "Export Tracker",
            "description": "Download tracker.json",
            "type": "download",
        },
    ],
    "links": {"browser": "", "raw_prefix": ""},
}

AGENTS_INDEX_TEMPLATE = {
    "folder": "job-opportunity/agents/",
    "updated": "",
    "summary": {"total_files": 0},
    "children": [
        {
            "name": "niche-finder/",
            "type": "folder",
            "s3_key": "job-opportunity/agents/niche-finder/",
            "description": "NicheFinder agent output",
        },
        {
            "name": "niche-researcher/",
            "type": "folder",
            "s3_key": "job-opportunity/agents/niche-researcher/",
            "description": "NicheResearcher agent output",
        },
        {
            "name": "niche-presenter/",
            "type": "folder",
            "s3_key": "job-opportunity/agents/niche-presenter/",
            "description": "NichePresenter agent output",
        },
    ],
    "links": {"browser": "", "raw_prefix": ""},
}


def ensure_buckets(s3, buckets):
    """Create buckets that don't exist yet."""
    existing = set()
    try:
        resp = s3.list_buckets()
        existing = {b["Name"] for b in resp.get("Buckets", [])}
    except Exception:
        pass

    created = []
    for bucket in buckets:
        if bucket not in existing:
            try:
                s3.create_bucket(Bucket=bucket)
                created.append(bucket)
                print(f"  Created bucket: {bucket}")
            except Exception as e:
                print(f"  Bucket {bucket} creation skipped: {e}")
        else:
            print(f"  Bucket exists: {bucket}")
    return created


def upload_json(s3, bucket, key, data):
    """Upload a JSON object to S3."""
    body = json.dumps(data, indent=2).encode("utf-8")
    s3.put_object(Bucket=bucket, Key=key, Body=body, ContentType="application/json")
    return key, len(body)


def upload_file(s3, bucket, key, file_path, content_type=None):
    """Upload a file to S3."""
    ct = content_type or (
        "application/json" if file_path.endswith(".json") else "text/plain"
    )
    with open(file_path, "rb") as f:
        data = f.read()
    s3.put_object(Bucket=bucket, Key=key, Body=data, ContentType=ct)
    return key, len(data)


def human_size(n):
    if n < 1024:
        return f"{n} B"
    elif n < 1024 * 1024:
        return f"{n / 1024:.1f} KB"
    elif n < 1024 * 1024 * 1024:
        return f"{n / 1024 / 1024:.1f} MB"
    return f"{n / 1024 / 1024 / 1024:.1f} GB"


# ─── Tracker Processing ───────────────────────────────────────────────────────

def load_tracker(path):
    """Load tracker.json from file or generate sample data."""
    if os.path.exists(path):
        with open(path) as f:
            return json.load(f)
    print(f"  No tracker file at {path}, generating sample structure.")
    return {"jobs": [], "updated": datetime.now(timezone.utc).isoformat()}


def process_tracker(s3, bucket, tracker, tracker_path, force=False):
    """Upload tracker.json and build folder structure with index files."""
    ops = []
    now = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")

    # Upload tracker.json
    tracker_key = "job-opportunity/tracker/tracker.json"
    ops.append(("upload", tracker_key, tracker_path, "application/json"))

    # Build tracker index
    jobs = tracker.get("jobs", [])
    active = sum(1 for j in jobs if j.get("status") not in ("applied", "archived", "closed"))
    applied = sum(1 for j in jobs if j.get("status") == "applied")
    archived = sum(1 for j in jobs if j.get("status") == "archived")

    children = []
    for job in jobs:
        job_id = job.get("id", job.get("company", "unknown"))
        children.append({
            "name": f"{job_id}/",
            "type": "folder",
            "s3_key": f"job-opportunity/tracker/{job_id}/",
            "url": f"/s3/browse/{bucket}/job-opportunity/tracker/{job_id}/",
            "file_count": 3,
            "description": f"{job.get('company', job_id)} — {job.get('status', 'unknown')}",
        })

    tracker_index = {
        "folder": "job-opportunity/tracker/",
        "updated": now,
        "summary": {
            "total_opportunities": len(jobs),
            "active": active,
            "applied": applied,
            "archived": archived,
            "total_files": len(jobs) * 3,
            "total_size_bytes": 0,
        },
        "children": children,
        "actions": [
            {
                "id": "scan-new-jobs",
                "label": "Scan for New Jobs",
                "description": "Run the initial job opportunity scan",
                "type": "workflow",
                "workflow": "job-initial-scan",
            },
            {
                "id": "export-tracker",
                "label": "Export Tracker",
                "description": "Download tracker.json as a single file",
                "type": "download",
                "target": "tracker/tracker.json",
            },
        ],
        "links": {
            "browser": f"{BROWSER_URL}/ui?bucket={bucket}&prefix=job-opportunity/tracker/",
            "raw_prefix": f"{API_URL}/{bucket}/job-opportunity/tracker/",
        },
    }
    ops.append(("json", "job-opportunity/tracker/index.json", tracker_index))

    # Build agents index
    agents_index = {
        "folder": "job-opportunity/agents/",
        "updated": now,
        "summary": {"total_files": 0, "agents": 3},
        "children": [
            {
                "name": "niche-finder/",
                "type": "folder",
                "s3_key": "job-opportunity/agents/niche-finder/",
                "url": f"/s3/browse/{bucket}/job-opportunity/agents/niche-finder/",
                "description": "NicheFinder agent output",
            },
            {
                "name": "niche-researcher/",
                "type": "folder",
                "s3_key": "job-opportunity/agents/niche-researcher/",
                "url": f"/s3/browse/{bucket}/job-opportunity/agents/niche-researcher/",
                "description": "NicheResearcher agent output",
            },
            {
                "name": "niche-presenter/",
                "type": "folder",
                "s3_key": "job-opportunity/agents/niche-presenter/",
                "url": f"/s3/browse/{bucket}/job-opportunity/agents/niche-presenter/",
                "description": "NichePresenter agent output",
            },
        ],
        "actions": [],
        "links": {
            "browser": f"{BROWSER_URL}/ui?bucket={bucket}&prefix=job-opportunity/agents/",
            "raw_prefix": f"{API_URL}/{bucket}/job-opportunity/agents/",
        },
    }
    ops.append(("json", "job-opportunity/agents/index.json", agents_index))

    # Build templates index
    templates_index = {
        "folder": "job-opportunity/templates/",
        "updated": now,
        "summary": {"total_files": 0},
        "children": [
            {
                "name": "resume-base.md",
                "type": "file",
                "s3_key": "job-opportunity/templates/resume-base.md",
                "size_bytes": 0,
                "mime": "text/markdown",
                "url": f"{API_URL}/{bucket}/job-opportunity/templates/resume-base.md",
            },
            {
                "name": "cover-letter-base.md",
                "type": "file",
                "s3_key": "job-opportunity/templates/cover-letter-base.md",
                "size_bytes": 0,
                "mime": "text/markdown",
                "url": f"{API_URL}/{bucket}/job-opportunity/templates/cover-letter-base.md",
            },
        ],
        "actions": [],
        "links": {
            "browser": f"{BROWSER_URL}/ui?bucket={bucket}&prefix=job-opportunity/templates/",
            "raw_prefix": f"{API_URL}/{bucket}/job-opportunity/templates/",
        },
    }
    ops.append(("json", "job-opportunity/templates/index.json", templates_index))

    # Upload each operation
    print(f"\nUploading {len(ops)} objects to s3://{bucket}/:")
    uploaded = 0
    errors = 0
    for op_type, key, source, *rest in ops:
        try:
            if op_type == "upload":
                fpath, ct = source, rest[0] if rest else None
                _, size = upload_file(s3, bucket, key, fpath, ct)
                print(f"  ✓ {key} ({human_size(size)})")
            elif op_type == "json":
                _, size = upload_json(s3, bucket, key, source)
                print(f"  ✓ {key} ({human_size(size)})")
            uploaded += 1
        except Exception as e:
            print(f"  ✗ {key}: {e}")
            errors += 1

    print(f"\nUploaded: {uploaded}, Errors: {errors}")
    return uploaded, errors


# ─── Main ──────────────────────────────────────────────────────────────────────

def main():
    parser = argparse.ArgumentParser(description="S3 Index Sync Agent")
    parser.add_argument("--bucket", default="ai-agents", help="S3 bucket name")
    parser.add_argument(
        "--tracker",
        default=os.environ.get(
            "TRACKER_FILE",
            str(PurePosixPath(__file__).parent.parent / ".job-tracker-backup" / "tracker.json"),
        ),
        help="Path to tracker.json file",
    )
    parser.add_argument("--dry-run", action="store_true", help="Show what would be uploaded")
    parser.add_argument("--force", action="store_true", help="Overwrite existing index files")
    args = parser.parse_args()

    if not S3_ACCESS_KEY or not S3_SECRET_KEY:
        print("ERROR: S3_ACCESS_KEY and S3_SECRET_KEY environment variables required.")
        print("Run: export S3_ACCESS_KEY=... S3_SECRET_KEY=...")
        sys.exit(1)

    s3 = get_s3()

    # Step 1: Ensure bucket exists
    print(f"\n=== Step 1: Ensure bucket exists ===")
    ensure_buckets(s3, [args.bucket])

    # Step 2: Upload root index.json
    print(f"\n=== Step 2: Upload root index.json ===")
    now = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    root_idx = dict(BUCKET_ROOT_INDEX)
    root_idx["updated"] = now
    try:
        upload_json(s3, args.bucket, "index.json", root_idx)
        print(f"  ✓ index.json")
    except Exception as e:
        print(f"  ✗ index.json: {e}")

    # Step 3: Upload job-opportunity index
    print(f"\n=== Step 3: Upload job-opportunity index.json ===")
    job_idx = dict(JOB_OPP_INDEX)
    job_idx["updated"] = now
    try:
        upload_json(s3, args.bucket, "job-opportunity/index.json", job_idx)
        print(f"  ✓ job-opportunity/index.json")
    except Exception as e:
        print(f"  ✗ job-opportunity/index.json: {e}")

    # Step 4: Process tracker
    print(f"\n=== Step 4: Process tracker ===")
    tracker = load_tracker(args.tracker)
    if args.dry_run:
        print(f"  Dry run: would upload tracker.json and index files")
        return
    process_tracker(s3, args.bucket, tracker, args.tracker, force=args.force)

    # Step 5: Verify
    print(f"\n=== Step 5: Verify ===")
    try:
        resp = s3.list_objects_v2(Bucket=args.bucket, Delimiter="/")
        objs = resp.get("Contents", [])
        print(f"  Bucket {args.bucket} now has {len(objs)} objects:")
        for obj in objs:
            print(f"    {obj['Key']} ({human_size(obj['Size'])})")
    except Exception as e:
        print(f"  Verification error: {e}")

    print(f"\n=== Done ===")
    print(f"Browse at: https://s3-index.ai-agents.private/")
    print(f"API at:    https://s3.ai-agents.private/{args.bucket}/")


if __name__ == "__main__":
    main()
