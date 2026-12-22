import json, os, pathlib, select, subprocess, tempfile
import urllib.error, urllib.parse, urllib.request

with tempfile.TemporaryDirectory(prefix="rvx162-clean-") as loc:
    child = subprocess.Popen([os.environ["RV_APP"]], env={**os.environ,"XDG_CONFIG_HOME":loc},
                             stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    try:
        assert select.select([child.stdout], [], [], 10)[0], "no UI startup URL"
        url = urllib.parse.urlsplit(child.stdout.readline().strip())
        assert url.scheme == "http" and url.hostname == "127.0.0.1" and url.port
        key = urllib.parse.parse_qs(url.query)["key"][0]
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        origin = f"http://127.0.0.1:{url.port}"
        def request(path, data=None, authorized=True):
            headers = {"X-RealVPNX":key} if authorized else {}
            if data is not None: headers["Content-Type"]="application/json"
            req=urllib.request.Request(origin+path, data=data, headers=headers)
            try:
                with opener.open(req, timeout=5) as res: return res.status,res.read()
            except urllib.error.HTTPError as ex: return ex.code,ex.read()
        code, html = request("/?"+url.query)
        assert code==200 and b"1.6.4-rc.1" in html
        assert request("/api/state", authorized=False)[0]==403
        assert not json.loads(request("/api/state")[1])["connected"]
        backup = pathlib.Path(loc, "RealVPNX", "proxy-backup.json")
        backup.write_bytes(b"{}")
        code, outcome = request("/api/exit", data=b"{}")
        assert code==400 and "recovery file was kept" in json.loads(outcome)["error"]
        assert backup.read_bytes()==b"{}" and child.poll() is None
        state=json.loads(request("/api/state")[1])
        assert any("still need recovery" in item for item in state["logs"])
        backup.unlink()  # Remove only this deliberately invalid fixture.
        assert request("/api/exit", data=b"{}")[0]==200
        assert child.wait(timeout=8)==0
        print("PASS: verified local UI loads with 1.6.4-rc.1; API auth active; simulated malformed recovery retained; failed exit leaves API responsive; exit succeeds after fixture removal.")
    finally:
        if child.poll() is None:
            child.terminate()
            child.wait(timeout=8)
