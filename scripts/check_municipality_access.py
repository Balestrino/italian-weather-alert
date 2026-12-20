#!/usr/bin/env python3
"""Read-only development API check. Run on each intended reader with Python 3."""
import http.client
import json
import os
import sys
from urllib.parse import urlsplit


def check(base):
    url = urlsplit(base)
    if (url.scheme != "http" or not url.hostname or url.username is not None
            or url.path not in ("", "/") or url.query or url.fragment or not url.port):
        raise ValueError("expected an HTTP origin with an explicit port")

    # Connect directly. Never use an inherited HTTP proxy or follow a redirect.
    def get(path, expected, *, payload=False):
        conn = http.client.HTTPConnection(url.hostname, url.port, timeout=30)
        try:
            conn.request("GET", path, headers={"Accept": "application/json"})
            response = conn.getresponse()
            if response.status != expected:
                raise RuntimeError(f"{path} returned HTTP {response.status}, expected {expected}")
            if payload:
                if response.headers.get_content_type() != "application/json":
                    raise RuntimeError("expected a JSON situation")
                limit = 4 * 1024 * 1024
                body = response.read(limit + 1)
                if len(body) > limit:
                    raise RuntimeError("situation exceeds check size limit")
                return json.loads(body)
        finally:
            conn.close()

    get("/health/ready", 200)
    get("/admin/status", 404)
    result = get("/v1/municipalities/050004/situation", 200, payload=True)
    data = result["data"]
    if (data["municipality"]["istat"] != "050004"
            or not isinstance(data["source_summaries"], dict)
            or not {"regional", "municipal", "cittadino_informato"} <= data["source_summaries"].keys()
            or not isinstance(data["processed_data"]["regional_alerts"], list)
            or not isinstance(data["processed_data"]["local_measures"], list)
            or not result["meta"]["evaluation_time"]
            or not isinstance(result["meta"]["limitations"], list)):
        raise ValueError("unexpected municipality response")


if __name__ == "__main__":
    try:
        check(os.environ.get("IWA_BASE_URL", ""))
    except RuntimeError as error:
        sys.exit(f"FAIL — {error}")
    except (OSError, http.client.HTTPException, KeyError, TypeError, ValueError) as error:
        sys.exit(f"FAIL — {type(error).__name__}. Check IWA_BASE_URL, peer policy and response format.")
    print("PASS — API ready, admin excluded, Calcinaia (050004) response received. "
          "This does not verify alert status or freshness.")
