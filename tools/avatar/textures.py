"""Textures peintes par code (numpy), petites et exportées en JPEG avec le .glb.

Pourquoi : donner du grain au tissu, aux cheveux, au bois et à la peau sans fichier externe ni
licence. Chaque générateur renvoie un tableau (h, w, 4) de flottants 0..1 (couleur de base)."""
import numpy as np

SIZE = 512


def _rgb(hex_color: str) -> np.ndarray:
    return np.array([int(hex_color[i:i + 2], 16) / 255 for i in (1, 3, 5)])


def _finish(rgb: np.ndarray) -> np.ndarray:
    out = np.ones(rgb.shape[:2] + (4,))
    out[:, :, :3] = np.clip(rgb, 0, 1)
    return out


def twill(base: str) -> np.ndarray:
    """Tissu de blazer : fin chevron diagonal, très discret."""
    y, x = np.mgrid[0:SIZE, 0:SIZE]
    weave = 0.5 + 0.5 * np.sin((x + y) * 0.9) * np.sin((x - y) * 0.15)
    rng = np.random.default_rng(3)
    shade = 1 + 0.09 * (weave - 0.5) + rng.normal(0, 0.015, (SIZE, SIZE))
    return _finish(_rgb(base)[None, None, :] * shade[:, :, None])


def hair(base: str) -> np.ndarray:
    """Cheveux : mèches verticales fines, reflets légers."""
    rng = np.random.default_rng(5)
    strands = rng.normal(0, 1, (1, SIZE))
    strands = np.convolve(strands[0], np.ones(3) / 3, mode="same")
    streak = 1 + 0.35 * np.tile(strands, (SIZE, 1)) + 0.06 * np.sin(np.linspace(0, 12, SIZE))[:, None]
    return _finish(_rgb(base)[None, None, :] * np.clip(streak, 0.4, 2.2)[:, :, None])


def wood(base: str) -> np.ndarray:
    """Plateau en bois : veines longues, plus claires que le bois du prototype précédent."""
    rng = np.random.default_rng(7)
    rows = rng.normal(0, 0.05, (SIZE, 1)) + 0.04 * np.sin(np.linspace(0, 55, SIZE))[:, None]
    grain = rows + rng.normal(0, 0.012, (SIZE, SIZE))
    return _finish(_rgb(base)[None, None, :] * (1 + grain * 1.1)[:, :, None])


def skin(base: str) -> np.ndarray:
    """Peau du visage (projection de face, x et z de -1 à 1) : grain fin, joues chaudes,
    cernes légers, front plus clair. Les teintes restent proches de la base pour ne pas salir."""
    y, x = np.mgrid[0:SIZE, 0:SIZE]
    u, v = x / SIZE * 2 - 1, 1 - y / SIZE * 2  # u : gauche-droite, v : bas-haut
    rng = np.random.default_rng(11)
    img = np.tile(_rgb(base), (SIZE, SIZE, 1))
    cheek = sum(np.exp(-(((u - s * 0.52) / 0.2) ** 2 + ((v + 0.15) / 0.17) ** 2)) for s in (-1, 1))
    eyebag = sum(np.exp(-(((u - s * 0.34) / 0.16) ** 2 + ((v - 0.02) / 0.06) ** 2)) for s in (-1, 1))
    forehead = np.exp(-((u / 0.5) ** 2 + ((v - 0.55) / 0.25) ** 2))
    img *= 1 + 0.16 * cheek[:, :, None] * np.array([1.0, 0.45, 0.3])[None, None, :]
    img *= 1 - 0.1 * eyebag[:, :, None]
    img *= 1 + 0.05 * forehead[:, :, None]
    img *= (1 + rng.normal(0, 0.018, (SIZE, SIZE)))[:, :, None]
    return _finish(img)


GENERATORS = {"twill": twill, "hair": hair, "wood": wood, "skin": skin}
