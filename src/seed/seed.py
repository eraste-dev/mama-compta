#!/usr/bin/env python3
"""Données fictives de démonstration, facultatives (FR-037).

Ce script n'utilise QUE l'API publique (aucun accès à la base ni au code) : il crée quelques commerçantes
avec un compte, puis leur fait dire quelques phrases, exactement comme l'interface le ferait. Supprimer le
dossier src/seed/ ne change rien au reste de l'application.

Il refuse de viser autre chose que le poste local : ce sont des comptes aux mots de passe publics.
Relancé, il ne refait pas ce qui existe déjà (un compte déjà créé est reconnu et laissé tel quel).
Bibliothèque standard seulement. Usage : python src/seed/seed.py [--url http://127.0.0.1:8080]
"""
import argparse
import json
import sys
import urllib.error
import urllib.parse
import urllib.request
import uuid
from pathlib import Path

LOCAL_HOSTS = {"127.0.0.1", "localhost", "::1"}
CONSENT = ["bonjour", "oui, je suis d'accord"]


def call(base, path, body):
    """POST JSON ; retourne (code HTTP, corps décodé). Un refus du serveur n'est pas une exception."""
    request = urllib.request.Request(
        base + path, data=json.dumps(body).encode(), headers={"Content-Type": "application/json"}, method="POST"
    )
    try:
        with urllib.request.urlopen(request, timeout=60) as response:
            return response.status, json.loads(response.read() or b"{}")
    except urllib.error.HTTPError as error:
        return error.code, json.loads(error.read() or b"{}")


def journal_size(base, merchant):
    """Nombre d'écritures déjà notées pour cette commerçante."""
    with urllib.request.urlopen(f"{base}/api/merchants/{merchant}/journal", timeout=30) as response:
        return len(json.loads(response.read())["entries"])


def say(base, merchant, text):
    status, reply = call(base, "/api/messages", {"merchantId": merchant, "messageId": str(uuid.uuid4()), "text": text})
    if status != 200:
        sys.exit(f"Message refusé ({status}) : le serveur doit être démarré avec une base (DATABASE_PATH).")
    return reply


def record(base, merchant, sentence):
    """Dit une phrase, puis confirme si la proposition est bien celle attendue (FR-007)."""
    reply = say(base, merchant, sentence)
    if not reply.get("proposal"):
        print(f"    ignorée (pas de proposition) : {sentence}")
        return
    say(base, merchant, "oui")
    print(f"    notée : {sentence}")


def resume(base, entry):
    """Compte déjà là : on le retrouve, et on ne complète le journal que s'il est resté vide.
    Retourne faux si ce numéro n'a pas de compte (ou avec un autre mot de passe)."""
    status, body = call(base, "/api/accounts/login", {"phone": entry["phone"], "password": entry["password"]})
    if status != 200:
        return False
    merchant = body["merchantId"]
    if entry["sentences"] and journal_size(base, merchant) == 0:
        print(f"  compte présent, journal vide, on le remplit : {entry['phone']}")
        for sentence in entry["sentences"]:
            record(base, merchant, sentence)
    else:
        print(f"  déjà présent : {entry['phone']}")
    return True


def seed_one(base, entry):
    if resume(base, entry):
        return
    status, issued = call(base, "/api/merchants", {})
    merchant = issued.get("merchantId")
    if status != 201 or not merchant:
        sys.exit("Impossible d'obtenir un identifiant : le serveur est-il démarré ?")
    status, body = call(base, "/api/accounts", {"merchantId": merchant, "phone": entry["phone"], "password": entry["password"]})
    if status == 409 and body.get("error") == "taken":
        print(f"  numéro déjà pris avec un autre mot de passe : {entry['phone']} (laissé tel quel)")
        return
    if status == 404:
        sys.exit("Les comptes sont désactivés : définissez ACCOUNT_SECRET (voir src/.env.example).")
    if status != 201:
        sys.exit(f"Compte refusé ({status} {body.get('error')}) pour {entry['phone']}.")
    print(f"  compte créé : {entry['phone']}")
    for text in CONSENT:
        say(base, merchant, text)
    for sentence in entry["sentences"]:
        record(base, merchant, sentence)


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--url", default="http://127.0.0.1:8080")
    parser.add_argument("--file", default=str(Path(__file__).with_name("demo.json")))
    args = parser.parse_args()
    host = urllib.parse.urlparse(args.url).hostname
    if host not in LOCAL_HOSTS:
        sys.exit(f"Refusé : {host} n'est pas le poste local. Ces comptes ont des mots de passe publics.")
    base = args.url.rstrip("/")
    data = json.loads(Path(args.file).read_text(encoding="utf-8"))
    print(f"Données fictives vers {base}")
    for entry in data["merchants"]:
        seed_one(base, entry)
    print("Terminé.")


if __name__ == "__main__":
    main()
