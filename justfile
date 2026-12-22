# Commandes locales de Maman Compta : just <verbe> [cible] [--option]
# `just` liste les commandes, `just --usage <verbe>` détaille leurs options.
# Installation : python setup.py
# Chaque paramètre a un `pattern` : il est inséré dans une ligne de shell.

set windows-shell := ["powershell.exe", "-NoLogo", "-NoProfile", "-Command"]

compose := "docker compose -f src/compose.yaml"
web := "bun run --cwd src/frontend"
python := if os() == "windows" { "python" } else { "python3" }

# Affiche les commandes disponibles
default:
    @just --list

# Vérifie les prérequis et prépare les images Docker
[arg("check", long="check", value="--check", help="vérifie sans rien installer")]
setup check="":
    {{python}} setup.py {{check}}

# Démarre tout (all) : API et transcription dans Docker, interface en natif avec Bun
[arg("target", pattern="all|api|stt|web", help="all, api, stt ou web")]
[arg("no_build", long="no-build", value="true", help="ne reconstruit pas les images")]
up target="all" no_build="false":
    {{ if target == "web" { "" } else { compose + " up -d --wait" + (if no_build == "true" { "" } else { " --build" }) + " " + (if target == "all" { "api stt" } else { target }) } }}
    {{ if target =~ "^(all|web)$" { web + " dev" } else { "" } }}

# Arrête l'application
down:
    {{compose}} down

# Redémarre après une modification du code
[arg("target", pattern="all|api|stt", help="all, api ou stt")]
restart target="all":
    {{compose}} up -d --wait --build --force-recreate {{ if target == "all" { "api stt" } else { target } }}

# Suit les journaux d'un service
[arg("target", pattern="api|stt", help="api ou stt")]
[arg("tail", long="tail", pattern="[0-9]+|all", help="nombre de lignes reprises")]
[arg("follow", long="no-follow", value="", help="affiche puis rend la main")]
logs target="api" tail="all" follow="--follow":
    {{compose}} logs {{follow}} --tail {{tail}} {{target}}

# Crée des comptes et écritures FICTIFS pour la démonstration (facultatif, poste local seulement)
seed:
    {{python}} src/seed/seed.py

# Vérifie que l'API répond
health:
    {{python}} -c "import urllib.request as u; print(u.urlopen('http://127.0.0.1:8080/health', timeout=5).read().decode())"

# Lance les tests (Go avec couverture, puis interface)
[arg("target", pattern="all|back|front", help="all, back ou front")]
test target="all":
    {{ if target == "front" { "" } else { compose + " run --rm test" } }}
    {{ if target == "back" { "" } else { web + " test" } }}

# Contrôle le style et les seuils de qualité
lint:
    {{compose}} run --rm lint

# Formate le code Go
fmt:
    {{compose}} run --rm test gofmt -w .

# Compare des fournisseurs de transcription sur le jeu de phrases (voir docs/04-qualite/evaluation-stt.md)
stt-bench *args:
    {{compose}} run --rm sttbench {{args}}

# Mesure ce que l'application comprend de 60 phrases fictives (l'API doit tourner)
compr-bench *args:
    {{compose}} run --rm compbench {{args}}

# Tout vérifier avant un commit
check: test lint
