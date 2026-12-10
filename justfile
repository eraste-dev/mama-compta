# Commandes locales de Maman Compta. `just` affiche la liste.
# Installation : python setup.py

set windows-shell := ["powershell.exe", "-NoLogo", "-NoProfile", "-Command"]

compose := "docker compose -f src/compose.yaml"
python := if os() == "windows" { "python" } else { "python3" }

# Affiche les commandes disponibles
default:
    @just --list

# Vérifie les prérequis et prépare les images Docker
setup:
    {{python}} setup.py

# Démarre l'application en local (http://127.0.0.1:8080)
up:
    {{compose}} up --build -d --wait api stt

# Arrête l'application
down:
    {{compose}} down

# Redémarre après une modification du code
restart: down up

# Suit les journaux de l'API
logs:
    {{compose}} logs -f api

# Vérifie que l'API répond
health:
    {{python}} -c "import urllib.request as u; print(u.urlopen('http://127.0.0.1:8080/health', timeout=5).read().decode())"

# Lance les tests avec la couverture
test:
    {{compose}} run --rm test

# Contrôle le style et les seuils de qualité
lint:
    {{compose}} run --rm lint

# Formate le code Go
fmt:
    {{compose}} run --rm test gofmt -w .

# Tout vérifier avant un commit
check: test lint
