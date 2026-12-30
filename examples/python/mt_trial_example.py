import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "sdk-dist/bindings/python"))
from mtsdk import Client

config = {
    "server_name": "Broker-Demo",
    "login": 12345678,
    "password": "YOUR_PASSWORD",
    "api_key": "YOUR_TRIAL_KEY"
}

with Client(config) as client:
    client.connect()
    account = client.account()
    if not account["synced"]:
        raise RuntimeError("Account synchronization pending")
    end = int(time.time())
    deals = client.deals({"from_unix": end - 7 * 86400, "to_unix": end})
    positions = client.positions()
    print(f"Equity {account['equity']} | open positions {len(positions)} | deals (7d) {len(deals)}")
