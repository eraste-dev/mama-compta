"""Prépare un poste de développement Maman Compta.

Prérequis : Python 3.9+ et Docker (démarré). Le script installe `just` s'il manque,
puis télécharge et construit les images Docker. Aucun secret n'est demandé ni créé.

Ce fichier n'est PAS un script d'empaquetage setuptools : ne pas lancer `pip install .`.

Usage : python setup.py [--check]   (--check vérifie sans rien installer)
"""

from __future__ import annotations

import argparse
import shutil
import subprocess
import sys
from pathlib import Path

MIN_PYTHON = (3, 9)
# Version figée : `rust-just` est la distribution PyPI du binaire `just`.
JUST_PACKAGE = "rust-just==1.59.0"
COMPOSE = ["docker", "compose", "-f", str(Path(__file__).parent / "src" / "compose.yaml")]


class SetupError(Exception):
    """Prérequis manquant ou étape échouée ; le message dit quoi faire."""


def run(command: list[str], failure: str) -> None:
    """Exécute une commande en affichant sa sortie ; lève SetupError(failure) si elle échoue."""
    if subprocess.run(command, check=False).returncode != 0:
        raise SetupError(failure)


def check_prerequisites() -> None:
    """Vérifie Python, Docker, Docker Compose et que le moteur Docker tourne."""
    if sys.version_info < MIN_PYTHON:
        raise SetupError("Python 3.9 ou plus récent est nécessaire.")
    if shutil.which("docker") is None:
        raise SetupError("Docker est introuvable : installez Docker Desktop.")
    run(["docker", "compose", "version"], "Docker Compose est indisponible.")
    run(["docker", "info", "--format", "{{.ServerVersion}}"], "Démarrez Docker puis relancez.")


def install_just() -> None:
    """Installe `just` pour l'utilisateur courant s'il n'est pas déjà disponible."""
    if shutil.which("just"):
        print("just : déjà installé.")
        return
    in_venv = sys.prefix != sys.base_prefix
    scope = [] if in_venv else ["--user"]
    run(
        [sys.executable, "-m", "pip", "install", *scope, JUST_PACKAGE],
        "Installation de just impossible : voir https://github.com/casey/just#installation",
    )
    if shutil.which("just") is None:
        print("just est installé, mais son dossier n'est pas dans le PATH (voir l'avis de pip).")


def prepare_images() -> None:
    """Télécharge les images des outils et construit celle de l'API."""
    run([*COMPOSE, "--profile", "tools", "pull", "test", "lint"], "Téléchargement impossible.")
    run([*COMPOSE, "build", "api"], "Construction de l'image de l'API impossible.")


def main() -> int:
    """Point d'entrée ; retourne le code de sortie du processus."""
    parser = argparse.ArgumentParser(description="Prépare le poste de développement.")
    parser.add_argument("--check", action="store_true", help="vérifie sans rien installer")
    options = parser.parse_args()
    try:
        check_prerequisites()
        if not options.check:
            install_just()
            prepare_images()
    except SetupError as error:
        print(f"Erreur : {error}", file=sys.stderr)
        return 1
    print("Prérequis vérifiés." if options.check else "Prêt. Tapez `just up`, puis `just health`.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
