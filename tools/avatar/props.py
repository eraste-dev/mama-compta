"""Décor : bureau en bois, ordinateur (3/4), mug, calculatrice, pot à crayons, livres, plante, fenêtre.
Les objets nommés prop_* sautillent quand l'assistante est contente (voir AvatarModel)."""
import math

from geometry import blob, place, torus, tube
from meshing import make_object


def _desk():
    return [("top", place(blob(1.45, 1.15, 0.06, 0.12), (0, 0.05, -0.06)), "wood"),
            ("apron", place(blob(1.35, 1.05, 0.2, 0.2), (0, 0.05, -0.28)), "woodDark")]


def _laptop():
    theta, hinge = 0.3, (0, -0.38, 0.05)
    lid_c = (hinge[0], hinge[1] - 0.42 * math.sin(theta), hinge[2] + 0.42 * math.cos(theta))
    parts = [("base", place(blob(0.62, 0.42, 0.03, 0.2), (0, 0, 0.03)), "metal"),
             ("kb", place(blob(0.5, 0.26, 0.01, 0.3), (0, 0.02, 0.06)), "black"),
             ("lid", place(blob(0.62, 0.018, 0.42, 0.15), lid_c, (theta, 0, 0)), "metal"),
             ("logo", place(blob(0.07, 0.01, 0.07), (lid_c[0], lid_c[1] - 0.03, lid_c[2]), (theta, 0, 0)), "gold")]
    for r in range(3):
        for c in range(7):
            parts.append(("key", place(blob(0.05, 0.04, 0.012, 0.4), (-0.36 + c * 0.12, -0.1 + r * 0.1, 0.075)), "key"))
    return parts


def _mug():
    parts = [("body", place(tube((0, 0, 0), (0, 0, 0.32), 0.15, 0.17, 32, 3)), "mug"),
             ("base", place(blob(0.15, 0.15, 0.012), (0, 0, 0.0)), "mug"),
             ("rim", place(torus(0.17, 0.012, 32, 8), (0, 0, 0.32)), "mug"),
             ("coffee", place(blob(0.165, 0.165, 0.006), (0, 0, 0.29)), "black"),
             ("handle", place(torus(0.1, 0.027, 28, 10), (0.2, 0, 0.16), (math.pi / 2, 0, 0)), "mug")]
    return parts


def _calculator():
    parts = [("body", place(blob(0.2, 0.28, 0.035, 0.2), (0, 0, 0.035)), "black"),
             ("screen", place(blob(0.15, 0.05, 0.008, 0.3), (0, 0.17, 0.073)), "screen")]
    for r in range(4):
        for c in range(3):
            hot = r == 3 and c == 2
            parts.append(("key", place(blob(0.04, 0.03, 0.012, 0.4), (-0.1 + c * 0.1, 0.07 - r * 0.075, 0.08)), "keyHot" if hot else "key"))
    return parts


def _pencil_pot():
    parts = [("pot", place(tube((0, 0, 0), (0, 0, 0.34), 0.12, 0.13, 24, 2)), "orange"),
             ("base", place(blob(0.12, 0.12, 0.01), (0, 0, 0)), "orange")]
    for dx, tilt, mat in ((-0.05, -0.2, "wood"), (0.0, 0.03, "cream"), (0.05, 0.22, "keyHot")):
        parts.append(("pencil", place(tube((dx, 0, 0.3), (dx + math.sin(tilt) * 0.34, 0, 0.3 + math.cos(tilt) * 0.34), 0.016, 0.016, 8, 2)), mat))
    return parts


def _books():
    return [("book", place(blob(0.5, 0.34, 0.055, 0.15), (0, 0, 0.055)), "red"),
            ("book", place(blob(0.46, 0.32, 0.05, 0.15), (0.02, 0, 0.16), (0, 0, 0.08)), "cream"),
            ("book", place(blob(0.48, 0.33, 0.05, 0.15), (-0.02, 0, 0.26), (0, 0, -0.06)), "blue")]


def _plant():
    parts = [("pot", place(tube((0, 0, 0), (0, 0, 0.3), 0.14, 0.2, 24, 2)), "pot"),
             ("pot", place(blob(0.14, 0.14, 0.01), (0, 0, 0)), "pot")]
    for k, a in enumerate((-0.7, -0.35, 0.0, 0.35, 0.7)):
        h = 0.34 + 0.08 * (k % 2)
        parts.append(("leaf", place(blob(0.14, 0.03, h, 1.0), (math.sin(a) * h, 0, 0.3 + math.cos(a) * h), (0, a, 0)), "leaf" if k % 2 else "leaf2"))
    return parts


def _window():
    parts = [("glass", place(blob(0.85, 0.01, 0.75, 0.3), (0, 0.02, 0)), "glass")]
    for x, z, sx, sz in ((0, 0.78, 0.92, 0.05), (0, -0.78, 0.92, 0.05), (-0.9, 0, 0.05, 0.83), (0.9, 0, 0.05, 0.83),
                         (0, 0, 0.04, 0.78), (0, 0.1, 0.86, 0.04)):
        parts.append(("frame", place(blob(sx, 0.06, sz, 0.15), (x, 0, z)), "frame"))
    parts.append(("sill", place(blob(1.05, 0.14, 0.04, 0.15), (0, -0.08, -0.84)), "frame"))
    return parts


def build_props():
    """Crée les objets du décor et les place sur le bureau (dessus du bureau à z = 0)."""
    # Scène réduite : le bureau et un mug. Le reste du décor (fenêtre, plante...) est volontairement omis.
    specs = [("desk", _desk(), (0, 0, 0), 0), ("prop_mug", _mug(), (0.95, -0.35, 0), 0)]
    for name, parts, loc, rz in specs:
        obj, _ = make_object(name, parts, smooth=True)
        obj.location, obj.rotation_euler = loc, (0, 0, rz)
