import requests
import random
import time

BASE_URL = "http://localhost:8080"

def create_account():
    r = requests.post(f"{BASE_URL}/accounts")
    r.raise_for_status()
    return r.json()["account_id"]

def topup(account_id, asset, amount):
    requests.post(
        f"{BASE_URL}/accounts/topup",
        json={
            "account_id": account_id,
            "asset": asset,
            "amount": amount,
        },
    )

def place_order(account_id, side, price, qty):
    r = requests.post(
        f"{BASE_URL}/orders",
        json={
            "account_id": account_id,
            "symbol": "BTC",
            "side": side,
            "price": price,
            "qty": qty,
        },
    )
    return r.status_code, r.text

def main():
    print("Creating account...")
    account_id = create_account()
    print("Account:", account_id)

    print("Funding account...")
    topup(account_id, "BTC", 10)
    topup(account_id, "USD", 1_000_000)

    print("Starting trading loop...")

    while True:
        # random side
        side = random.choice(["buy", "sell"])

        # price ~ Normal(100, 5)
        price = round(random.gauss(100, 5), 2)

        # quantity: small random
        qty = round(random.uniform(0.01, 0.2), 4)

        status, text = place_order(account_id, side, price, qty)

        print(f"{side.upper()} {qty} BTC @ {price} → {status}")

        # slow it down a bit
        # time.sleep(random.uniform(0.01, 0.05))


if __name__ == "__main__":
    main()
