import json
import unittest
from unittest.mock import patch

from scripts.check_municipality_access import check


class ReaderTest(unittest.TestCase):
    def setUp(self):
        self.base = "http://reader.example.test:8080"
        self.data = {
            "municipality": {"istat": "050004"},
            "source_summaries": dict.fromkeys(("regional", "municipal", "cittadino_informato"), {}),
            "processed_data": {"regional_alerts": [], "local_measures": []},
        }
        self.meta = {"evaluation_time": "2026-01-01T00:00:00Z", "limitations": ["partial"]}

    def run_check(self, admin_status=404):
        with patch("http.client.HTTPConnection") as connect:
            conn = connect.return_value
            response = conn.getresponse.return_value
            response.headers.get_content_type.return_value = "application/json"
            response.read.return_value = json.dumps({"data": self.data, "meta": self.meta}).encode()

            def request(method, path, **kwargs):
                self.assertEqual(method, "GET")
                response.status = {
                    "/health/ready": 200,
                    "/admin/status": admin_status,
                    "/v1/municipalities/050004/situation": 200,
                }[path]

            conn.request.side_effect = request
            check(self.base)
            self.assertEqual(conn.request.call_count, 3)

    def test_partial_data_still_confirms_connectivity(self):
        self.run_check()

    def test_rejects_admin_access_and_redirects(self):
        for status in (200, 302):
            with self.subTest(status=status), self.assertRaises(RuntimeError):
                self.run_check(status)

    def test_wrong_municipality(self):
        self.data["municipality"]["istat"] = "050008"
        with self.assertRaises(ValueError):
            self.run_check()

    def test_rejects_credentials_and_paths_before_connecting(self):
        for url in ("http://user@reader.example.test:8080", self.base + "/admin"):
            with self.assertRaises(ValueError):
                check(url)
