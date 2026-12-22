"""Offline regression checks for public release links and safety disclosures."""
from html.parser import HTMLParser
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
ASSET = "https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/"
RELEASE = "https://github.com/reallabsprojects/RealVPNX/releases/tag/v1.6.3"
GUIDE = "https://github.com/reallabsprojects/RealVPNX/blob/main/docs/verify-installers.md"


class Document(HTMLParser):
    def __init__(self, path):
        super().__init__()
        self.tags = []
        self.data = path.read_text(encoding="utf-8")
        self.feed(self.data)

    def handle_starttag(self, tag, attrs):
        self.tags.append((tag, dict(attrs)))


class PublicSiteTest(unittest.TestCase):
    def test_release_links_version_and_cta(self):
        for file in ("index.html", "en.html"):
            with self.subTest(file=file):
                d = Document(ROOT / file)
                links = [a for tag, a in d.tags if tag == "a"]
                self.assertEqual([a["href"] for a in links if "cta" in a.get("class", "").split()], [RELEASE])
                downloads = [a for a in links if a.get("href", "").endswith("Setup.exe")]
                self.assertEqual(len(downloads), 1)
                self.assertEqual(downloads[0]["href"], ASSET + "RealVPNX-1.6.3-Setup.exe")
                self.assertEqual(downloads[0].get("aria-describedby"), "download-warning")
                self.assertEqual(sum(a.get("href") == ASSET + "SHA256SUMS.txt" for a in links), 1)
                self.assertIn(GUIDE, [a.get("href") for a in links])
                warning_index = next(i for i, (_, a) in enumerate(d.tags) if a.get("id") == "download-warning")
                download_index = next(i for i, (_, a) in enumerate(d.tags) if a.get("href", "").endswith("Setup.exe"))
                self.assertLess(warning_index, download_index)

    def test_bilingual_disclosures(self):
        for file, lang, direction, words in (
            ("index.html", "fa", "rtl", ("بدون امضای دیجیتال", "تأیید نشده", "هشدارهای امنیتی ویندوز را دور نزنید", "سورس برنامهٔ دسکتاپ با مجوز MIT منتشر شده است")),
            ("en.html", "en", "ltr", ("Unsigned Windows x64 preview", "have not been verified", "bypass Windows security warnings", "desktop source is now public under MIT")),
        ):
            with self.subTest(file=file):
                d = Document(ROOT / file)
                html = next(a for tag, a in d.tags if tag == "html")
                self.assertEqual((html["lang"], html["dir"]), (lang, direction))
                for word in words:
                    self.assertIn(word, d.data)

    def test_local_assets_and_language_switch(self):
        for file, other in (("index.html", "en.html"), ("en.html", "index.html")):
            with self.subTest(file=file):
                d = Document(ROOT / file)
                local = []
                for tag, attrs in d.tags:
                    self.assertNotEqual(tag, "script")
                    for key in ("href", "src"):
                        value = attrs.get(key, "")
                        if value.startswith("./"):
                            local.append(value[2:])
                            self.assertTrue((ROOT / value).is_file(), value)
                self.assertIn(other, local)
                self.assertIn("style.css", local)
                self.assertIn("falcon-logo.png", local)

    def test_readme_and_guide_gate(self):
        readme = (ROOT / "README.md").read_text(encoding="utf-8")
        self.assertLess(readme.index("unsigned pre-release"), readme.index("Setup.exe"))
        guide = (ROOT / "docs" / "verify-installers.md").read_text(encoding="utf-8")
        for phrase in ("Get-FileHash", "Get-AuthenticodeSignature", "status is not `Valid`", "do not run the file", "desktop source is now public", "without running the installer", "پروفایل واقعی یا اطلاعات محرمانه"):
            self.assertIn(phrase, guide)


if __name__ == "__main__":
    unittest.main()
